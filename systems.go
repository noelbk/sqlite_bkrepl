package main

// A common interface over the systems compared in the article, so the benchmark matrix and
// the fault tests run the same workload and checks against each of them.

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"

	"dqbench/godqlite/client"
	"dqbench/godqlite/driver"
	"dqbench/proto"
)

const (
	protoPeerPort   = 7200
	protoClientPort = 7300
	dqPort          = 7400
	rqHTTPPort      = 4001
	rqRaftPort      = 4002
	pgPort          = 5432
	dataRoot        = "/tmp/dqbench/"
)

// Conn is one client session. Exec runs a write; QueryInt runs a read returning one integer.
type Conn interface {
	Exec(q string) error
	QueryInt(q string) (int64, error)
	QueryStrings(q string) ([]string, error) // first column of every row
	Close()
}

type System interface {
	Name() string
	N() int
	ReadMode() string
	Start()
	Stop()
	Kill(i int)
	Restart(i int)
	Leader() int // index of the leader/primary, -1 if none is known
	// Dial opens a session for a client located at `from` whose entry point is node i.
	Dial(from host, i int) (Conn, error)
	Dialect() Dialect
	// ReplicaDigest is a digest of node i's own copy of the data, read locally.
	ReplicaDigest(i int) (string, error)
}

var errUnsupported = errors.New("unsupported")

// ---------------------------------------------------------------- SQL dialects

type Dialect struct {
	Setup    []string
	ReadKV   func(k int) string
	WriteKV  func(k int) string
	Faults   []string // tables for the fault tests
	Insert   func(key string, node int) string
	Incr     string
	Register func(v int64) string // set the single-row register used by the stale-read probe
}

var sqliteDialect = Dialect{
	Setup: []string{
		"CREATE TABLE kv(k INTEGER PRIMARY KEY, v INTEGER NOT NULL, r INTEGER NOT NULL)",
		"INSERT INTO kv SELECT x, 0, 0 FROM (WITH RECURSIVE c(x) AS (SELECT 1 UNION ALL SELECT x + 1 FROM c WHERE x < 1000) SELECT x FROM c)",
		"CREATE TABLE ev(k TEXT PRIMARY KEY, node INTEGER NOT NULL)",
		"CREATE TABLE counter(id INTEGER PRIMARY KEY, v INTEGER NOT NULL)",
		"INSERT INTO counter VALUES(1, 0)",
		"CREATE TABLE reg(id INTEGER PRIMARY KEY, v INTEGER NOT NULL)",
		"INSERT INTO reg VALUES(1, 0)",
	},
	ReadKV:  func(k int) string { return fmt.Sprintf("SELECT v FROM kv WHERE k = %d", k) },
	WriteKV: func(k int) string { return fmt.Sprintf("UPDATE kv SET v = v + 1, r = random() WHERE k = %d", k) },
	Insert: func(key string, node int) string {
		return fmt.Sprintf("INSERT INTO ev(k, node) VALUES('%s', %d)", key, node)
	},
	Incr:     "UPDATE counter SET v = v + 1 WHERE id = 1",
	Register: func(v int64) string { return fmt.Sprintf("UPDATE reg SET v = %d WHERE id = 1", v) },
}

var pgDialect = Dialect{
	Setup: []string{
		"CREATE TABLE kv(k INTEGER PRIMARY KEY, v BIGINT NOT NULL, r BIGINT NOT NULL)",
		"INSERT INTO kv SELECT x, 0, 0 FROM generate_series(1, 1000) x",
		"CREATE TABLE ev(k TEXT PRIMARY KEY, node INTEGER NOT NULL)",
		"CREATE TABLE counter(id INTEGER PRIMARY KEY, v BIGINT NOT NULL)",
		"INSERT INTO counter VALUES(1, 0)",
		"CREATE TABLE reg(id INTEGER PRIMARY KEY, v BIGINT NOT NULL)",
		"INSERT INTO reg VALUES(1, 0)",
	},
	ReadKV: sqliteDialect.ReadKV,
	WriteKV: func(k int) string {
		return fmt.Sprintf("UPDATE kv SET v = v + 1, r = (random() * 1e9)::bigint WHERE k = %d", k)
	},
	Insert:   sqliteDialect.Insert,
	Incr:     sqliteDialect.Incr,
	Register: sqliteDialect.Register,
}

// digestQueries summarise a replica's copy of the data; the same text works in SQLite and PG.
var digestQueries = []string{
	"SELECT count(*) FROM kv", "SELECT coalesce(sum(v), 0) FROM kv", "SELECT coalesce(sum(r % 1000003), 0) FROM kv",
	"SELECT count(*) FROM ev", "SELECT v FROM counter WHERE id = 1", "SELECT v FROM reg WHERE id = 1",
}

// sqlDigest reads digestQueries plus every ev key through c and hashes them.
func sqlDigest(c Conn) (string, error) {
	h := sha256.New()
	for _, q := range digestQueries {
		v, err := c.QueryInt(q)
		if err != nil {
			return "", err
		}
		fmt.Fprintf(h, "%d;", v)
	}
	keys, err := c.QueryStrings("SELECT k FROM ev ORDER BY k")
	if err != nil {
		return "", err
	}
	for _, k := range keys {
		fmt.Fprintf(h, "%s,", k)
	}
	return hex.EncodeToString(h.Sum(nil))[:12], nil
}

// ---------------------------------------------------------------- process management

type procs struct {
	mu sync.Mutex
	m  map[int]*exec.Cmd
}

// simDisk: when fsyncDelay >= 0, every node process runs under `dqbench fsyncwrap`, which
// makes its sync calls wait for a simulated flush of that long (see fsyncwrap.go); -1 leaves
// node data on the bare tmpfs, where fsync is free. fsyncLog reports which sync calls happen.
var (
	fsyncDelay time.Duration = -1
	fsyncLog   bool
)

// simDiskFlags adds -fsync and -fsync-log to a command's flags.
func simDiskFlags(fs *flag.FlagSet) {
	fs.DurationVar(&fsyncDelay, "fsync", -1, "simulated disk: each node's syncs wait for a flush of this long (-1: none, tmpfs)")
	fs.BoolVar(&fsyncLog, "fsync-log", false, "log the kinds of sync calls each node process makes (implies -fsync 0 if unset)")
}

func (p *procs) spawn(i int, uid int, logf string, name string, args ...string) {
	if fsyncDelay >= 0 || fsyncLog {
		wa := []string{"fsyncwrap", "-delay", max(fsyncDelay, 0).String()}
		if fsyncLog {
			wa = append(wa, "-log")
			if v := os.Getenv("DQBENCH_FSYNC_LOGNR"); v != "" {
				wa = append(wa, "-lognr", v)
			}
		}
		if len(args) > 0 && args[0] == "dqnode" { // libraft writes its log through O_DSYNC files
			wa = append(wa, "-dsync")
		}
		if uid > 0 { // the wrapper runs as root and drops to uid for the node (see fsyncwrap.go)
			wa = append(wa, "-uid", fmt.Sprint(uid))
		}
		args = append(append(wa, "--", name), args...)
		p.start(i, 0, uid > 0, logf, self(), args...)
		return
	}
	p.spawnBare(i, uid, logf, name, args...)
}

// spawnBare starts a process without the simulated disk: for processes whose files are on
// another node process's filesystem (the application on a LiteFS FUSE mount).
func (p *procs) spawnBare(i int, uid int, logf string, name string, args ...string) {
	p.start(i, uid, uid > 0, logf, name, args...)
}

func (p *procs) start(i int, uid int, nodeEnv bool, logf string, name string, args ...string) {
	f, _ := os.OpenFile(logf, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	cmd := exec.Command(name, args...)
	cmd.Stdout, cmd.Stderr = f, f
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if uid > 0 {
		cmd.SysProcAttr.Credential = &syscall.Credential{Uid: uint32(uid), Gid: uint32(uid)}
	}
	if nodeEnv {
		cmd.Env = append(os.Environ(), "HOME=/tmp")
	}
	if err := cmd.Start(); err != nil {
		log.Fatalf("spawn %s: %v", name, err)
	}
	go cmd.Wait()
	p.mu.Lock()
	if p.m == nil {
		p.m = map[int]*exec.Cmd{}
	}
	p.m[i] = cmd
	p.mu.Unlock()
}

func (p *procs) kill(i int) {
	p.mu.Lock()
	cmd := p.m[i]
	delete(p.m, i)
	p.mu.Unlock()
	if cmd != nil && cmd.Process != nil {
		syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		for t0 := time.Now(); time.Since(t0) < 5*time.Second; time.Sleep(10 * time.Millisecond) {
			if syscall.Kill(-cmd.Process.Pid, 0) != nil {
				break
			}
		}
	}
}

func (p *procs) killAll() {
	p.mu.Lock()
	var ids []int
	for i := range p.m {
		ids = append(ids, i)
	}
	p.mu.Unlock()
	for _, i := range ids {
		p.kill(i)
	}
}

// runAs runs a command to completion as a node user.
func runAs(uid int, name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Credential: &syscall.Credential{Uid: uint32(uid), Gid: uint32(uid)}}
	cmd.Env = append(os.Environ(), "HOME=/tmp")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s %v: %v: %s", name, args, err, out)
	}
	return nil
}

// nodeStorage: every node's data goes under dataRoot, which is a tmpfs, so no node's fsync
// can stall another node's. On one host the nodes would otherwise share one disk and its
// flushes, which a cluster with a disk per node doesn't. Set DQBENCH_SHARED_DISK=1 to keep
// the shared disk.
var nodeStorage sync.Once

func ensureNodeStorage() {
	nodeStorage.Do(func() {
		if os.Getenv("DQBENCH_SHARED_DISK") != "" {
			return
		}
		mounts, _ := os.ReadFile("/proc/mounts")
		for _, l := range strings.Split(string(mounts), "\n") {
			if f := strings.Fields(l); len(f) > 2 && f[1] == strings.TrimSuffix(dataRoot, "/") && f[2] == "tmpfs" {
				return
			}
		}
		os.MkdirAll(dataRoot, 0o1777)
		if out, err := exec.Command("mount", "-t", "tmpfs", "-o", "size=5g,mode=1777", "tmpfs", dataRoot).CombinedOutput(); err != nil {
			log.Fatalf("mount tmpfs on %s: %v %s (run privileged, or set DQBENCH_SHARED_DISK=1)", dataRoot, err, out)
		}
		log.Printf("node data on tmpfs %s", dataRoot)
	})
}

func freshDir(name string) string {
	ensureNodeStorage()
	dir := filepath.Join(dataRoot, name)
	if !strings.HasPrefix(dir, dataRoot) {
		log.Fatalf("refusing data dir %s", dir)
	}
	// Only one cluster runs at a time: drop every other cluster's data so the tmpfs
	// doesn't fill up over a full matrix (4 systems x 4 sizes).
	top := strings.SplitN(strings.TrimPrefix(dir, dataRoot), "/", 2)[0]
	if ents, err := os.ReadDir(dataRoot); err == nil {
		for _, e := range ents {
			if e.Name() != top {
				os.RemoveAll(filepath.Join(dataRoot, e.Name()))
			}
		}
	}
	os.RemoveAll(dir)
	os.MkdirAll(dir, 0o755)
	return dir
}

func nodeDir(root string, i int, uid int) string {
	d := filepath.Join(root, fmt.Sprintf("n%d", i))
	os.MkdirAll(d, 0o700)
	os.Chown(d, uid, uid)
	return d
}

func waitFor(timeout time.Duration, f func() bool) bool {
	for t0 := time.Now(); time.Since(t0) < timeout; time.Sleep(20 * time.Millisecond) {
		if f() {
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------- prototype

type protoSys struct {
	name, mode string
	n          int
	flags      []string
	dir        string
	p          procs
}

func newProto(name string, n int) System {
	flags := map[string][]string{
		"proto-raft": nil, "proto-bcast": {"-bcast"},
		"proto-raft-lease": {"-lease-reads"}, "proto-bcast-lease": {"-bcast", "-lease-reads"},
		"proto-bcastpay-lease": {"-bcast-payload", "-lease-reads"}, // the original payload-broadcast variant
	}[name]
	mode := "read barrier via leader commit index (linearizable)"
	if strings.HasSuffix(name, "-lease") {
		mode = "local read under leader lease (bounded staleness ≤ 2 heartbeats)"
	}
	return &protoSys{name: name, mode: mode, n: n, flags: flags}
}

func (s *protoSys) Name() string     { return s.name }
func (s *protoSys) N() int           { return s.n }
func (s *protoSys) ReadMode() string { return s.mode }
func (s *protoSys) Dialect() Dialect { return sqliteDialect }
func (s *protoSys) Stop()            { s.p.killAll() }
func (s *protoSys) Kill(i int)       { s.p.kill(i) }
func (s *protoSys) Start() {
	s.dir = freshDir(fmt.Sprintf("%s-%d", s.name, s.n))
	for i := 0; i < s.n; i++ {
		s.Restart(i)
	}
	waitFor(20*time.Second, func() bool { return s.Leader() >= 0 })
}
func (s *protoSys) Restart(i int) {
	d := nodeDir(s.dir, i, nodeUID(i))
	args := append([]string{"proto", "-i", fmt.Sprint(i), "-n", fmt.Sprint(s.n), "-dir", d}, s.flags...)
	s.p.spawn(i, nodeUID(i), filepath.Join(s.dir, fmt.Sprintf("n%d.log", i)), self(), args...)
	waitFor(5*time.Second, func() bool { return s.status(i) != nil })
}

func (s *protoSys) status(i int) *Status {
	c, err := s.dial(host(i), i)
	if err != nil {
		return nil
	}
	defer c.Close()
	var st Status
	if c.do(proto.ClientReq{Op: "status"}, &st) != nil {
		return nil
	}
	return &st
}

func (s *protoSys) diagReset() {
	for i := 0; i < s.n; i++ {
		if c, err := s.dial(host(i), i); err == nil {
			var r map[string]any
			c.do(proto.ClientReq{Op: "diagreset"}, &r)
			c.Close()
		}
	}
}

// diagPrint: one line per node with the lease diagnostics gathered since diagReset.
func (s *protoSys) diagPrint() {
	for i := 0; i < s.n; i++ {
		st := s.status(i)
		if st == nil {
			fmt.Printf("    n%-2d (no status)\n", i)
			continue
		}
		d := st.Stats.Diag
		fmt.Printf("    n%-2d %-8s refused=%-4d step max %.0f/>50:%d  muwait max %.0f/>50:%d  fsync max %.0f/>50:%d  apply max %.0f  ackrtt max %.0f/>100:%d  nolease %d/%d  appgap max %.0f  leasegap max %.0f/>100:%d  drops %d\n",
			i, st.Role, st.Stats.ReadRefused, d.StepMaxMs, d.StepOver50, d.MuWaitMaxMs, d.MuWaitOver50, d.FsyncMaxMs, d.FsyncOver50,
			d.ApplyMaxMs, d.AckRTTMaxMs, d.AckRTTOver100, d.NoLeaseSends, d.NoLeaseSends+d.LeaseSends, d.AppGapMaxMs, d.LeaseGapMaxMs, d.LeaseGapOver100, d.SendDrops)
	}
}

func (s *protoSys) Leader() int {
	var leaders []int
	for i := 0; i < s.n; i++ {
		if st := s.status(i); st != nil && st.Role == "leader" {
			leaders = append(leaders, i)
		}
	}
	if len(leaders) != 1 {
		return -1
	}
	return leaders[0]
}

func (s *protoSys) dial(from host, i int) (*PClient, error) {
	c, err := dialFrom(from, hostport(i, protoClientPort))
	if err != nil {
		return nil, err
	}
	return newPClient(c), nil
}

func (s *protoSys) Dial(from host, i int) (Conn, error) {
	c, err := s.dial(from, i)
	if err != nil {
		return nil, err
	}
	return protoConn{c}, nil
}

func (s *protoSys) ReplicaDigest(i int) (string, error) {
	c, err := s.Dial(host(i), i)
	if err != nil {
		return "", err
	}
	defer c.Close()
	return sqlDigest(c)
}

type protoConn struct{ p *PClient }

func (c protoConn) q(sqlText string) (proto.Result, error) {
	r := c.p.Q(sqlText)
	if !r.OK {
		return r, errors.New(r.Err)
	}
	return r, nil
}
func (c protoConn) Exec(q string) error { _, err := c.q(q); return err }
func (c protoConn) QueryInt(q string) (int64, error) {
	r, err := c.q(q)
	if err != nil {
		return 0, err
	}
	if len(r.Rows) == 0 || len(r.Rows[0]) == 0 {
		return 0, errors.New("no rows")
	}
	switch v := r.Rows[0][0].(type) {
	case float64:
		return int64(v), nil
	case int64:
		return v, nil
	}
	return 0, fmt.Errorf("bad value %v", r.Rows[0][0])
}
func (c protoConn) QueryStrings(q string) ([]string, error) {
	r, err := c.q(q)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, row := range r.Rows {
		out = append(out, fmt.Sprint(row[0]))
	}
	return out, nil
}
func (c protoConn) Close() { c.p.Close() }

// ---------------------------------------------------------------- dqlite

type dqliteSys struct {
	n   int
	dir string
	p   procs
	mu  sync.Mutex
	dbs map[host]*sql.DB
}

func newDqlite(_ string, n int) System { return &dqliteSys{n: n, dbs: map[host]*sql.DB{}} }

func (s *dqliteSys) Name() string     { return "dqlite" }
func (s *dqliteSys) N() int           { return s.n }
func (s *dqliteSys) ReadMode() string { return "all queries on the leader" }
func (s *dqliteSys) Dialect() Dialect { return sqliteDialect }
func (s *dqliteSys) Kill(i int)       { s.p.kill(i) }
func (s *dqliteSys) Stop() {
	s.mu.Lock()
	for _, db := range s.dbs {
		db.Close()
	}
	s.dbs = map[host]*sql.DB{}
	s.mu.Unlock()
	s.p.killAll()
}

func (s *dqliteSys) Restart(i int) {
	d := nodeDir(s.dir, i, nodeUID(i))
	s.p.spawn(i, nodeUID(i), filepath.Join(s.dir, fmt.Sprintf("n%d.log", i)), self(),
		"dqnode", "-i", fmt.Sprint(i), "-n", fmt.Sprint(s.n), "-dir", d)
}

func (s *dqliteSys) store() client.NodeStore {
	st := client.NewInmemNodeStore()
	var infos []client.NodeInfo
	for i := 0; i < s.n; i++ {
		infos = append(infos, client.NodeInfo{ID: dqID(i), Address: hostport(i, dqPort), Role: client.Voter})
	}
	st.Set(context.Background(), infos)
	return st
}

func dqDialFrom(from host) client.DialFunc {
	d := Dialer(from)
	return func(ctx context.Context, a string) (net.Conn, error) { return d(ctx, "tcp", a) }
}

func (s *dqliteSys) Start() {
	s.dir = freshDir(fmt.Sprintf("dqlite-%d", s.n))
	for i := 0; i < s.n; i++ {
		s.Restart(i)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	opt := client.WithDialFunc(dqDialFrom(clientHost(3)))
	for {
		if c, err := client.New(ctx, hostport(0, dqPort), opt); err == nil {
			_, err = c.Leader(ctx)
			c.Close()
			if err == nil {
				break
			}
		}
		if ctx.Err() != nil {
			log.Fatal("dqlite bootstrap timed out")
		}
		time.Sleep(100 * time.Millisecond)
	}
	for i := 1; i < s.n; i++ {
		for {
			lc, err := client.FindLeader(ctx, s.store(), opt)
			if err == nil {
				err = lc.Add(ctx, client.NodeInfo{ID: dqID(i), Address: hostport(i, dqPort), Role: client.Voter})
				lc.Close()
			}
			if err == nil {
				break
			}
			if ctx.Err() != nil {
				log.Fatalf("dqlite add node %d: %v", i, err)
			}
			time.Sleep(200 * time.Millisecond)
		}
	}
}

func (s *dqliteSys) Leader() int {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	lc, err := client.FindLeader(ctx, s.store(), client.WithDialFunc(dqDialFrom(clientHost(3))))
	if err != nil {
		return -1
	}
	defer lc.Close()
	li, err := lc.Leader(ctx)
	if err != nil || li == nil {
		return -1
	}
	for i := 0; i < s.n; i++ {
		if li.Address == hostport(i, dqPort) {
			return i
		}
	}
	return -1
}

var dqDriverSeq int

func (s *dqliteSys) Dial(from host, _ int) (Conn, error) {
	s.mu.Lock()
	db := s.dbs[from]
	if db == nil {
		dqDriverSeq++
		name := fmt.Sprintf("dqlite-%d", dqDriverSeq)
		drv, err := driver.New(s.store(), driver.WithDialFunc(dqDialFrom(from)),
			driver.WithConnectionTimeout(5*time.Second), driver.WithContextTimeout(10*time.Second))
		if err != nil {
			s.mu.Unlock()
			return nil, err
		}
		sql.Register(name, drv)
		db, _ = sql.Open(name, "bench.db")
		db.SetMaxOpenConns(256)
		db.SetMaxIdleConns(256)
		s.dbs[from] = db
	}
	s.mu.Unlock()
	return &sqlConn{db: db, lockedRetry: true}, nil
}

func (s *dqliteSys) ReplicaDigest(int) (string, error) { return "", errUnsupported }

// sqlConn adapts database/sql. dqlite runs one write transaction at a time and fails others
// with "database is locked" immediately; applications retry, and so do we (retries count in
// the measured latency).
type sqlConn struct {
	db          *sql.DB
	lockedRetry bool
}

func (c *sqlConn) Exec(q string) error {
	deadline := time.Now().Add(10 * time.Second)
	for {
		_, err := c.db.Exec(q)
		if err == nil || !c.lockedRetry || !strings.Contains(err.Error(), "locked") || time.Now().After(deadline) {
			return err
		}
		time.Sleep(time.Duration(200+rand.Intn(800)) * time.Microsecond)
	}
}
func (c *sqlConn) QueryInt(q string) (int64, error) {
	var v int64
	err := c.db.QueryRow(q).Scan(&v)
	return v, err
}
func (c *sqlConn) QueryStrings(q string) ([]string, error) {
	rows, err := c.db.Query(q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}
func (c *sqlConn) Close() {}

// ---------------------------------------------------------------- rqlite

type rqliteSys struct {
	n     int
	level string // read consistency: none | weak | linearizable | strong
	dir   string
	p     procs
}

func newRqlite(name string, n int) System {
	level := "weak"
	if i := strings.Index(name, "-"); i > 0 {
		level = name[i+1:]
	}
	return &rqliteSys{n: n, level: level}
}

func (s *rqliteSys) Name() string     { return "rqlite-" + s.level }
func (s *rqliteSys) N() int           { return s.n }
func (s *rqliteSys) Dialect() Dialect { return sqliteDialect }
func (s *rqliteSys) Kill(i int)       { s.p.kill(i) }
func (s *rqliteSys) Stop()            { s.p.killAll() }
func (s *rqliteSys) ReadMode() string {
	return map[string]string{
		"none":         "local read on any node, no leader check (may be stale)",
		"weak":         "read on the leader after a local leadership check (default)",
		"linearizable": "read on the leader after a heartbeat round confirms leadership",
		"strong":       "read sent through the Raft log",
	}[s.level]
}

func (s *rqliteSys) Start() {
	s.dir = freshDir(fmt.Sprintf("rqlite-%s-%d", s.level, s.n))
	for i := 0; i < s.n; i++ {
		s.Restart(i)
	}
	if !waitFor(120*time.Second, func() bool { return s.Leader() >= 0 && s.voters() == s.n }) {
		log.Fatalf("rqlite: cluster did not form (leader=%d voters=%d)", s.Leader(), s.voters())
	}
}

func (s *rqliteSys) Restart(i int) {
	d := nodeDir(s.dir, i, nodeUID(i))
	args := []string{"-node-id", fmt.Sprintf("n%d", i),
		"-http-addr", hostport(i, rqHTTPPort), "-raft-addr", hostport(i, rqRaftPort)}
	if i > 0 {
		args = append(args, "-join", hostport(0, rqRaftPort))
	}
	args = append(args, d)
	s.p.spawn(i, nodeUID(i), filepath.Join(s.dir, fmt.Sprintf("n%d.log", i)), "rqlited", args...)
}

func (s *rqliteSys) get(from host, i int, path string) (map[string]any, error) {
	hc := rqHTTP(from)
	resp, err := hc.Get("http://" + hostport(i, rqHTTPPort) + path)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var m map[string]any
	return m, json.NewDecoder(resp.Body).Decode(&m)
}

func (s *rqliteSys) Leader() int {
	for i := 0; i < s.n; i++ {
		m, err := s.get(host(i), i, "/status")
		if err != nil {
			continue
		}
		st, _ := m["store"].(map[string]any)
		ld, _ := st["leader"].(map[string]any)
		id, _ := ld["node_id"].(string)
		var li int
		if _, err := fmt.Sscanf(id, "n%d", &li); err == nil {
			return li
		}
	}
	return -1
}

func (s *rqliteSys) voters() int {
	l := s.Leader()
	if l < 0 {
		return 0
	}
	m, err := s.get(host(l), l, "/nodes?nonvoters=false")
	if err != nil {
		return 0
	}
	if nodes, ok := m["nodes"].([]any); ok { // v8.x array form
		return len(nodes)
	}
	return len(m)
}

var rqClients sync.Map

func rqHTTP(from host) *http.Client {
	if c, ok := rqClients.Load(from); ok {
		return c.(*http.Client)
	}
	c := &http.Client{Timeout: 10 * time.Second, Transport: &http.Transport{
		DialContext: Dialer(from), MaxIdleConnsPerHost: 512, MaxIdleConns: 4096}}
	rqClients.Store(from, c)
	return c
}

func (s *rqliteSys) Dial(from host, i int) (Conn, error) {
	return &rqConn{hc: rqHTTP(from), base: "http://" + hostport(i, rqHTTPPort), level: s.level}, nil
}

func (s *rqliteSys) ReplicaDigest(i int) (string, error) {
	c := &rqConn{hc: rqHTTP(host(i)), base: "http://" + hostport(i, rqHTTPPort), level: "none"}
	return sqlDigest(c)
}

type rqConn struct {
	hc          *http.Client
	base, level string
}

type rqResp struct {
	Results []struct {
		Values [][]any `json:"values"`
		Error  string  `json:"error"`
	} `json:"results"`
	Error string `json:"error"`
}

func (c *rqConn) do(req *http.Request) (*rqResp, error) {
	resp, err := c.hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("http %d: %s", resp.StatusCode, strings.TrimSpace(string(b)))
	}
	var r rqResp
	if err := json.Unmarshal(b, &r); err != nil {
		return nil, err
	}
	if r.Error != "" {
		return nil, errors.New(r.Error)
	}
	if len(r.Results) == 0 {
		return nil, errors.New("no results")
	}
	if r.Results[0].Error != "" {
		return nil, errors.New(r.Results[0].Error)
	}
	return &r, nil
}

func (c *rqConn) Exec(q string) error {
	b, _ := json.Marshal([]string{q})
	req, _ := http.NewRequest("POST", c.base+"/db/execute", strings.NewReader(string(b)))
	req.Header.Set("Content-Type", "application/json")
	_, err := c.do(req)
	return err
}

func (c *rqConn) query(q string) ([][]any, error) {
	req, _ := http.NewRequest("GET", c.base+"/db/query?level="+c.level+"&q="+url.QueryEscape(q), nil)
	r, err := c.do(req)
	if err != nil {
		return nil, err
	}
	return r.Results[0].Values, nil
}

func (c *rqConn) QueryInt(q string) (int64, error) {
	v, err := c.query(q)
	if err != nil {
		return 0, err
	}
	if len(v) == 0 || len(v[0]) == 0 {
		return 0, errors.New("no rows")
	}
	f, ok := v[0][0].(float64)
	if !ok {
		return 0, fmt.Errorf("bad value %v", v[0][0])
	}
	return int64(f), nil
}

func (c *rqConn) QueryStrings(q string) ([]string, error) {
	v, err := c.query(q)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, row := range v {
		out = append(out, fmt.Sprint(row[0]))
	}
	return out, nil
}
func (c *rqConn) Close() {}

// ---------------------------------------------------------------- PostgreSQL + Patroni

// pgSys: PostgreSQL 16 managed by Patroni, with a 3-member etcd cluster on the same nodes as
// the distributed configuration store. Patroni runs synchronous_mode with one synchronous
// standby, so a commit is acknowledged only after a standby has flushed it, and only that
// synchronous standby may be promoted. A primary that cannot renew its leader key in etcd
// within the TTL demotes itself; a failed primary rejoins with pg_rewind.
//
// Reads go to the client's local node (a hot standby, applying WAL asynchronously); writes go
// to the current primary.
//
// Only the first pgPatroni nodes run Patroni and etcd (primary + 2 failover candidates, one of
// them synchronous). Nodes beyond that are plain PostgreSQL hot standbys, cloned with
// pg_basebackup, that stream asynchronously from whichever Patroni node is read-write
// (multi-host primary_conninfo with target_session_attrs=read-write), so they follow a failover
// without being managed by Patroni or counted for quorum.
type pgSys struct {
	n       int
	dir     string
	p       procs
	mu      sync.Mutex
	primary int
	stop    chan struct{}
}

const (
	pgBin          = "/usr/lib/postgresql/16/bin/"
	etcdClientPort = 2379
	etcdPeerPort   = 2380
	patroniPort    = 8008
	etcdProc       = 1000 // procs key offset for a node's etcd member
	pgPatroni      = 3    // Patroni/etcd members; the rest are plain read replicas
)

// pm: number of Patroni-managed nodes.
func (s *pgSys) pm() int { return min(s.n, pgPatroni) }

func newPG(_ string, n int) System { return &pgSys{n: n, primary: -1} }

func (s *pgSys) Name() string     { return "postgres" }
func (s *pgSys) N() int           { return s.n }
func (s *pgSys) Dialect() Dialect { return pgDialect }
func (s *pgSys) ReadMode() string {
	if s.n > pgPatroni {
		return fmt.Sprintf("local hot standby (async apply; may be stale); writes on the Patroni primary; %d Patroni nodes + %d plain async read replicas", pgPatroni, s.n-pgPatroni)
	}
	return "local hot standby (async apply; may be stale); writes on the Patroni primary"
}
func (s *pgSys) Leader() int { s.mu.Lock(); defer s.mu.Unlock(); return s.primary }

// Kill crashes node i: Patroni, etcd and PostgreSQL. Patroni starts the postmaster in its own
// session, so killing Patroni's process group is not enough; kill everything the node's user
// owns.
func (s *pgSys) Kill(i int) {
	s.p.kill(i)
	s.p.kill(etcdProc + i)
	killUser(nodeUID(i))
}

func killUser(uid int) {
	u := fmt.Sprint(uid)
	for t0 := time.Now(); time.Since(t0) < 10*time.Second; time.Sleep(20 * time.Millisecond) {
		sh("pkill", "-KILL", "-U", u)
		if exec.Command("pgrep", "-U", u).Run() != nil { // exit 1: none left
			return
		}
	}
	log.Printf("processes of uid %s still alive after 10 s", u)
}

func (s *pgSys) Stop() {
	if s.stop != nil {
		close(s.stop)
		s.stop = nil
	}
	s.p.killAll()
	for i := 0; i < s.n; i++ {
		killUser(nodeUID(i))
	}
	// A SIGKILLed postmaster leaves its dynamic shared memory segments in /dev/shm (64 MB by
	// default in Docker); after a few 10-20 node clusters new instances crash for lack of it.
	shm, _ := filepath.Glob("/dev/shm/PostgreSQL.*")
	for _, f := range shm {
		os.Remove(f)
	}
}

func (s *pgSys) Start() {
	s.dir = freshDir(fmt.Sprintf("postgres-%d", s.n))
	for i := 0; i < s.pm(); i++ {
		s.writeConfig(i)
	}
	for i := 0; i < s.pm(); i++ {
		s.startEtcd(i)
	}
	for i := 0; i < s.pm(); i++ {
		s.startPatroni(i)
	}
	s.stop = make(chan struct{})
	go s.watchPrimary(s.stop)
	ok := waitFor(120*time.Second, func() bool {
		l := s.Leader()
		if l < 0 {
			return false
		}
		c, err := s.dialNode(clientHost(3), l)
		if err != nil {
			return false
		}
		defer c.Close()
		n, err := c.QueryInt("SELECT count(*) FROM pg_stat_replication WHERE state = 'streaming'")
		sy, err2 := c.QueryInt("SELECT count(*) FROM pg_stat_replication WHERE sync_state = 'sync'")
		return err == nil && err2 == nil && n == int64(s.pm()-1) && (sy == 1 || s.pm() == 1) // a single node has no standby
	})
	if !ok {
		log.Fatalf("postgres/patroni cluster did not come up (primary=%d)", s.Leader())
	}
	if s.n > s.pm() {
		// One at a time: concurrent pg_basebackups each force a checkpoint and WAL switch,
		// and every clone then carries all the WAL written during the others (~200 MB each).
		// Start each right after its clone, and wait for it to stream before the next clone's
		// WAL switch: with a slow simulated disk a replica takes about a second to start, and
		// meanwhile the next clones would make the primary recycle the WAL it needs.
		for i := s.pm(); i < s.n; i++ {
			s.cloneReplica(i)
			s.startReplica(i)
			if !waitFor(60*time.Second, func() bool { return s.streaming() >= i }) {
				log.Fatalf("postgres: replica n%d did not start streaming from the primary", i)
			}
		}
		if !waitFor(120*time.Second, func() bool { return s.streaming() == s.n-1 }) {
			log.Fatalf("postgres: read replicas did not start streaming from the primary")
		}
	}
	if !s.Settle(120 * time.Second) {
		log.Fatalf("postgres/patroni: no synchronous standby recorded in etcd")
	}
}

// Settle waits until Patroni has recorded a synchronous standby in etcd (its /sync key, shown
// as role "sync_standby" by the /cluster endpoint). PostgreSQL reports a synchronous standby
// earlier (synchronous_standby_names = '*'), but until the key names one, Patroni will not
// promote anybody if the primary fails.
func (s *pgSys) Settle(timeout time.Duration) bool {
	return waitFor(timeout, func() bool {
		l := s.Leader()
		if l < 0 {
			return false
		}
		resp, err := rqHTTP(clientHost(3)).Get("http://" + hostport(l, patroniPort) + "/cluster")
		if err != nil {
			return false
		}
		defer resp.Body.Close()
		var c struct {
			Members []struct {
				Role  string `json:"role"`
				State string `json:"state"`
			} `json:"members"`
		}
		if json.NewDecoder(resp.Body).Decode(&c) != nil {
			return false
		}
		streaming := 0
		sync := false
		for _, m := range c.Members {
			if m.Role == "sync_standby" && (m.State == "streaming" || m.State == "running") {
				sync = true
			}
			if m.State == "streaming" || m.State == "running" {
				streaming++
			}
		}
		return (sync || s.pm() == 1) && streaming == s.pm()
	})
}

// cloneReplica creates plain read replica i (i >= pm) from the current primary.
func (s *pgSys) cloneReplica(i int) {
	d := nodeDir(s.dir, i, nodeUID(i))
	data := filepath.Join(d, "pgdata")
	prim := s.Leader()
	if err := runAs(nodeUID(i), pgBin+"pg_basebackup", "-h", nodeIP(prim), "-p", fmt.Sprint(pgPort),
		"-U", "postgres", "-D", data, "-X", "stream", "-c", "fast"); err != nil {
		log.Fatalf("postgres replica n%d: %v", i, err)
	}
	var hosts, ports []string
	for j := 0; j < s.pm(); j++ {
		hosts = append(hosts, nodeIP(j))
		ports = append(ports, fmt.Sprint(pgPort))
	}
	// Replace the configuration Patroni wrote on the primary (copied by pg_basebackup).
	conf := fmt.Sprintf(`listen_addresses = '%s'
port = %d
unix_socket_directories = '%s'
hba_file = '%s'
ident_file = '%s'
wal_level = replica
hot_standby = on
hot_standby_feedback = on
# must be >= the primary's settings (see bootstrap.dcs above)
max_wal_senders = 120
max_replication_slots = 20
max_connections = 300
shared_buffers = 128MB
min_wal_size = 32MB
max_wal_size = 64MB
checkpoint_timeout = 60s
primary_conninfo = 'host=%s port=%s user=postgres application_name=n%d target_session_attrs=read-write connect_timeout=2'
recovery_target_timeline = 'latest'
`, nodeIP(i), pgPort, d, filepath.Join(data, "pg_hba.conf"), filepath.Join(data, "pg_ident.conf"),
		strings.Join(hosts, ","), strings.Join(ports, ","), i)
	hba := "local all all trust\nhost all all 127.0.0.0/8 trust\nhost replication all 127.0.0.0/8 trust\n"
	for _, f := range []string{"postgresql.base.conf", "postgresql.auto.conf", "patroni.dynamic.json"} {
		os.Remove(filepath.Join(data, f))
	}
	for f, c := range map[string]string{"postgresql.conf": conf, "pg_hba.conf": hba, "pg_ident.conf": "", "standby.signal": ""} {
		p := filepath.Join(data, f)
		os.WriteFile(p, []byte(c), 0o600)
		os.Chown(p, nodeUID(i), nodeUID(i))
	}
}

// streaming is how many standbys are streaming from the primary (-1 if it can't tell).
func (s *pgSys) streaming() int {
	c, err := s.dialNode(clientHost(3), s.Leader())
	if err != nil {
		return -1
	}
	defer c.Close()
	n, err := c.QueryInt("SELECT count(*) FROM pg_stat_replication WHERE state = 'streaming'")
	if err != nil {
		return -1
	}
	return int(n)
}

func (s *pgSys) startReplica(i int) {
	s.p.spawn(i, nodeUID(i), filepath.Join(s.dir, fmt.Sprintf("n%d.log", i)),
		pgBin+"postgres", "-D", s.nodePath(i, "pgdata"))
}

func (s *pgSys) nodePath(i int, f string) string {
	return filepath.Join(s.dir, fmt.Sprintf("n%d", i), f)
}

func (s *pgSys) writeConfig(i int) {
	nodeDir(s.dir, i, nodeUID(i))
	var etcdHosts, cluster []string
	for j := 0; j < s.pm(); j++ {
		etcdHosts = append(etcdHosts, hostport(j, etcdClientPort))
		cluster = append(cluster, fmt.Sprintf("e%d=http://%s", j, hostport(j, etcdPeerPort)))
	}
	cfg := fmt.Sprintf(`scope: dqbench
name: n%[1]d
log:
  level: %[9]s
restapi:
  listen: %[2]s
  connect_address: %[2]s
etcd3:
  hosts: [%[3]s]
bootstrap:
  dcs:
    ttl: 20
    loop_wait: 2
    retry_timeout: 5
    maximum_lag_on_failover: 1048576
    synchronous_mode: true
    synchronous_node_count: 1
    postgresql:
      use_pg_rewind: true
      use_slots: true
      parameters:
        wal_level: replica
        hot_standby: "on"
        hot_standby_feedback: "on"
        wal_log_hints: "on"
        max_wal_senders: 120
        max_replication_slots: 20
        wal_keep_size: 128MB   # node data is on a RAM tmpfs shared by all nodes; slots cover failover
        min_wal_size: 32MB
        max_wal_size: 128MB
        checkpoint_timeout: 60s
        max_connections: 300
        shared_buffers: 128MB
        synchronous_commit: "on"
  initdb:
    - encoding: UTF8
    - auth: trust
postgresql:
  listen: %[4]s
  connect_address: %[4]s
  data_dir: %[5]s
  bin_dir: %[6]s
  pgpass: %[7]s
  authentication:
    superuser:
      username: postgres
    replication:
      username: postgres
    rewind:
      username: postgres
  parameters:
    unix_socket_directories: '%[8]s'
  pg_hba:
    - local all all trust
    - host all all 127.0.0.0/8 trust
    - host replication all 127.0.0.0/8 trust
`, i, hostport(i, patroniPort), strings.Join(etcdHosts, ", "), hostport(i, pgPort),
		s.nodePath(i, "pgdata"), strings.TrimSuffix(pgBin, "/"), s.nodePath(i, "pgpass"), s.nodePath(i, ""), patroniLogLevel())
	p := s.nodePath(i, "patroni.yml")
	os.WriteFile(p, []byte(cfg), 0o600)
	os.Chown(p, nodeUID(i), nodeUID(i))
	os.WriteFile(s.nodePath(i, "etcd-cluster"), []byte(strings.Join(cluster, ",")), 0o644)
}

func patroniLogLevel() string {
	if os.Getenv("DQ_DEBUG") != "" {
		return "DEBUG"
	}
	return "INFO"
}

func (s *pgSys) startEtcd(i int) {
	cluster, _ := os.ReadFile(s.nodePath(i, "etcd-cluster"))
	s.p.spawn(etcdProc+i, nodeUID(i), filepath.Join(s.dir, fmt.Sprintf("etcd%d.log", i)), "etcd",
		"--name", fmt.Sprintf("e%d", i), "--data-dir", s.nodePath(i, "etcd"),
		"--listen-peer-urls", "http://"+hostport(i, etcdPeerPort),
		"--initial-advertise-peer-urls", "http://"+hostport(i, etcdPeerPort),
		"--listen-client-urls", "http://"+hostport(i, etcdClientPort),
		"--advertise-client-urls", "http://"+hostport(i, etcdClientPort),
		"--initial-cluster", string(cluster), "--initial-cluster-state", "new",
		"--heartbeat-interval", "100", "--election-timeout", "1000")
}

func (s *pgSys) startPatroni(i int) {
	s.p.spawn(i, nodeUID(i), filepath.Join(s.dir, fmt.Sprintf("n%d.log", i)), "patroni", s.nodePath(i, "patroni.yml"))
}

func (s *pgSys) Restart(i int) {
	if i >= s.pm() {
		s.startReplica(i)
		return
	}
	s.startEtcd(i)
	s.startPatroni(i)
}

// patroniState asks node i's Patroni for its role and timeline.
func (s *pgSys) patroniState(i int) (role string, timeline int, ok bool) {
	resp, err := rqHTTP(clientHost(3)).Get("http://" + hostport(i, patroniPort) + "/patroni")
	if err != nil {
		return "", 0, false
	}
	defer resp.Body.Close()
	var st struct {
		State    string `json:"state"`
		Role     string `json:"role"`
		Timeline int    `json:"timeline"`
	}
	if json.NewDecoder(resp.Body).Decode(&st) != nil || st.State != "running" {
		return "", 0, false
	}
	return st.Role, st.Timeline, true
}

func (s *pgSys) debugStates() string {
	var parts []string
	for i := 0; i < s.pm(); i++ {
		role, tl, ok := s.patroniState(i)
		parts = append(parts, fmt.Sprintf("n%d=%s/tl%d/%v", i, role, tl, ok))
	}
	return strings.Join(parts, " ") + fmt.Sprintf(" primary=%d", s.Leader())
}

// watchPrimary tracks which node is primary, like a client-side Patroni-aware router
// (HAProxy on /primary, or libpq target_session_attrs=read-write). If an isolated old primary
// has not yet demoted itself, the one on the newest timeline wins.
func (s *pgSys) watchPrimary(stop chan struct{}) {
	for {
		best, bestTL := -1, -1
		for i := 0; i < s.pm(); i++ {
			role, tl, ok := s.patroniState(i)
			if ok && (role == "primary" || role == "master") && tl > bestTL {
				best, bestTL = i, tl
			}
		}
		s.mu.Lock()
		s.primary = best
		s.mu.Unlock()
		select {
		case <-stop:
			return
		case <-time.After(200 * time.Millisecond):
		}
	}
}

func (s *pgSys) dialNode(from host, i int) (*pgConn, error) {
	c, err := dialFrom(from, hostport(i, pgPort))
	if err != nil {
		return nil, err
	}
	return pgConnect(c, fmt.Sprintf("bench-%d", i))
}

func (s *pgSys) Dial(from host, i int) (Conn, error) {
	return &pgSession{s: s, from: from, node: i}, nil
}

func (s *pgSys) ReplicaDigest(i int) (string, error) {
	c, err := s.dialNode(clientHost(3), i)
	if err != nil {
		return "", err
	}
	defer c.Close()
	return sqlDigest(c)
}

// pgSession: writes on the current primary, reads on the client's own node.
type pgSession struct {
	s    *pgSys
	from host
	node int
	w, r *pgConn
	wFor int
}

func (p *pgSession) Exec(q string) error {
	prim := p.s.Leader()
	if prim < 0 {
		return errors.New("no primary")
	}
	if p.w != nil && p.wFor != prim {
		p.w.Close()
		p.w = nil
	}
	if p.w == nil {
		c, err := p.s.dialNode(p.from, prim)
		if err != nil {
			return err
		}
		p.w, p.wFor = c, prim
	}
	err := p.w.Exec(q)
	if err != nil && p.w.broken {
		p.w.Close()
		p.w = nil
	}
	return err
}

func (p *pgSession) reader() (*pgConn, error) {
	if p.r == nil {
		c, err := p.s.dialNode(p.from, p.node)
		if err != nil {
			return nil, err
		}
		p.r = c
	}
	return p.r, nil
}

func (p *pgSession) QueryInt(q string) (int64, error) {
	c, err := p.reader()
	if err != nil {
		return 0, err
	}
	v, err := c.QueryInt(q)
	if err != nil && c.broken {
		c.Close()
		p.r = nil
	}
	return v, err
}

func (p *pgSession) QueryStrings(q string) ([]string, error) {
	c, err := p.reader()
	if err != nil {
		return nil, err
	}
	v, err := c.QueryStrings(q)
	if err != nil && c.broken {
		c.Close()
		p.r = nil
	}
	return v, err
}

func (p *pgSession) Close() {
	if p.w != nil {
		p.w.Close()
	}
	if p.r != nil {
		p.r.Close()
	}
}

// ---------------------------------------------------------------- registry

var systemFactories = map[string]func(name string, n int) System{
	"proto-raft": newProto, "proto-bcast": newProto, "proto-raft-lease": newProto, "proto-bcast-lease": newProto, "proto-bcastpay-lease": newProto,
	"dqlite": newDqlite, "rqlite-none": newRqlite, "rqlite-weak": newRqlite, "rqlite-linearizable": newRqlite,
	"postgres": newPG, "etcd": newEtcd, "sqld": newSqld, "litefs": newLitefs, "bedrock": newBedrock,
}

func newSystem(name string, n int) System {
	f := systemFactories[name]
	if f == nil {
		var names []string
		for k := range systemFactories {
			names = append(names, k)
		}
		sort.Strings(names)
		log.Fatalf("unknown system %q (have %s)", name, strings.Join(names, ", "))
	}
	return f(name, n)
}
