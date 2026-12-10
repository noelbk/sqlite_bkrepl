package main

// LiteFS (Fly.io): a FUSE filesystem that ships each SQLite transaction from the primary to the
// replicas. The application opens the database on the FUSE mount like any SQLite file; the node
// holding a Consul lease is the primary and the only one that accepts writes, and replicas apply
// the primary's transactions asynchronously. A write is acknowledged once it is committed on the
// primary.
//
// Every node runs a Consul agent (servers on the first 3 nodes, clients on the rest, Consul's
// usual layout), litefs, and `dqbench sqlserve`, a minimal HTTP front end standing in for the
// application process that would open the database on that node. Clients read through their own
// node and send writes to the primary, which a LiteFS application finds in the mount's .primary
// file (as with PostgreSQL, the client does the routing).

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"dqbench/sqlite"
)

const (
	litefsHTTPPort  = 20202
	litefsSQLPort   = 20203
	consulHTTPPort  = 8500
	consulServPort  = 8300
	consulSerfPort  = 8301
	consulServers   = 3
	litefsProcSQL   = 2000 // procs key offsets
	litefsProcAgent = 3000
)

type litefsSys struct {
	n       int
	dir     string
	p       procs
	mu      sync.Mutex
	primary int
	stop    chan struct{}
}

func newLitefs(_ string, n int) System { return &litefsSys{n: n, primary: -1} }

func (s *litefsSys) Name() string     { return "litefs" }
func (s *litefsSys) N() int           { return s.n }
func (s *litefsSys) Dialect() Dialect { return sqliteDialect }
func (s *litefsSys) ReadMode() string {
	return "local read on the client's replica (async replication; may be stale); writes on the lease-holding primary"
}
func (s *litefsSys) Leader() int { s.mu.Lock(); defer s.mu.Unlock(); return s.primary }

func (s *litefsSys) mnt(i int) string { return filepath.Join(s.dir, fmt.Sprintf("n%d", i), "mnt") }

func (s *litefsSys) Start() {
	s.dir = freshDir(fmt.Sprintf("litefs-%d", s.n))
	for i := 0; i < s.n; i++ {
		s.startAgent(i)
	}
	if !waitFor(120*time.Second, func() bool { return s.consulMembers() == s.n }) {
		log.Fatalf("litefs: consul cluster did not form (%d members)", s.consulMembers())
	}
	for i := 0; i < s.n; i++ {
		s.startNode(i)
	}
	s.stop = make(chan struct{})
	go s.watchPrimary(s.stop)
	if !waitFor(120*time.Second, func() bool {
		p := s.Leader()
		if p < 0 {
			return false
		}
		c := &sqlHTTPConn{hc: rqHTTP(clientHost(3)), base: "http://" + hostport(p, litefsSQLPort)}
		return c.Exec("CREATE TABLE IF NOT EXISTS ready(x)") == nil
	}) {
		log.Fatalf("litefs: no writable primary")
	}
}

func (s *litefsSys) consulMembers() int {
	resp, err := rqHTTP(clientHost(3)).Get("http://" + hostport(0, consulHTTPPort) + "/v1/agent/members")
	if err != nil {
		return 0
	}
	defer resp.Body.Close()
	var m []struct{ Status int }
	json.NewDecoder(resp.Body).Decode(&m)
	alive := 0
	for _, x := range m {
		if x.Status == 1 {
			alive++
		}
	}
	return alive
}

func (s *litefsSys) startAgent(i int) {
	d := nodeDir(s.dir, i, nodeUID(i))
	args := []string{"agent", "-node", fmt.Sprintf("n%d", i), "-data-dir", filepath.Join(d, "consul"),
		"-bind", nodeIP(i), "-client", nodeIP(i), "-advertise", nodeIP(i),
		"-http-port", fmt.Sprint(consulHTTPPort), "-server-port", fmt.Sprint(consulServPort),
		"-serf-lan-port", fmt.Sprint(consulSerfPort), "-serf-wan-port", "-1", "-dns-port", "-1", "-grpc-port", "-1",
		"-log-level", "warn"}
	ns := min(s.n, consulServers)
	if i < ns {
		args = append(args, "-server", "-bootstrap-expect", fmt.Sprint(ns))
	}
	for j := 0; j < ns; j++ {
		if j != i {
			args = append(args, "-retry-join", fmt.Sprintf("%s:%d", nodeIP(j), consulSerfPort))
		}
	}
	s.p.spawn(litefsProcAgent+i, nodeUID(i), filepath.Join(s.dir, fmt.Sprintf("consul%d.log", i)), "consul", args...)
}

func (s *litefsSys) startNode(i int) {
	d := filepath.Join(s.dir, fmt.Sprintf("n%d", i))
	mnt := s.mnt(i)
	os.MkdirAll(mnt, 0o755)
	os.Chown(mnt, nodeUID(i), nodeUID(i))
	// Lease TTL and lock delay are LiteFS's documented defaults.
	cfg := fmt.Sprintf(`fuse:
  dir: %q
  allow-other: true
data:
  dir: %q
http:
  addr: %q
exit-on-error: false
lease:
  type: consul
  hostname: n%d
  advertise-url: "http://%s"
  candidate: true
  promote: false # true makes every candidate take the lease over from the primary as soon as it connects
  consul:
    url: "http://%s"
    key: "litefs/primary"
    ttl: "10s"
    lock-delay: "1s"
`, mnt, filepath.Join(d, "data"), hostport(i, litefsHTTPPort), i, hostport(i, litefsHTTPPort), hostport(i, consulHTTPPort))
	p := filepath.Join(d, "litefs.yml")
	os.WriteFile(p, []byte(cfg), 0o644)
	s.p.spawn(i, nodeUID(i), filepath.Join(s.dir, fmt.Sprintf("n%d.log", i)), "litefs", "mount", "-config", p)
	if !waitFor(30*time.Second, func() bool { return isMounted(mnt) }) {
		log.Fatalf("litefs n%d: FUSE mount did not appear", i)
	}
	self, _ := os.Executable()
	// The application's syncs go through FUSE to litefs, whose own syncs pay the simulated disk.
	s.p.spawnBare(litefsProcSQL+i, nodeUID(i), filepath.Join(s.dir, fmt.Sprintf("sql%d.log", i)), self, "sqlserve",
		"-db", filepath.Join(mnt, "db"), "-addr", hostport(i, litefsSQLPort))
}

func isMounted(dir string) bool {
	b, _ := os.ReadFile("/proc/mounts")
	for _, l := range strings.Split(string(b), "\n") {
		if f := strings.Fields(l); len(f) > 1 && f[1] == dir {
			return true
		}
	}
	return false
}

// nodePrimary: true if node i's litefs is up and is the primary (no .primary file), and the
// primary's name as node i sees it otherwise.
func (s *litefsSys) nodePrimary(i int) (self bool, other int) {
	other = -1
	resp, err := rqHTTP(clientHost(3)).Get("http://" + hostport(i, litefsSQLPort) + "/primary")
	if err != nil {
		return false, -1
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	name := strings.TrimSpace(string(b))
	if resp.StatusCode != 200 {
		return false, -1
	}
	if name == "" {
		return true, -1
	}
	fmt.Sscanf(name, "n%d", &other)
	return false, other
}

// leaseHolder reads the Consul lock that LiteFS's lease is: the node named in the
// litefs/primary key while a session holds it. Asks the agents in turn (any one will do).
func (s *litefsSys) leaseHolder() int {
	for i := 0; i < s.n; i++ {
		resp, err := rqHTTP(clientHost(3)).Get("http://" + hostport(i, consulHTTPPort) + "/v1/kv/litefs/primary")
		if err != nil {
			continue
		}
		var kv []struct {
			Session string
			Value   string
		}
		err = json.NewDecoder(resp.Body).Decode(&kv)
		resp.Body.Close()
		if err != nil || resp.StatusCode == 500 {
			continue
		}
		if len(kv) == 0 || kv[0].Session == "" {
			return -1
		}
		var v struct {
			Hostname string `json:"hostname"`
		}
		json.Unmarshal([]byte(unb64(kv[0].Value)), &v)
		p := -1
		fmt.Sscanf(v.Hostname, "n%d", &p)
		return p
	}
	return -1
}

func (s *litefsSys) watchPrimary(stop chan struct{}) {
	for {
		best := s.leaseHolder()
		if best >= 0 { // the holder's litefs must also have taken the role
			if self, _ := s.nodePrimary(best); !self {
				best = -1
			}
		}
		s.mu.Lock()
		if os.Getenv("DQ_DEBUG") != "" && best != s.primary {
			var views []string
			for i := 0; i < s.n; i++ {
				self, other := s.nodePrimary(i)
				views = append(views, fmt.Sprintf("n%d:%v/%d", i, self, other))
			}
			log.Printf("litefs primary %d -> %d (lease holder %d) views %v", s.primary, best, s.leaseHolder(), views)
		}
		s.primary = best
		s.mu.Unlock()
		select {
		case <-stop:
			return
		case <-time.After(200 * time.Millisecond):
		}
	}
}

func (s *litefsSys) Kill(i int) {
	s.p.kill(litefsProcSQL + i)
	s.p.kill(i)
	s.p.kill(litefsProcAgent + i)
	killUser(nodeUID(i))
	exec.Command("fusermount3", "-u", "-z", s.mnt(i)).Run()
}

func (s *litefsSys) Restart(i int) {
	s.startAgent(i)
	s.startNode(i)
}

func (s *litefsSys) Stop() {
	if s.stop != nil {
		close(s.stop)
		s.stop = nil
	}
	for i := 0; i < s.n; i++ {
		s.Kill(i)
	}
}

func (s *litefsSys) Dial(from host, i int) (Conn, error) {
	return &litefsSession{s: s, r: &sqlHTTPConn{hc: rqHTTP(from), base: "http://" + hostport(i, litefsSQLPort)}, from: from}, nil
}

func (s *litefsSys) ReplicaDigest(i int) (string, error) {
	return sqlDigest(&sqlHTTPConn{hc: rqHTTP(host(i)), base: "http://" + hostport(i, litefsSQLPort)})
}

// litefsSession: reads on the client's node, writes on the current primary.
type litefsSession struct {
	s    *litefsSys
	r    *sqlHTTPConn
	from host
}

func (c *litefsSession) Exec(q string) error {
	p := c.s.Leader()
	if p < 0 {
		return errors.New("no primary")
	}
	return (&sqlHTTPConn{hc: rqHTTP(c.from), base: "http://" + hostport(p, litefsSQLPort)}).Exec(q)
}
func (c *litefsSession) QueryInt(q string) (int64, error)        { return c.r.QueryInt(q) }
func (c *litefsSession) QueryStrings(q string) ([]string, error) { return c.r.QueryStrings(q) }
func (c *litefsSession) Close()                                  {}

// ---------------------------------------------------------------- sqlserve

// sqlHTTPConn talks to `dqbench sqlserve`.
type sqlHTTPConn struct {
	hc   *http.Client
	base string
}

func (c *sqlHTTPConn) run(q string) ([][]any, error) {
	resp, err := c.hc.Post(c.base+"/q", "text/plain", strings.NewReader(q))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("http %d: %s", resp.StatusCode, strings.TrimSpace(string(b)))
	}
	var rows [][]any
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	return rows, d.Decode(&rows)
}

func (c *sqlHTTPConn) Exec(q string) error { _, err := c.run(q); return err }
func (c *sqlHTTPConn) QueryInt(q string) (int64, error) {
	rows, err := c.run(q)
	if err != nil {
		return 0, err
	}
	if len(rows) == 0 || len(rows[0]) == 0 {
		return 0, errors.New("no rows")
	}
	return strconv.ParseInt(fmt.Sprint(rows[0][0]), 10, 64)
}
func (c *sqlHTTPConn) QueryStrings(q string) ([]string, error) {
	rows, err := c.run(q)
	if err != nil {
		return nil, err
	}
	out := make([]string, len(rows))
	for i, r := range rows {
		out[i] = fmt.Sprint(r[0])
	}
	return out, nil
}
func (c *sqlHTTPConn) Close() {}

// runSQLServe: `dqbench sqlserve -db PATH -addr HOST:PORT`, the application process on a LiteFS
// node. POST /q runs one statement on a pooled connection and returns its rows as JSON; GET
// /primary returns the mount's .primary file (empty when this node is the primary).
func runSQLServe(args []string) {
	fs := flag.NewFlagSet("sqlserve", flag.ExitOnError)
	path := fs.String("db", "", "database file")
	addr := fs.String("addr", "", "listen address")
	fs.Parse(args)
	pool := make(chan *sqlite.DB, 16)
	for i := 0; i < cap(pool); i++ {
		pool <- nil
	}
	get := func() (*sqlite.DB, error) {
		db := <-pool
		if db != nil {
			return db, nil
		}
		// a replica has no database file until the primary's first transaction arrives
		if _, err := os.Stat(*path); err != nil && !isPrimaryMount(*path) {
			pool <- nil
			return nil, errors.New("no database yet")
		}
		db, err := sqlite.Open(*path)
		if err == nil {
			err = db.Exec("PRAGMA journal_mode=WAL")
		}
		if err != nil {
			if db != nil {
				db.Close()
			}
			pool <- nil
			return nil, err
		}
		return db, nil
	}
	http.HandleFunc("/q", func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		db, err := get()
		if err != nil {
			http.Error(w, err.Error(), 503)
			return
		}
		rows, err := db.Query(string(b))
		// SQLite opens a file it may not write read-only without saying so, and LiteFS refuses
		// writes on a replica: drop the connection so the next one reopens after promotion.
		if err != nil && (strings.Contains(err.Error(), "disk I/O") || strings.Contains(err.Error(), "readonly")) {
			db.Close()
			db = nil
		}
		pool <- db
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		if rows == nil {
			rows = [][]any{}
		}
		json.NewEncoder(w).Encode(rows)
	})
	http.HandleFunc("/primary", func(w http.ResponseWriter, r *http.Request) {
		b, err := os.ReadFile(filepath.Join(filepath.Dir(*path), ".primary"))
		if err != nil && !os.IsNotExist(err) {
			http.Error(w, err.Error(), 503)
			return
		}
		if _, err := os.Stat(filepath.Dir(*path)); err != nil {
			http.Error(w, err.Error(), 503)
			return
		}
		w.Write(b)
	})
	log.Fatal(http.ListenAndServe(*addr, nil))
}

func isPrimaryMount(dbPath string) bool {
	_, err := os.Stat(filepath.Join(filepath.Dir(dbPath), ".primary"))
	return os.IsNotExist(err)
}
