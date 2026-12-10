package main

// `dqbench faults`: the same failure scenarios against every system.
//
// Each scenario runs writers that insert unique keys (and bump a counter after each
// acknowledged insert), injects a fault, heals it, and then checks:
//   - no acknowledged insert is missing (no lost writes);
//   - no row exists that no client ever attempted (no phantoms);
//   - the counter lies between the acknowledged and the attempted increments;
//   - every replica holds identical data once the system has converged (where a replica's
//     own copy can be read: not dqlite, whose reads all go to the leader).
// Stale reads are checked against what each system claims for its read mode.

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math/rand"
	"os"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type Check struct {
	Scenario string `json:"scenario"`
	Name     string `json:"name"`
	Outcome  string `json:"outcome"` // PASS | FAIL | INFO (behaviour the system does not promise to avoid)
	Detail   string `json:"detail"`
}

type FaultReport struct {
	System   string  `json:"system"`
	Nodes    int     `json:"nodes"`
	ReadMode string  `json:"read_mode"`
	DelayMs  float64 `json:"delay_ms"`
	Checks   []Check `json:"checks"`
}

// readClaim: what each system promises about reads, which decides PASS/FAIL vs INFO.
// "linearizable": a read never misses a write acknowledged before it started.
// "bounded": stale by at most a lease interval. "none": no promise.
var readClaim = map[string]string{
	"proto-raft": "linearizable", "proto-bcast": "linearizable",
	"proto-raft-lease": "bounded", "proto-bcast-lease": "bounded", "proto-bcastpay-lease": "bounded",
	"dqlite": "linearizable", "rqlite-linearizable": "linearizable", "rqlite-weak": "weak",
	"rqlite-none": "none", "postgres": "none",
}

const leaseBound = 2*50*time.Millisecond + 50*time.Millisecond // 2 heartbeats + slack

type faultRun struct {
	only     map[string]bool // scenarios to run; empty = all
	sys      System
	rep      *FaultReport
	scenario string
	tagSeq   int
}

func (f *faultRun) check(name, outcome, detail string) {
	f.rep.Checks = append(f.rep.Checks, Check{f.scenario, name, outcome, detail})
	if len(detail) > 300 {
		detail = detail[:300] + "..."
	}
	fmt.Printf("  %-4s %-22s %s  %s\n", outcome, f.scenario, name, detail)
}

// want reports whether scenario s should run and, if so, first lets the system settle
// (systems with a settle step: Patroni must have recorded its synchronous standby).
func (f *faultRun) want(s string) bool {
	if len(f.only) > 0 && !f.only[s] {
		return false
	}
	if st, ok := f.sys.(interface{ Settle(time.Duration) bool }); ok {
		if !st.Settle(120 * time.Second) {
			f.scenario = s
			f.check("cluster settled before scenario", "FAIL", "no synchronous standby recorded within 120 s")
		}
	}
	return true
}

func passFail(ok bool) string {
	if ok {
		return "PASS"
	}
	return "FAIL"
}

// ---------------------------------------------------------------- writers

type writeLog struct {
	mu        sync.Mutex
	tag       string
	acked     map[string]time.Time
	attempted map[string]bool
	incOK     int
	incTried  int
	errs      map[string]int
	ackTimes  []time.Time
}

type writers struct {
	wl   *writeLog
	stop atomic.Bool
	wg   sync.WaitGroup
}

// startWriters runs one writer per (location, entry node) pair until stopped.
func (f *faultRun) startWriters(locs []host, entries []int) *writers {
	f.tagSeq++
	w := &writers{wl: &writeLog{tag: fmt.Sprintf("%s%d", strings.ReplaceAll(f.scenario, "-", ""), f.tagSeq),
		acked: map[string]time.Time{}, attempted: map[string]bool{}, errs: map[string]int{}}}
	d := f.sys.Dialect()
	for wi := range locs {
		w.wg.Add(1)
		go func(wi int) {
			defer w.wg.Done()
			var c Conn
			for j := 0; !w.stop.Load(); j++ {
				if c == nil {
					var err error
					if c, err = f.sys.Dial(locs[wi], entries[wi]); err != nil {
						w.wl.err(err)
						time.Sleep(50 * time.Millisecond)
						continue
					}
				}
				key := fmt.Sprintf("%s-w%d-%d", w.wl.tag, wi, j)
				w.wl.mu.Lock()
				w.wl.attempted[key] = true
				w.wl.mu.Unlock()
				err := c.Exec(d.Insert(key, entries[wi]))
				if err != nil {
					w.wl.err(err)
					c.Close()
					c = nil
					time.Sleep(20 * time.Millisecond)
					continue
				}
				now := time.Now()
				w.wl.mu.Lock()
				w.wl.acked[key] = now
				w.wl.ackTimes = append(w.wl.ackTimes, now)
				w.wl.incTried++
				w.wl.mu.Unlock()
				if err := c.Exec(d.Incr); err == nil {
					w.wl.mu.Lock()
					w.wl.incOK++
					w.wl.mu.Unlock()
				} else {
					w.wl.err(err)
					c.Close()
					c = nil
				}
			}
			if c != nil {
				c.Close()
			}
		}(wi)
	}
	return w
}

func (l *writeLog) err(e error) {
	s := e.Error()
	if len(s) > 60 {
		s = s[:60]
	}
	l.mu.Lock()
	l.errs[s]++
	l.mu.Unlock()
}

func (w *writers) Stop() *writeLog { w.stop.Store(true); w.wg.Wait(); return w.wl }

// maxGap: the longest stretch without an acknowledged insert, between from and to.
func (l *writeLog) maxGap(from, to time.Time) time.Duration {
	ts := append([]time.Time{from}, l.ackTimes...)
	ts = append(ts, to)
	sort.Slice(ts, func(i, j int) bool { return ts[i].Before(ts[j]) })
	var g time.Duration
	for i := 1; i < len(ts); i++ {
		if ts[i].After(from) && ts[i-1].Before(to) {
			if d := ts[i].Sub(ts[i-1]); d > g {
				g = d
			}
		}
	}
	return g
}

func (l *writeLog) summary() string {
	return fmt.Sprintf("acked=%d attempted=%d errors=%v", len(l.acked), len(l.attempted), l.errs)
}

// ---------------------------------------------------------------- checks

// converge waits until every listed node reports the same digest.
func (f *faultRun) converge(nodes []int, timeout time.Duration) (map[int]string, bool, bool) {
	var sums map[int]string
	supported := true
	ok := waitFor(timeout, func() bool {
		sums = map[int]string{}
		set := map[string]bool{}
		for _, i := range nodes {
			s, err := f.sys.ReplicaDigest(i)
			if err == errUnsupported {
				supported = false
				return true
			}
			if err != nil {
				s = "ERR"
			}
			sums[i] = s
			set[s] = true
		}
		return len(set) == 1 && !set["ERR"]
	})
	if !supported {
		time.Sleep(2 * time.Second)
	}
	return sums, ok, supported
}

func (f *faultRun) verifyData(logs []*writeLog, nodes []int, baseCounter int64) {
	sums, ok, supported := f.converge(nodes, 90*time.Second)
	if supported {
		f.check("replicas identical", passFail(ok), fmt.Sprint(sums))
	} else {
		f.check("replicas identical", "INFO", "replica copies not readable individually; checked through the leader only")
	}
	leader := -1
	waitFor(20*time.Second, func() bool { leader = f.sys.Leader(); return leader >= 0 })
	if leader < 0 {
		f.check("final state readable", "FAIL", "no leader")
		return
	}
	c, err := f.sys.Dial(host(leader), leader)
	if err != nil {
		f.check("final state readable", "FAIL", err.Error())
		return
	}
	defer c.Close()
	var keys []string
	var ctr int64
	waitFor(20*time.Second, func() bool {
		keys, err = c.QueryStrings("SELECT k FROM ev")
		if err == nil {
			ctr, err = c.QueryInt("SELECT v FROM counter WHERE id = 1")
		}
		return err == nil
	})
	if err != nil {
		f.check("final state readable", "FAIL", err.Error())
		return
	}
	present := map[string]bool{}
	for _, k := range keys {
		present[k] = true
	}
	lost, phantom, acked, attempted := 0, 0, 0, 0
	var incOK, incTried int64
	var lostSample []string
	attemptedAll := map[string]bool{}
	for _, l := range logs {
		for k := range l.acked {
			acked++
			if !present[k] {
				lost++
				if len(lostSample) < 3 {
					lostSample = append(lostSample, k)
				}
			}
		}
		for k := range l.attempted {
			attemptedAll[k] = true
		}
		attempted += len(l.attempted)
		incOK += int64(l.incOK)
		incTried += int64(l.incTried)
	}
	tags := map[string]bool{}
	for _, l := range logs {
		tags[l.tag] = true
	}
	for _, k := range keys {
		if tags[strings.SplitN(k, "-", 2)[0]] && !attemptedAll[k] {
			phantom++
		}
	}
	f.check("no acknowledged write lost", passFail(lost == 0),
		fmt.Sprintf("acked=%d lost=%d %v (attempted=%d, rows=%d)", acked, lost, lostSample, attempted, len(keys)))
	f.check("no phantom rows", passFail(phantom == 0), fmt.Sprintf("phantoms=%d", phantom))
	lo, hi := baseCounter+incOK, baseCounter+incTried
	f.check("counter within acknowledged bounds", passFail(ctr >= lo && ctr <= hi),
		fmt.Sprintf("counter=%d expected in [%d, %d]", ctr, lo, hi))
}

func (f *faultRun) counter() int64 {
	l := f.sys.Leader()
	if l < 0 {
		return 0
	}
	c, err := f.sys.Dial(host(l), l)
	if err != nil {
		return 0
	}
	defer c.Close()
	v, _ := c.QueryInt("SELECT v FROM counter WHERE id = 1")
	return v
}

func allNodes(n int) []int {
	var a []int
	for i := 0; i < n; i++ {
		a = append(a, i)
	}
	return a
}

func without(a []int, x ...int) []int {
	var out []int
	for _, v := range a {
		skip := false
		for _, y := range x {
			skip = skip || v == y
		}
		if !skip {
			out = append(out, v)
		}
	}
	return out
}

func localWriters(nodes []int) ([]host, []int) {
	var locs []host
	for _, i := range nodes {
		locs = append(locs, host(i))
	}
	return locs, nodes
}

// ---------------------------------------------------------------- stale-read probe

// staleProbe: a writer on the leader's host sets the register to an increasing value; after
// each acknowledgement, readers on the given nodes read it. A read that starts after the
// acknowledgement and returns an older value is stale.
func (f *faultRun) staleProbe(readers []int, rounds int) (reads, stale int, maxLag time.Duration, errs int) {
	leader := f.sys.Leader()
	d := f.sys.Dialect()
	w, err := f.sys.Dial(host(leader), leader)
	if err != nil {
		return 0, 0, 0, 1
	}
	defer w.Close()
	rc := map[int]Conn{}
	for _, i := range readers {
		if rc[i], err = f.sys.Dial(host(i), i); err != nil {
			return 0, 0, 0, 1
		}
		defer rc[i].Close()
	}
	base := time.Now().UnixNano() / 1e6
	for r := 1; r <= rounds; r++ {
		v := base + int64(r)
		if w.Exec(d.Register(v)) != nil {
			errs++
			continue
		}
		acked := time.Now()
		var mu sync.Mutex
		var wg sync.WaitGroup
		for _, i := range readers {
			wg.Add(1)
			go func(c Conn) {
				defer wg.Done()
				got, err := c.QueryInt("SELECT v FROM reg WHERE id = 1")
				mu.Lock()
				defer mu.Unlock()
				if err != nil {
					errs++
					return
				}
				reads++
				if got < v {
					stale++
					// how long until this reader sees v?
					for t0 := time.Now(); time.Since(t0) < 5*time.Second; time.Sleep(2 * time.Millisecond) {
						if g, err := c.QueryInt("SELECT v FROM reg WHERE id = 1"); err == nil && g >= v {
							break
						}
					}
					if lag := time.Since(acked); lag > maxLag {
						maxLag = lag
					}
				}
			}(rc[i])
		}
		wg.Wait()
	}
	return
}

func (f *faultRun) judgeStale(stale int, maxLag time.Duration) string {
	switch readClaim[f.sys.Name()] {
	case "linearizable":
		return passFail(stale == 0)
	case "bounded":
		return passFail(maxLag <= leaseBound+5*time.Millisecond)
	}
	return "INFO"
}

// ---------------------------------------------------------------- scenarios

func runFaultSystem(name string, n int, delay time.Duration, only map[string]bool) *FaultReport {
	if fs, ok := fixedSize[name]; ok && os.Getenv("DQ_ANY_SIZE") == "" {
		n = fs
	}
	sys := newSystem(name, n)
	rep := &FaultReport{System: sys.Name(), Nodes: n, ReadMode: sys.ReadMode(), DelayMs: float64(delay.Microseconds()) / 1000}
	fmt.Printf("\n=== %s (%d nodes, one-way delay %v) — reads: %s\n", sys.Name(), n, delay, sys.ReadMode())
	SetupNet(n, delay)
	sys.Start()
	defer sys.Stop()
	defer HealAll()
	setupSchema(sys)
	f := &faultRun{sys: sys, rep: rep, only: only}
	nodes := allNodes(n)
	var logs []*writeLog

	var w *writers
	var wlog *writeLog
	var base int64
	var leader int
	_ = wlog

	if f.want("concurrent-writes") {
		// 1. healthy cluster, concurrent writers on every node
		f.scenario = "concurrent-writes"
		base = f.counter()
		w = f.startWriters(localWriters(nodes))
		time.Sleep(3 * time.Second)
		logs = append(logs, w.Stop())
		f.check("writes acknowledged", passFail(len(logs[0].acked) > 0), logs[0].summary())
		f.verifyData(logs, nodes, base)
	}

	if f.want("stale-reads-healthy") {
		// 2. stale-read probe on a healthy cluster
		f.scenario = "stale-reads-healthy"
		if n > 1 {
			leader := settledLeader(sys)
			reads, stale, lag, errs := f.staleProbe(without(nodes, leader), 100)
			f.check("read after acknowledged write (other nodes)", f.judgeStale(stale, lag),
				fmt.Sprintf("reads=%d stale=%d max-lag=%v errors=%d (claim: %s)", reads, stale, lag.Round(time.Millisecond), errs, readClaim[name]))
		}
	}

	if f.want("leader-kill") {
		// 3. kill -9 the leader under load
		f.scenario = "leader-kill"
		logs = nil
		base = f.counter()
		leader = settledLeader(sys)
		w = f.startWriters(localWriters(nodes))
		time.Sleep(time.Second)
		tKill := time.Now()
		sys.Kill(leader)
		var newLeader int
		waitFor(60*time.Second, func() bool { newLeader = sys.Leader(); return newLeader >= 0 && newLeader != leader })
		time.Sleep(2 * time.Second)
		wlog = w.Stop()
		logs = append(logs, wlog)
		f.check("new leader elected", passFail(newLeader >= 0 && newLeader != leader),
			fmt.Sprintf("n%d -> n%d; longest write outage %v", leader, newLeader, wlog.maxGap(tKill, time.Now()).Round(time.Millisecond)))
		sys.Restart(leader)
		f.verifyData(logs, nodes, base)
	}

	if f.want("partition-leader-minority") {
		// 4. leader in the minority side of a partition
		f.scenario = "partition-leader-minority"
		logs = nil
		base = f.counter()
		leader = settledLeader(sys)
		minority := []int{leader}
		if n >= 5 {
			minority = append(minority, (leader+1)%n)
		}
		majority := without(nodes, minority...)
		w = f.startWriters(localWriters(nodes))
		time.Sleep(time.Second)
		var minH, majH []host
		for _, i := range minority {
			minH = append(minH, host(i))
		}
		for _, i := range majority {
			majH = append(majH, host(i))
		}
		Partition(minH, majH)
		tCut := time.Now()
		// stale reads on the minority side while the majority moves on
		staleRes := make(chan [3]int)
		go func() {
			var served, stale, refused int
			mc, _ := sys.Dial(host(minority[len(minority)-1]), minority[len(minority)-1])
			for time.Since(tCut) < 5*time.Second {
				if mc == nil {
					break
				}
				start := time.Since(tCut)
				_, err := mc.QueryInt("SELECT count(*) FROM ev")
				if err == nil {
					served++
					if start > 2*leaseBound {
						stale++ // served well after the majority could have committed new writes
					}
				} else {
					refused++
				}
				time.Sleep(20 * time.Millisecond)
			}
			if mc != nil {
				mc.Close()
			}
			staleRes <- [3]int{served, stale, refused}
		}()
		var nl int
		ok := waitFor(60*time.Second, func() bool {
			nl = sys.Leader()
			if pg, isPG := sys.(*pgSys); isPG && os.Getenv("DQ_DEBUG") != "" {
				fmt.Printf("    %v %s\n", time.Since(tCut).Round(100*time.Millisecond), pg.debugStates())
				time.Sleep(time.Second)
			}
			return nl >= 0 && !contains(minority, nl)
		})
		f.check("majority side elects a leader", passFail(ok), fmt.Sprintf("n%d -> n%d after %v", leader, nl, time.Since(tCut).Round(time.Millisecond)))
		sr := <-staleRes
		outcome := "PASS"
		if sr[1] > 0 {
			outcome = map[string]string{"linearizable": "FAIL", "bounded": "FAIL"}[readClaim[name]]
			if outcome == "" {
				outcome = "INFO"
			}
		}
		f.check("minority-side reads after the majority moved on", outcome,
			fmt.Sprintf("served=%d (of which >%v after cut: %d) refused=%d", sr[0], 2*leaseBound, sr[1], sr[2]))
		time.Sleep(time.Second)
		HealAll()
		time.Sleep(3 * time.Second)
		wlog = w.Stop()
		logs = append(logs, wlog)
		minAcks := 0
		for k, t := range wlog.acked {
			for _, m := range minority {
				if strings.Contains(k, fmt.Sprintf("-w%d-", indexOf(nodes, m))) && t.After(tCut.Add(500*time.Millisecond)) && t.Before(tCut.Add(5*time.Second)) {
					minAcks++
				}
			}
		}
		f.check("minority side acknowledges no writes", passFail(minAcks == 0), fmt.Sprintf("acks from minority-side clients during the partition: %d", minAcks))
		f.verifyData(logs, nodes, base)
	}

	if f.want("isolated-server") {
		// 5. isolated server: one non-leader node cut off from everyone
		f.scenario = "isolated-server"
		logs = nil
		base = f.counter()
		leader = settledLeader(sys)
		iso := (leader + 1) % n
		w = f.startWriters(localWriters(nodes))
		time.Sleep(500 * time.Millisecond)
		tCutStart := time.Now()
		Isolate(host(iso), n)
		tIso := time.Now() // every rule installed
		install := tIso.Sub(tCutStart)
		ic, _ := sys.Dial(host(iso), iso)
		var served, staleServed, refused int
		var lastStart time.Duration
		if ic != nil {
			for time.Since(tIso) < 4*time.Second {
				start := time.Since(tIso) // classify by when the read started
				if _, err := ic.QueryInt("SELECT count(*) FROM ev"); err == nil {
					served++
					lastStart = start
					if start > 2*leaseBound {
						staleServed++
					}
				} else {
					refused++
				}
				time.Sleep(20 * time.Millisecond)
			}
			ic.Close()
		}
		outcome := "PASS"
		if staleServed > 0 {
			outcome = map[string]string{"linearizable": "FAIL", "bounded": "FAIL"}[readClaim[name]]
			if outcome == "" {
				outcome = "INFO"
			}
		}
		f.check("isolated node's reads", outcome, fmt.Sprintf("served=%d (started >%v after isolation: %d; last served read started %v after) refused=%d; cut took %v to install",
			served, 2*leaseBound, staleServed, lastStart.Round(time.Millisecond), refused, install.Round(time.Millisecond)))
		HealAll()
		time.Sleep(2 * time.Second)
		wlog = w.Stop()
		logs = append(logs, wlog)
		isoAcks := 0
		for k, t := range wlog.acked {
			if strings.Contains(k, fmt.Sprintf("-w%d-", iso)) && t.After(tIso.Add(500*time.Millisecond)) && t.Before(tIso.Add(4*time.Second)) {
				isoAcks++
			}
		}
		f.check("isolated node acknowledges no writes", passFail(isoAcks == 0), fmt.Sprintf("acks: %d", isoAcks))
		f.check("rest of cluster keeps writing", passFail(wlog.maxGap(tIso, tIso.Add(4*time.Second)) < 2*time.Second),
			fmt.Sprintf("longest write outage %v", wlog.maxGap(tIso, tIso.Add(4*time.Second)).Round(time.Millisecond)))
		f.verifyData(logs, nodes, base)
	}

	if f.want("isolated-client") {
		// 6. isolated client: a client host loses its network mid-stream, then comes back
		f.scenario = "isolated-client"
		logs = nil
		base = f.counter()
		leader = settledLeader(sys)
		entry := (leader + 1) % n
		w = f.startWriters([]host{clientHost(0), host(entry)}, []int{entry, entry})
		time.Sleep(time.Second)
		Isolate(clientHost(0), n)
		tc := time.Now()
		time.Sleep(3 * time.Second)
		HealAll()
		th := time.Now()
		time.Sleep(4 * time.Second)
		wlog = w.Stop()
		logs = append(logs, wlog)
		during, after := 0, 0
		for k, t := range wlog.acked {
			if strings.Contains(k, "-w0-") {
				if t.After(tc.Add(100*time.Millisecond)) && t.Before(th) {
					during++
				}
				if t.After(th) {
					after++
				}
			}
		}
		f.check("cut-off client gets no acknowledgements", passFail(during == 0), fmt.Sprintf("acks while isolated: %d", during))
		f.check("client recovers after heal", passFail(after > 0), fmt.Sprintf("acks after heal: %d; %s", after, wlog.summary()))
		f.verifyData(logs, nodes, base)
	}

	return rep
}

func contains(a []int, x int) bool { return indexOf(a, x) >= 0 }
func indexOf(a []int, x int) int {
	for i, v := range a {
		if v == x {
			return i
		}
	}
	return -1
}

func runFaults(args []string) {
	fs := flag.NewFlagSet("faults", flag.ExitOnError)
	systems := fs.String("systems", "proto-bcast-lease,dqlite,rqlite-weak,postgres,litefs,sqld,bedrock,etcd", "systems")
	n := fs.Int("n", 5, "cluster size (postgres: 3)")
	delay := fs.Duration("delay", time.Millisecond, "one-way delay")
	out := fs.String("out", "results/faults.json", "results file (merged by system)")
	scen := fs.String("scenarios", "", "comma-separated scenarios to run (default all)")
	simDiskFlags(fs)
	fs.Parse(args)
	only := map[string]bool{}
	for _, s := range strings.Split(*scen, ",") {
		if s != "" {
			only[s] = true
		}
	}
	rand.Seed(time.Now().UnixNano())
	var all []*FaultReport
	if b, err := os.ReadFile(*out); err == nil {
		json.Unmarshal(b, &all)
	}
	for _, name := range strings.Split(*systems, ",") {
		r := runFaultSystem(name, *n, *delay, only)
		replaced := false
		for i, x := range all {
			if x.System == r.System {
				all[i], replaced = r, true
			}
		}
		if !replaced {
			all = append(all, r)
		}
		b, _ := json.MarshalIndent(all, "", " ")
		os.MkdirAll("results", 0o755)
		if err := os.WriteFile(*out, b, 0o644); err != nil {
			log.Print(err)
		}
	}
	fmt.Println("\nSUMMARY")
	for _, r := range all {
		c := map[string]int{}
		for _, ck := range r.Checks {
			c[ck.Outcome]++
		}
		fmt.Printf("  %-20s PASS=%d FAIL=%d INFO=%d\n", r.System, c["PASS"], c["FAIL"], c["INFO"])
		for _, ck := range r.Checks {
			if ck.Outcome == "FAIL" {
				fmt.Printf("      FAIL %s / %s: %s\n", ck.Scenario, ck.Name, ck.Detail)
			}
		}
	}
}

// settledLeader waits (up to 30 s) for the system to report a leader before a scenario aims
// a fault at it; right after a previous scenario a system may briefly report none, and a
// scenario built around "node -1" would never cut off the real leader.
func settledLeader(sys System) int {
	l := -1
	waitFor(30*time.Second, func() bool { l = sys.Leader(); return l >= 0 })
	return l
}
