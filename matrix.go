package main

// `dqbench matrix`: throughput and latency of each system over cluster sizes and write fractions.
// Closed-loop clients, -clients-per-node on every node (one client on a single node), so no host
// is oversaturated. Each client talks to its own node (the node forwards writes to the leader
// where the system does that) except PostgreSQL,
// whose clients send writes to the primary and reads to their own standby.

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type MatrixResult struct {
	System       string   `json:"system"`
	ReadMode     string   `json:"read_mode"`
	Nodes        int      `json:"nodes"`
	WriteFrac    float64  `json:"write_frac"`
	Clients      int      `json:"clients"`
	DelayMs      float64  `json:"delay_ms"`
	FsyncUs      *float64 `json:"fsync_us,omitempty"` // simulated disk flush time; absent: tmpfs, no flush cost
	DurS         float64  `json:"dur_s"`
	OpsPerSec    float64  `json:"ops_per_s"`
	ReadsPerSec  float64  `json:"reads_per_s"`
	WritesPerSec float64  `json:"writes_per_s"`
	// Percentiles weight every client equally: each sample counts 1/(that client's sample count).
	// Closed-loop clients with fast requests (e.g. on the leader's node) would otherwise supply
	// most of the samples and pull the pooled percentiles towards their latency.
	ReadP50  float64 `json:"read_p50_ms"`
	ReadP99  float64 `json:"read_p99_ms"`
	WriteP50 float64 `json:"write_p50_ms"`
	WriteP99 float64 `json:"write_p99_ms"`
	// the same percentiles over all samples pooled, as earlier runs reported them
	PooledReadP50  float64 `json:"pooled_read_p50_ms"`
	PooledReadP99  float64 `json:"pooled_read_p99_ms"`
	PooledWriteP50 float64 `json:"pooled_write_p50_ms"`
	PooledWriteP99 float64 `json:"pooled_write_p99_ms"`
	IdleWriteP50   float64 `json:"idle_write_p50_ms"` // one client on a non-leader node, idle cluster
	IdleReadP50    float64 `json:"idle_read_p50_ms"`
	// bytes sent between hosts during the measured window, per completed operation
	ReplBytesPerOp float64 `json:"repl_bytes_per_op"` // node -> node only
	NetBytesPerOp  float64 `json:"net_bytes_per_op"`  // all cross-host traffic, clients included
	ReplMBps       float64 `json:"repl_mb_per_s"`
	CPUBusy        float64 `json:"cpu_busy"` // fraction of the host's CPUs busy during the window (all processes, clients included)
	Errors         int     `json:"errors"`
	ErrSample      string  `json:"err_sample,omitempty"`
}

// fixedSize: cluster size used by the fault tests regardless of -n (PostgreSQL: the 3 Patroni
// nodes; the matrix runs PostgreSQL at every size, with plain read replicas beyond 3).
var fixedSize = map[string]int{"postgres": 3}

func runMatrix(args []string) {
	fs := flag.NewFlagSet("matrix", flag.ExitOnError)
	systems := fs.String("systems", "proto-bcast-lease,rqlite-weak,dqlite,postgres,litefs,sqld,bedrock,etcd", "systems")
	sizes := fs.String("sizes", "1,5,10,20", "cluster sizes")
	writes := fs.String("writes", "0,0.05,0.1,0.5,0.9,1", "write fractions")
	perNode := fs.Int("clients-per-node", 1, "closed-loop clients per node (a single node gets one client)")
	dur := fs.Duration("dur", 10*time.Second, "measured duration per cell")
	warm := fs.Duration("warm", 2*time.Second, "warm-up per cell")
	delay := fs.Duration("delay", 250*time.Microsecond, "one-way delay between hosts")
	out := fs.String("out", "results/matrix.json", "results file (merged by system/nodes/write_frac)")
	diag := fs.Bool("diag", false, "print per-node lease diagnostics after each cell (prototype only)")
	simDiskFlags(fs)
	fs.Parse(args)

	all := loadMatrix(*out)
	var wfs []float64
	for _, w := range strings.Split(*writes, ",") {
		f, err := strconv.ParseFloat(w, 64)
		if err != nil {
			log.Fatal(err)
		}
		wfs = append(wfs, f)
	}
	for _, name := range strings.Split(*systems, ",") {
		done := map[int]bool{}
		for _, ns := range strings.Split(*sizes, ",") {
			n := atoi(ns)
			if done[n] {
				continue
			}
			done[n] = true
			sys := newSystem(name, n)
			SetupNet(n, *delay)
			t0 := time.Now()
			sys.Start()
			leader := setupSchema(sys)
			log.Printf("%s n=%d up in %v, leader n%d", name, n, time.Since(t0).Round(time.Millisecond), leader)
			iw, ir := idleLatency(sys, leader)
			// a few clients per host so the hosts aren't oversaturated; one node measures what a
			// single client gets with no replication at all
			clients := *perNode * n
			if n == 1 {
				clients = 1
			}
			for _, wf := range wfs {
				if ps, ok := sys.(*protoSys); ok && *diag {
					ps.diagReset()
				}
				r := loadCell(sys, wf, clients, *warm, *dur)
				r.Nodes, r.DelayMs, r.IdleWriteP50, r.IdleReadP50 = n, float64(delay.Microseconds())/1000, iw, ir
				if fsyncDelay >= 0 {
					us := float64(fsyncDelay.Microseconds())
					r.FsyncUs = &us
				}
				fmt.Printf("%-18s n=%-3d w=%3.0f%%  %7.0f ops/s (%6.0f r/s %6.0f w/s)  r p50/p99 %.2f/%.2f  w p50/p99 %.2f/%.2f ms  idle w/r %.2f/%.2f  cpu=%.0f%%  err=%d %s\n",
					name, n, wf*100, r.OpsPerSec, r.ReadsPerSec, r.WritesPerSec, r.ReadP50, r.ReadP99, r.WriteP50, r.WriteP99, iw, ir, r.CPUBusy*100, r.Errors, r.ErrSample)
				if ps, ok := sys.(*protoSys); ok && *diag {
					ps.diagPrint()
				}
				all = mergeMatrix(all, r)
				saveMatrix(*out, all)
			}
			sys.Stop()
		}
	}
}

// setupSchema creates the tables through the leader and returns its index.
func setupSchema(sys System) int {
	leader := -1
	waitFor(60*time.Second, func() bool { leader = sys.Leader(); return leader >= 0 })
	if leader < 0 {
		log.Fatalf("%s: no leader", sys.Name())
	}
	c, err := sys.Dial(host(leader), leader)
	if err != nil {
		log.Fatalf("%s: dial leader: %v", sys.Name(), err)
	}
	defer c.Close()
	for _, q := range sys.Dialect().Setup {
		if err := c.Exec(q); err != nil {
			log.Fatalf("%s: setup %q: %v", sys.Name(), q, err)
		}
	}
	// let followers apply the schema before reads start
	waitFor(20*time.Second, func() bool {
		for i := 0; i < sys.N(); i++ {
			rc, err := sys.Dial(host(i), i)
			if err != nil {
				return false
			}
			_, err = rc.QueryInt("SELECT count(*) FROM kv")
			rc.Close()
			if err != nil {
				return false
			}
		}
		return true
	})
	return leader
}

func idleLatency(sys System, leader int) (float64, float64) {
	f := 0
	if sys.N() > 1 {
		f = (leader + 1) % sys.N()
	}
	c, err := sys.Dial(host(f), f)
	if err != nil {
		return 0, 0
	}
	defer c.Close()
	d := sys.Dialect()
	var ws, rs []time.Duration
	for i := 0; i < 30; i++ {
		t0 := time.Now()
		if err := c.Exec(d.WriteKV(rand.Intn(1000) + 1)); err == nil {
			ws = append(ws, time.Since(t0))
		} else if i == 0 {
			log.Printf("%s: idle write from n%d: %v", sys.Name(), f, err)
		}
	}
	for i := 0; i < 100; i++ {
		t0 := time.Now()
		if _, err := c.QueryInt(d.ReadKV(rand.Intn(1000) + 1)); err == nil {
			rs = append(rs, time.Since(t0))
		}
	}
	return pct(ws, 0.5), pct(rs, 0.5)
}

func loadCell(sys System, wf float64, clients int, warm, dur time.Duration) MatrixResult {
	res := MatrixResult{System: sys.Name(), ReadMode: sys.ReadMode(), WriteFrac: wf, Clients: clients, DurS: dur.Seconds()}
	d := sys.Dialect()
	conns := make([]Conn, clients)
	for c := range conns {
		i := c % sys.N()
		var err error
		if conns[c], err = sys.Dial(host(i), i); err != nil {
			log.Fatalf("%s: dial: %v", sys.Name(), err)
		}
	}
	var mu sync.Mutex
	var wl, rl [][]time.Duration // per client
	var nr, nw int
	start := time.Now()
	measure := start.Add(warm)
	end := measure.Add(dur)
	counters := make(chan [4]int64, 1)
	go func() {
		time.Sleep(time.Until(measure))
		r0, n0 := NetBytes()
		b0, t0 := cpuTicks()
		time.Sleep(time.Until(end))
		r1, n1 := NetBytes()
		b1, t1 := cpuTicks()
		if t1 > t0 {
			res.CPUBusy = float64(b1-b0) / float64(t1-t0)
		}
		counters <- [4]int64{r0, n0, r1, n1}
	}()
	var wg sync.WaitGroup
	for c := range conns {
		wg.Add(1)
		go func(c int) {
			defer wg.Done()
			e := conns[c]
			defer e.Close()
			rng := rand.New(rand.NewSource(time.Now().UnixNano() + int64(c)))
			var lw, lr []time.Duration
			var cr, cw, errs int
			var sample string
			for time.Now().Before(end) {
				k := rng.Intn(1000) + 1
				isW := rng.Float64() < wf
				t0 := time.Now()
				var err error
				if isW {
					err = e.Exec(d.WriteKV(k))
				} else {
					_, err = e.QueryInt(d.ReadKV(k))
				}
				t1 := time.Now()
				if t0.Before(measure) || t1.After(end) {
					continue
				}
				if err != nil {
					errs++
					sample = err.Error()
					time.Sleep(10 * time.Millisecond)
					continue
				}
				if isW {
					lw = append(lw, t1.Sub(t0))
					cw++
				} else {
					lr = append(lr, t1.Sub(t0))
					cr++
				}
			}
			mu.Lock()
			wl, rl = append(wl, lw), append(rl, lr)
			nr, nw = nr+cr, nw+cw
			res.Errors += errs
			if sample != "" {
				res.ErrSample = sample
			}
			mu.Unlock()
		}(c)
	}
	wg.Wait()
	secs := dur.Seconds()
	res.WriteP50, res.WriteP99 = wpct(wl, 0.5), wpct(wl, 0.99)
	res.ReadP50, res.ReadP99 = wpct(rl, 0.5), wpct(rl, 0.99)
	pw, pr := flatten(wl), flatten(rl)
	res.PooledWriteP50, res.PooledWriteP99 = pct(pw, 0.5), pct(pw, 0.99)
	res.PooledReadP50, res.PooledReadP99 = pct(pr, 0.5), pct(pr, 0.99)
	res.ReadsPerSec, res.WritesPerSec = float64(nr)/secs, float64(nw)/secs
	res.OpsPerSec = res.ReadsPerSec + res.WritesPerSec
	if b := <-counters; nr+nw > 0 {
		ops := float64(nr + nw)
		res.ReplBytesPerOp = float64(b[2]-b[0]) / ops
		res.NetBytesPerOp = float64(b[3]-b[1]) / ops
		res.ReplMBps = float64(b[2]-b[0]) / secs / 1e6
	}
	if len(res.ErrSample) > 200 {
		res.ErrSample = res.ErrSample[:200]
	}
	return res
}

func loadMatrix(path string) []MatrixResult {
	var all []MatrixResult
	if b, err := os.ReadFile(path); err == nil {
		json.Unmarshal(b, &all)
	}
	return all
}

func mergeMatrix(all []MatrixResult, r MatrixResult) []MatrixResult {
	for i, x := range all {
		if x.System == r.System && x.Nodes == r.Nodes && x.WriteFrac == r.WriteFrac {
			all[i] = r
			return all
		}
	}
	return append(all, r)
}

func saveMatrix(path string, all []MatrixResult) {
	os.MkdirAll(filepath.Dir(path), 0o755)
	b, _ := json.MarshalIndent(all, "", " ")
	os.WriteFile(path, b, 0o644)
}

func pct(d []time.Duration, p float64) float64 {
	if len(d) == 0 {
		return 0
	}
	sort.Slice(d, func(i, j int) bool { return d[i] < d[j] })
	return float64(d[int(p*float64(len(d)-1))].Microseconds()) / 1000
}

func flatten(per [][]time.Duration) []time.Duration {
	var out []time.Duration
	for _, d := range per {
		out = append(out, d...)
	}
	return out
}

// wpct: the p-quantile of the samples of all clients, each client's samples together weighing
// the same (a client with no samples of this kind is left out).
func wpct(per [][]time.Duration, p float64) float64 {
	type ws struct {
		d time.Duration
		w float64
	}
	var all []ws
	clients := 0
	for _, d := range per {
		if len(d) == 0 {
			continue
		}
		clients++
		for _, x := range d {
			all = append(all, ws{x, 1 / float64(len(d))})
		}
	}
	if len(all) == 0 {
		return 0
	}
	sort.Slice(all, func(i, j int) bool { return all[i].d < all[j].d })
	target, acc := p*float64(clients), 0.0
	for _, x := range all {
		acc += x.w
		if acc >= target {
			return float64(x.d.Microseconds()) / 1000
		}
	}
	return float64(all[len(all)-1].d.Microseconds()) / 1000
}

// cpuTicks: busy and total jiffies over all CPUs, from /proc/stat (0, 0 if unavailable).
func cpuTicks() (busy, total int64) {
	b, err := os.ReadFile("/proc/stat")
	if err != nil {
		return 0, 0
	}
	line := strings.SplitN(string(b), "\n", 2)[0]
	f := strings.Fields(line)
	for i, v := range f[1:] {
		x, _ := strconv.ParseInt(v, 10, 64)
		total += x
		if i != 3 && i != 4 { // idle, iowait
			busy += x
		}
	}
	return busy, total
}
