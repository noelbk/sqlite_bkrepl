package main

import (
	"flag"
	"fmt"
	"log"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"dqbench/proto"
	"dqbench/sqlite"
)

type checker struct {
	variant      string
	pass, failed int
	fails        []string
}

func (c *checker) check(name string, ok bool, detail string) {
	tag := "PASS"
	if ok {
		c.pass++
	} else {
		c.failed++
		tag = "FAIL"
		c.fails = append(c.fails, name+": "+detail)
	}
	if len(detail) > 220 {
		detail = detail[:220] + "..."
	}
	fmt.Printf("  %s  %s  %s\n", tag, name, detail)
}

func (cl *Cluster) alive() []int {
	var a []int
	for i := 0; i < cl.N; i++ {
		if cl.Alive(i) {
			a = append(a, i)
		}
	}
	return a
}

func waitLeader(cl *Cluster, exclude int, timeout time.Duration) (int, time.Duration) {
	t0 := time.Now()
	for time.Since(t0) < timeout {
		var leaders []int
		for _, i := range cl.alive() {
			if i == exclude {
				continue
			}
			if s := pstatus(i); s != nil && s.Role == "leader" {
				leaders = append(leaders, i)
			}
		}
		if len(leaders) == 1 {
			return leaders[0], time.Since(t0)
		}
		time.Sleep(20 * time.Millisecond)
	}
	return -1, time.Since(t0)
}

func waitConverged(cl *Cluster, nodes []int, timeout time.Duration) bool {
	t0 := time.Now()
	for time.Since(t0) < timeout {
		applied := map[uint64]bool{}
		ok := true
		for _, i := range nodes {
			s := pstatus(i)
			if s == nil {
				ok = false
				break
			}
			applied[s.Applied] = true
		}
		if ok && len(applied) == 1 {
			return true
		}
		time.Sleep(50 * time.Millisecond)
	}
	return false
}

func checksums(cl *Cluster, nodes []int) (map[int]string, bool) {
	m := map[int]string{}
	set := map[string]bool{}
	for _, i := range nodes {
		m[i] = replicaChecksum(filepath.Join(cl.Dir, fmt.Sprintf("n%d", i)))
		set[m[i]] = true
	}
	return m, len(set) == 1
}

type loadResult struct {
	mu     sync.Mutex
	acked  []string
	ctr    int
	errors map[string]int
}

// load: 2 clients per node, each inserting unique keys and incrementing a counter.
func load(nodes []int, perClient int, tag string) *loadResult {
	lr := &loadResult{errors: map[string]int{}}
	var wg sync.WaitGroup
	for _, i := range nodes {
		for k := 0; k < 2; k++ {
			wg.Add(1)
			go func(i, k int) {
				defer wg.Done()
				p, err := DialProto(i)
				if err != nil {
					return
				}
				defer p.Close()
				for j := 0; j < perClient; j++ {
					key := fmt.Sprintf("%s-n%d-%d-%d", tag, i, k, j)
					r := p.Q(fmt.Sprintf("INSERT INTO t(k, origin) VALUES('%s', 'n%d:' || (random() %% 100000) || ':' || hex(randomblob(4)) || ':' || datetime('now'))", key, i))
					lr.mu.Lock()
					if r.OK {
						lr.acked = append(lr.acked, key)
					} else {
						lr.errors[r.Err]++
					}
					lr.mu.Unlock()
					if r.OK {
						r2 := p.Q("UPDATE counter SET v = v + 1")
						lr.mu.Lock()
						if r2.OK {
							lr.ctr++
						}
						lr.mu.Unlock()
					}
				}
			}(i, k)
		}
	}
	wg.Wait()
	return lr
}

func intRows(r proto.Result) int64 {
	if !r.OK || len(r.Rows) == 0 {
		return -1
	}
	switch v := r.Rows[0][0].(type) {
	case float64:
		return int64(v)
	case int64:
		return v
	}
	return -1
}

func runVariant(name string, delay time.Duration, flags ...string) *checker {
	ck := &checker{variant: name}
	fmt.Printf("\n=== variant %s (one-way delay %v)\n", name, delay)
	cl := NewCluster("proto", 5, dataRoot+"test-"+name, delay, flags...)
	cl.Start()
	defer cl.Stop()
	all := []int{0, 1, 2, 3, 4}

	leader, dt := waitLeader(cl, -1, 10*time.Second)
	ck.check("initial election", leader >= 0, fmt.Sprintf("leader=n%d in %v", leader, dt.Round(time.Millisecond)))
	if leader < 0 {
		return ck
	}

	// 1. DDL through followers, reads everywhere
	r1 := pq((leader+1)%5, "CREATE TABLE t(k TEXT PRIMARY KEY, origin TEXT)")
	r2 := pq((leader+2)%5, "CREATE TABLE counter(v INTEGER)")
	r3 := pq((leader+3)%5, "INSERT INTO counter VALUES(0)")
	ck.check("DDL + insert via followers", r1.OK && r2.OK && r3.OK, fmt.Sprintf("%v %v %v", r1.Err, r2.Err, r3.Err))
	waitConverged(cl, all, 10*time.Second)
	okReads := true
	for _, i := range all {
		if intRows(pq(i, "SELECT v FROM counter")) != 0 {
			okReads = false
		}
	}
	ck.check("reads served locally by every replica", okReads, "")

	// 2. sequential writes on one follower
	f := (leader + 1) % 5
	okSeq := 0
	p, _ := DialProto(f)
	t0 := time.Now()
	for i := 0; i < 30; i++ {
		if p.Q(fmt.Sprintf("INSERT INTO t VALUES('seq-%d', 'x')", i)).OK {
			okSeq++
		}
	}
	el := time.Since(t0)
	p.Close()
	ck.check("sequential writes on follower", okSeq == 30,
		fmt.Sprintf("avg %v/write", (el/30).Round(100*time.Microsecond)))

	// 3. concurrent writes on all nodes
	lr := load(all, 30, "conc")
	conv := waitConverged(cl, all, 15*time.Second)
	sums, same := checksums(cl, all)
	ck.check("concurrent writes: replicas identical", conv && same, fmt.Sprint(sums))
	rows := intRows(pq(0, "SELECT count(*) FROM t WHERE k LIKE 'conc-%'"))
	ctr := intRows(pq(0, "SELECT v FROM counter"))
	ck.check("concurrent writes: no lost or phantom acks", rows == int64(len(lr.acked)) && ctr == int64(lr.ctr),
		fmt.Sprintf("acked=%d rows=%d counter=%d/%d errors=%v", len(lr.acked), rows, ctr, lr.ctr, lr.errors))

	// 4. kill -9 the leader under load
	leader, _ = waitLeader(cl, -1, 5*time.Second)
	var surv []int
	for _, i := range all {
		if i != leader {
			surv = append(surv, i)
		}
	}
	done := make(chan *loadResult)
	go func() { done <- load(surv, 25, "kill") }()
	time.Sleep(400 * time.Millisecond)
	cl.Kill(leader)
	nl, dt := waitLeader(cl, leader, 10*time.Second)
	ck.check("re-election after leader kill -9", nl >= 0 && nl != leader, fmt.Sprintf("n%d -> n%d in %v", leader, nl, dt.Round(time.Millisecond)))
	lr = <-done
	conv = waitConverged(cl, surv, 15*time.Second)
	sums, same = checksums(cl, surv)
	ck.check("leader kill: survivors identical", conv && same, fmt.Sprint(sums))
	present := map[string]bool{}
	if r := pq(surv[0], "SELECT k FROM t WHERE k LIKE 'kill-%'"); r.OK {
		for _, row := range r.Rows {
			present[row[0].(string)] = true
		}
	}
	lost := 0
	for _, k := range lr.acked {
		if !present[k] {
			lost++
		}
	}
	ck.check("leader kill: every acknowledged write survived", lost == 0,
		fmt.Sprintf("acked=%d lost=%d errors=%v", len(lr.acked), lost, lr.errors))

	// 5. restart the killed node
	cl.StartNode(leader)
	conv = waitConverged(cl, all, 20*time.Second)
	sums, same = checksums(cl, all)
	ck.check("restarted node catches up", conv && same, fmt.Sprint(sums))

	// 6. partition the leader into a minority of one
	leader, _ = waitLeader(cl, -1, 5*time.Second)
	var others []string
	for _, i := range all {
		if i != leader {
			others = append(others, fmt.Sprintf("n%d", i))
		}
	}
	for _, i := range all {
		if i == leader {
			padmin(i, proto.ClientReq{Op: "part", Peers: others})
		} else {
			padmin(i, proto.ClientReq{Op: "part", Peers: []string{fmt.Sprintf("n%d", leader)}})
		}
	}
	minority := make(chan proto.Result)
	go func() { minority <- pq(leader, "INSERT INTO t VALUES('minority-write', 'x')") }()
	nl, dt = waitLeader(cl, leader, 10*time.Second)
	time.Sleep(200 * time.Millisecond)
	rr := pq(leader, "SELECT count(*) FROM t")
	ck.check("isolated old leader refuses reads", !rr.OK, rr.Err)
	rm := pq(nl, "INSERT INTO t VALUES('majority-write', 'y')")
	ck.check("majority elects a new leader and accepts writes", nl >= 0 && rm.OK, fmt.Sprintf("n%d in %v %s", nl, dt.Round(time.Millisecond), rm.Err))
	mw := <-minority
	ck.check("write to isolated leader not acknowledged", !mw.OK, mw.Err)
	for _, i := range all {
		padmin(i, proto.ClientReq{Op: "part"})
	}
	conv = waitConverged(cl, all, 20*time.Second)
	sums, same = checksums(cl, all)
	ck.check("after heal: all replicas identical", conv && same, fmt.Sprint(sums))
	ck.check("after heal: unacknowledged minority write discarded", intRows(pq(leader, "SELECT count(*) FROM t WHERE k='minority-write'")) == 0, "")

	// 6b. leader AND one follower cut off together (minority of 2 of 5). The follower still
	// hears the old leader, but the old leader loses its read lease, so the follower must stop
	// serving reads before the majority side can commit anything new.
	leader, _ = waitLeader(cl, -1, 5*time.Second)
	waitConverged(cl, all, 10*time.Second)
	buddy := (leader + 1) % 5
	minor := map[int]bool{leader: true, buddy: true}
	for _, i := range all {
		var drop []string
		for _, j := range all {
			if minor[i] != minor[j] {
				drop = append(drop, fmt.Sprintf("n%d", j))
			}
		}
		padmin(i, proto.ClientReq{Op: "part", Peers: drop})
	}
	cut := time.Now()
	var firstRefusal time.Duration = -1
	var lastServed time.Duration
	staleServed := false
	majLeader := -1
	newWrite := false
	for time.Since(cut) < 3*time.Second {
		r := pq(buddy, "SELECT count(*) FROM t WHERE k='after-split'")
		if r.OK {
			lastServed = time.Since(cut) // upper bound on when this read was served
		}
		if !r.OK && firstRefusal < 0 {
			firstRefusal = time.Since(cut)
		}
		if r.OK && newWrite { // served a read after the majority committed a newer write
			staleServed = true
		}
		if majLeader < 0 {
			if l, _ := waitLeader(cl, leader, 10*time.Millisecond); l >= 0 && !minor[l] {
				majLeader = l
			}
		} else if !newWrite {
			newWrite = pq(majLeader, "INSERT INTO t VALUES('after-split', 'z')").OK
		}
		time.Sleep(5 * time.Millisecond)
	}
	ck.check("minority follower stops reads before the majority can commit", firstRefusal >= 0 && !staleServed && newWrite && lastServed < 300*time.Millisecond,
		fmt.Sprintf("last read served %v after the split (must be < 300ms election timeout); majority leader=n%d wrote=%v staleServed=%v",
			lastServed.Round(time.Millisecond), majLeader, newWrite, staleServed))
	for _, i := range all {
		padmin(i, proto.ClientReq{Op: "part"})
	}
	conv = waitConverged(cl, all, 20*time.Second)
	sums, same = checksums(cl, all)
	ck.check("after second heal: all replicas identical", conv && same, fmt.Sprint(sums))

	// 6c. one-way failure: one follower stops receiving from the leader (but can still send).
	// It times out and asks for votes; with leader stickiness nobody votes for it, so the
	// leader, its lease and its term stay put.
	leader, _ = waitLeader(cl, -1, 5*time.Second)
	waitConverged(cl, all, 10*time.Second)
	deaf := (leader + 2) % 5
	termBefore := pstatus(leader).Term
	padmin(deaf, proto.ClientReq{Op: "partin", Peers: []string{fmt.Sprintf("n%d", leader)}})
	stable, readsOK := true, 0
	for t0 := time.Now(); time.Since(t0) < 1500*time.Millisecond; {
		for _, i := range all {
			if i == deaf {
				continue
			}
			s := pstatus(i)
			if s == nil || s.Term != termBefore || s.Leader != fmt.Sprintf("n%d", leader) {
				stable = false
			}
		}
		if pq((leader+1)%5, "SELECT count(*) FROM t").OK {
			readsOK++
		}
		time.Sleep(50 * time.Millisecond)
	}
	ds := pstatus(deaf)
	ck.check("one-way link failure: no election succeeds, leader and term unchanged", stable && readsOK > 0,
		fmt.Sprintf("deaf node n%d at term %d (cluster term %d), reads served elsewhere=%d", deaf, ds.Term, termBefore, readsOK))
	padmin(deaf, proto.ClientReq{Op: "part"})
	if l, _ := waitLeader(cl, -1, 10*time.Second); l >= 0 {
		conv = waitConverged(cl, all, 20*time.Second)
		sums, same = checksums(cl, all)
		ck.check("after one-way heal: all replicas identical", conv && same, fmt.Sprint(sums))
	}

	// 7. nondeterminism handled by receiver-chosen seed + timestamp
	leader, _ = waitLeader(cl, -1, 5*time.Second)
	f = (leader + 1) % 5
	waitConverged(cl, all, 10*time.Second)
	ra := pq(f, "INSERT INTO t VALUES('rand-' || (abs(random()) % 1000000), hex(randomblob(8)) || ' ' || strftime('%Y-%m-%d %H:%M:%f', 'now'))")
	rb := pq(f, "INSERT INTO t VALUES('ct', CURRENT_TIMESTAMP || ' current_timestamp')")
	rc := pq((leader+2)%5, "CREATE TABLE ev(id INTEGER PRIMARY KEY, at TEXT DEFAULT CURRENT_TIMESTAMP, r INTEGER)")
	rd := pq((leader+3)%5, "INSERT INTO ev(r) VALUES(1),(2),(3)")
	re := pq(f, "UPDATE ev SET r = random()")
	waitConverged(cl, all, 10*time.Second)
	sums, same = checksums(cl, all)
	ck.check("random()/randomblob()/'now'/CURRENT_TIMESTAMP writes accepted", ra.OK && rb.OK && rc.OK && rd.OK && re.OK,
		strings.Join([]string{ra.Err, rb.Err, rc.Err, rd.Err, re.Err}, "|"))
	ck.check("...and replicas identical afterwards", same, fmt.Sprint(sums))
	ct := pq(0, "SELECT origin FROM t WHERE k='ct'")
	ev := pq(0, "SELECT at, r FROM ev ORDER BY id")
	distinct := map[string]bool{}
	for _, row := range ev.Rows {
		distinct[fmt.Sprint(row[1])] = true
	}
	ck.check("string 'current_timestamp' untouched; DEFAULT CURRENT_TIMESTAMP filled", ct.OK && len(ct.Rows) == 1 &&
		strings.HasSuffix(ct.Rows[0][0].(string), " current_timestamp") && len(ev.Rows) == 3 && ev.Rows[0][0] != nil, fmt.Sprint(ct.Rows, ev.Rows))
	ck.check("UPDATE ... random() gives a different value per row", len(distinct) == 3, fmt.Sprint(ev.Rows))

	// 8. per-write checksums
	verified, diverged := map[int]int{}, 0
	for _, i := range all {
		if s := pstatus(i); s != nil {
			if s.Role != "leader" {
				verified[i] = s.Stats.Verified
			}
			if s.Diverged != nil {
				diverged++
			}
		}
	}
	allVer := len(verified) == 4
	for _, v := range verified {
		allVer = allVer && v > 0
	}
	ck.check("followers verified the leader's per-write checksums", allVer && diverged == 0, fmt.Sprintf("verified=%v", verified))
	victim := (leader + 1) % 5
	padmin(victim, proto.ClientReq{Op: "tamper", SQL: "UPDATE counter SET v = v + 1000"})
	pq(leader, "UPDATE counter SET v = v + 1")
	time.Sleep(300 * time.Millisecond)
	var bad []int
	for _, i := range all {
		if s := pstatus(i); s != nil && s.Diverged != nil {
			bad = append(bad, i)
		}
	}
	ck.check("tampered replica detected by checksum", len(bad) == 1 && bad[0] == victim, fmt.Sprintf("diverged=%v victim=n%d", bad, victim))
	vr := pq(victim, "SELECT v FROM counter")
	ck.check("diverged replica refuses reads", !vr.OK, vr.Err)

	// stats
	for _, i := range all {
		if s := pstatus(i); s != nil {
			fmt.Printf("    n%d %-9s term=%d applied=%d %+v\n", i, s.Role, s.Term, s.Applied, s.Stats)
		}
	}
	return ck
}

func runTests(args []string) {
	fs := flag.NewFlagSet("test", flag.ExitOnError)
	delay := fs.Duration("delay", time.Millisecond, "one-way link delay")
	only := fs.String("only", "", "run only this variant")
	fs.Parse(args)
	rand.Seed(time.Now().UnixNano())
	variants := []struct {
		name  string
		flags []string
	}{
		{"raft-lease", []string{"-lease-reads"}}, {"bcast-lease", []string{"-bcast", "-lease-reads"}},
	}
	var res []*checker
	for _, v := range variants {
		if *only != "" && v.name != *only {
			continue
		}
		res = append(res, runVariant(v.name, *delay, v.flags...))
	}
	fmt.Println("\nSUMMARY")
	total := 0
	for _, c := range res {
		fmt.Printf("  %-11s %d/%d passed\n", c.variant, c.pass, c.pass+c.failed)
		for _, f := range c.fails {
			fmt.Printf("      FAIL %s\n", f)
		}
		total += c.failed
	}
	if total > 0 {
		log.Printf("%d failures", total)
		os.Exit(1)
	}
}

var _ = sqlite.Open
