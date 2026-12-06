//go:build ignore

// Superseded by matrix.go (cross-system benchmark); kept for reference. Used the old delay proxy.

package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math/rand"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"dqbench/godqlite/client"
)

type BenchResult struct {
	System      string  `json:"system"`
	ReadMode    string  `json:"read_mode"`
	Measurement string  `json:"measurement"`
	DelayMs     float64 `json:"delay_ms"`
	SingleWrite float64 `json:"single_write_p50_ms"` // one client on a non-leader node, idle cluster
	SingleRead  float64 `json:"single_read_p50_ms"`
	WriteP50    float64 `json:"write_p50_ms"`
	WriteP99    float64 `json:"write_p99_ms"`
	ReadP50     float64 `json:"read_p50_ms"`
	ReadP99     float64 `json:"read_p99_ms"`
	OpsPerSec   float64 `json:"ops_per_s"`
	ReadsPerSec float64 `json:"reads_per_s"`
	WritesPerS  float64 `json:"writes_per_s"`
	RemoteRP50  float64 `json:"remote_read_p50_ms"`  // loaded, clients on non-leader nodes only
	RemoteWP50  float64 `json:"remote_write_p50_ms"` // loaded, clients on non-leader nodes only
	Errors      int     `json:"errors"`
	ErrSample   string  `json:"err_sample,omitempty"`
}

type execer interface {
	read(k int) error
	write(k int) error
	close()
}

const nKeys = 1000

func readSQL(k int) string { return fmt.Sprintf("SELECT v, r FROM kv WHERE k = %d", k) }
func writeSQL(k int) string {
	return fmt.Sprintf("UPDATE kv SET v = v + 1, r = random() WHERE k = %d", k)
}

const setupTable = "CREATE TABLE kv(k INTEGER PRIMARY KEY, v INTEGER NOT NULL, r INTEGER NOT NULL)"
const setupRows = "INSERT INTO kv SELECT x, 0, 0 FROM (WITH RECURSIVE c(x) AS (SELECT 1 UNION ALL SELECT x + 1 FROM c WHERE x < 1000) SELECT x FROM c)"

// --- prototype client
type pExec struct{ p *PClient }

func (e pExec) do(q string) error {
	if r := e.p.Q(q); !r.OK {
		return fmt.Errorf("%s", r.Err)
	}
	return nil
}
func (e pExec) read(k int) error  { return e.do(readSQL(k)) }
func (e pExec) write(k int) error { return e.do(writeSQL(k)) }
func (e pExec) close()            { e.p.Close() }

// --- dqlite client (database/sql over go-dqlite's driver; always talks to the leader)
type dExec struct{ db *sql.DB }

func (e dExec) read(k int) error {
	var v, r int64
	return e.db.QueryRow(readSQL(k)).Scan(&v, &r)
}

// dqlite executes one write transaction at a time and fails concurrent ones with
// "database is locked" instead of queueing them; applications retry, and so do we.
// The retries are part of the measured latency.
func (e dExec) write(k int) error {
	deadline := time.Now().Add(10 * time.Second)
	for {
		_, err := e.db.Exec(writeSQL(k))
		if err == nil || !strings.Contains(err.Error(), "locked") || time.Now().After(deadline) {
			return err
		}
		time.Sleep(time.Duration(200+rand.Intn(800)) * time.Microsecond)
	}
}
func (e dExec) close() {}

func pct(d []time.Duration, p float64) float64 {
	if len(d) == 0 {
		return 0
	}
	sort.Slice(d, func(i, j int) bool { return d[i] < d[j] })
	i := int(p * float64(len(d)-1))
	return float64(d[i].Microseconds()) / 1000
}

func benchOne(system string, delay time.Duration, dur time.Duration, perNode int, writeFrac float64) BenchResult {
	flags := map[string][]string{"raft": nil, "bcast": {"-bcast"},
		"raft-leader": {"-leader-reads"}, "bcast-leader": {"-bcast", "-leader-reads"},
		"raft-lease": {"-lease-reads"}, "bcast-lease": {"-bcast", "-lease-reads"}}
	if _, ok := flags[system]; !ok && system != "dqlite" {
		log.Fatalf("unknown system %q", system)
	}
	kind := "proto"
	if system == "dqlite" {
		kind = "dq"
	}
	dirName := strings.ReplaceAll(fmt.Sprintf("bench-%s-%v", system, delay), ".", "_")
	cl := NewCluster(kind, 5, "/tmp/dqbench/"+dirName, delay, flags[system]...)
	cl.Start()
	defer cl.Stop()
	res := BenchResult{System: system, DelayMs: float64(delay.Microseconds()) / 1000,
		ReadMode: "committed-barrier", Measurement: "completions-in-window; latency includes drain for requests started in-window"}
	if strings.HasSuffix(system, "-leader") {
		res.ReadMode = "leader-local-serializable"
	}
	if kind == "dq" {
		res.ReadMode = "dqlite-leader"
	}
	if strings.HasSuffix(system, "-lease") {
		res.ReadMode = "experimental-bounded-delay-lease"
	}

	// connections and leader
	var mk func(i int) execer
	leader := 0
	if kind == "dq" {
		dbs := map[int]*sql.DB{}
		for i := 0; i < 5; i++ {
			dbs[i] = cl.DQDB(i)
			dbs[i].SetMaxOpenConns(perNode + 1)
			dbs[i].SetMaxIdleConns(perNode + 1)
			defer dbs[i].Close()
		}
		mk = func(i int) execer { return dExec{dbs[i]} }
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		if lc, err := client.FindLeader(ctx, cl.dqStore()); err == nil {
			if li, err := lc.Leader(ctx); err == nil {
				for i := 0; i < 5; i++ {
					if li.Address == addr(dqBase+i) {
						leader = i
					}
				}
			}
			lc.Close()
		}
		cancel()
		if _, err := dbs[0].Exec(setupTable); err != nil {
			log.Fatalf("dqlite setup: %v", err)
		}
		if _, err := dbs[0].Exec(setupRows); err != nil {
			log.Fatalf("dqlite setup: %v", err)
		}
	} else {
		mk = func(i int) execer {
			p, err := DialProto(i)
			if err != nil {
				log.Fatal(err)
			}
			return pExec{p}
		}
		var dt time.Duration
		leader, dt = waitLeader(cl, -1, 10*time.Second)
		if leader < 0 {
			log.Fatalf("no leader after %v", dt)
		}
		for _, q := range []string{setupTable, setupRows} {
			if r := pq(leader, q); !r.OK {
				log.Fatalf("proto setup: %s", r.Err)
			}
		}
		waitConverged(cl, []int{0, 1, 2, 3, 4}, 10*time.Second)
	}
	time.Sleep(500 * time.Millisecond)

	// single client on a non-leader node, idle cluster: pure latency
	f := (leader + 1) % 5
	e := mk(f)
	var ws, rs []time.Duration
	for i := 0; i < 40; i++ {
		t0 := time.Now()
		if e.write(rand.Intn(nKeys)+1) == nil {
			ws = append(ws, time.Since(t0))
		}
	}
	for i := 0; i < 100; i++ {
		t0 := time.Now()
		if e.read(rand.Intn(nKeys)+1) == nil {
			rs = append(rs, time.Since(t0))
		}
	}
	e.close()
	res.SingleWrite, res.SingleRead = pct(ws, 0.5), pct(rs, 0.5)

	// loaded: perNode closed-loop clients on every node, writeFrac writes
	var mu sync.Mutex
	var wl, rl, rwl, rrl []time.Duration
	var nr, nw int
	start := time.Now()
	warm := start.Add(2 * time.Second)
	end := warm.Add(dur)
	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		for c := 0; c < perNode; c++ {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				e := mk(i)
				defer e.close()
				rng := rand.New(rand.NewSource(time.Now().UnixNano() + int64(i)))
				var lw, lrd []time.Duration
				var cr, cw, errs int
				var sample string
				for time.Now().Before(end) {
					k := rng.Intn(nKeys) + 1
					isW := rng.Float64() < writeFrac
					t0 := time.Now()
					var err error
					if isW {
						err = e.write(k)
					} else {
						err = e.read(k)
					}
					el := time.Since(t0)
					completedInWindow := time.Now().Before(end)
					if t0.Before(warm) {
						continue
					}
					if err != nil {
						errs++
						sample = err.Error()
						continue
					}
					if isW {
						lw = append(lw, el)
						if completedInWindow {
							cw++
						}
					} else {
						lrd = append(lrd, el)
						if completedInWindow {
							cr++
						}
					}
				}
				mu.Lock()
				wl, rl = append(wl, lw...), append(rl, lrd...)
				if i != leader {
					rwl, rrl = append(rwl, lw...), append(rrl, lrd...)
				}
				nr, nw = nr+cr, nw+cw
				res.Errors += errs
				if sample != "" {
					res.ErrSample = sample
				}
				mu.Unlock()
			}(i)
		}
	}
	wg.Wait()
	secs := dur.Seconds()
	res.WriteP50, res.WriteP99 = pct(wl, 0.5), pct(wl, 0.99)
	res.ReadP50, res.ReadP99 = pct(rl, 0.5), pct(rl, 0.99)
	res.RemoteRP50, res.RemoteWP50 = pct(rrl, 0.5), pct(rwl, 0.5)
	res.ReadsPerSec, res.WritesPerS = float64(nr)/secs, float64(nw)/secs
	res.OpsPerSec = res.ReadsPerSec + res.WritesPerS
	return res
}

func runBench(args []string) {
	fs := flag.NewFlagSet("bench", flag.ExitOnError)
	delays := fs.String("delays", "500us,5ms,20ms", "one-way delays")
	systems := fs.String("systems", "dqlite,raft-leader,bcast-leader", "systems")
	dur := fs.Duration("dur", 15*time.Second, "measured duration per run")
	perNode := fs.Int("clients", 4, "closed-loop clients per node")
	wf := fs.Float64("writes", 0.2, "write fraction")
	out := fs.String("out", "results-current.json", "output file")
	fs.Parse(args)
	var all []BenchResult
	for _, ds := range strings.Split(*delays, ",") {
		d, err := time.ParseDuration(ds)
		if err != nil {
			log.Fatal(err)
		}
		for _, s := range strings.Split(*systems, ",") {
			r := benchOne(s, d, *dur, *perNode, *wf)
			fmt.Printf("%-10s delay=%-6v single(w=%.2fms r=%.3fms) loaded: w p50=%.2f p99=%.2f r p50=%.3f p99=%.2f ms (non-leader nodes: r p50=%.3f w p50=%.2f)  %.0f ops/s (%.0f r/s %.0f w/s) errors=%d %s\n",
				r.System, d, r.SingleWrite, r.SingleRead, r.WriteP50, r.WriteP99, r.ReadP50, r.ReadP99, r.RemoteRP50, r.RemoteWP50, r.OpsPerSec, r.ReadsPerSec, r.WritesPerS, r.Errors, r.ErrSample)
			all = append(all, r)
			b, _ := json.MarshalIndent(all, "", " ")
			os.WriteFile(*out, b, 0o644)
		}
	}
}
