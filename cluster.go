package main

import (
	"bufio"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"dqbench/godqlite/client"
	"dqbench/godqlite/driver"
	"dqbench/proto"
	"dqbench/sqlite"
)

type Cluster struct {
	Kind  string // "proto" or "dq"
	N     int
	Dir   string
	Delay time.Duration
	Flags []string // extra proto flags: -bcast
	procs map[int]*exec.Cmd
	proxy *exec.Cmd
}

func self() string { p, _ := os.Executable(); return p }

func NewCluster(kind string, n int, dir string, delay time.Duration, flags ...string) *Cluster {
	if !strings.HasPrefix(dir, "/tmp/dqbench/") {
		log.Fatalf("refusing to use data dir outside /tmp/dqbench/: %s", dir)
	}
	os.RemoveAll(dir)
	os.MkdirAll(dir, 0o755)
	return &Cluster{Kind: kind, N: n, Dir: dir, Delay: delay, Flags: flags, procs: map[int]*exec.Cmd{}}
}

func (c *Cluster) base() int {
	if c.Kind == "dq" {
		return dqBase
	}
	return protoPeerBase
}

func (c *Cluster) Start() {
	var m []string
	for i := 0; i < c.N; i++ {
		for j := 0; j < c.N; j++ {
			if i != j {
				m = append(m, fmt.Sprintf("%d=%d", proxyPort(i, j), c.base()+j))
			}
		}
	}
	c.proxy = c.spawn(filepath.Join(c.Dir, "proxy.log"), "proxy", "-delay", c.Delay.String(), "-map", strings.Join(m, ","))
	for i := 0; i < c.N; i++ {
		c.StartNode(i)
	}
	if c.Kind == "dq" {
		c.formDQ()
	}
}

func (c *Cluster) spawn(logf string, args ...string) *exec.Cmd {
	f, _ := os.OpenFile(logf, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	cmd := exec.Command(self(), args...)
	cmd.Stdout, cmd.Stderr = f, f
	if err := cmd.Start(); err != nil {
		log.Fatal(err)
	}
	return cmd
}

func (c *Cluster) StartNode(i int) {
	dir := filepath.Join(c.Dir, fmt.Sprintf("n%d", i))
	logf := filepath.Join(c.Dir, fmt.Sprintf("n%d.log", i))
	if c.Kind == "dq" {
		c.procs[i] = c.spawn(logf, "dqnode", "-i", fmt.Sprint(i), "-n", fmt.Sprint(c.N), "-dir", dir)
	} else {
		args := append([]string{"proto", "-i", fmt.Sprint(i), "-n", fmt.Sprint(c.N), "-dir", dir}, c.Flags...)
		c.procs[i] = c.spawn(logf, args...)
	}
}

func (c *Cluster) Kill(i int) {
	if p := c.procs[i]; p != nil {
		p.Process.Signal(syscall.SIGKILL)
		p.Wait()
		delete(c.procs, i)
	}
}

func (c *Cluster) Alive(i int) bool { return c.procs[i] != nil }

func (c *Cluster) Stop() {
	for i := range c.procs {
		c.Kill(i)
	}
	if c.proxy != nil {
		c.proxy.Process.Signal(syscall.SIGKILL)
		c.proxy.Wait()
	}
}

// ---------------------------------------------------------------- dqlite cluster formation

func (c *Cluster) dqStore() client.NodeStore {
	st := client.NewInmemNodeStore()
	var infos []client.NodeInfo
	for i := 0; i < c.N; i++ {
		infos = append(infos, client.NodeInfo{ID: dqID(i), Address: addr(dqBase + i), Role: client.Voter})
	}
	st.Set(context.Background(), infos)
	return st
}

func (c *Cluster) formDQ() {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	var cli *client.Client
	var err error
	for {
		if cli, err = client.New(ctx, addr(dqBase)); err == nil {
			if _, err = cli.Leader(ctx); err == nil {
				break
			}
			cli.Close()
		}
		if ctx.Err() != nil {
			log.Fatalf("dqlite bootstrap: %v", err)
		}
		time.Sleep(100 * time.Millisecond)
	}
	cli.Close()
	for i := 1; i < c.N; i++ {
		for {
			lc, err := client.FindLeader(ctx, c.dqStore())
			if err == nil {
				err = lc.Add(ctx, client.NodeInfo{ID: dqID(i), Address: addr(dqBase + i), Role: client.Voter})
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
	lc, err := client.FindLeader(ctx, c.dqStore())
	if err != nil {
		log.Fatal(err)
	}
	defer lc.Close()
	nodes, _ := lc.Cluster(ctx)
	voters := 0
	for _, nd := range nodes {
		if nd.Role == client.Voter {
			voters++
		}
	}
	log.Printf("dqlite cluster formed: %d nodes, %d voters", len(nodes), voters)
}

var dqDrivers sync.Map

// DQDB opens a database/sql handle whose connections originate "at" node i: connections to
// other nodes go through the delay proxy, exactly like the prototype's client traffic.
func (c *Cluster) DQDB(i int) *sql.DB {
	name := fmt.Sprintf("dqlite-%d", i)
	if _, loaded := dqDrivers.LoadOrStore(name, true); !loaded {
		drv, err := driver.New(c.dqStore(), driver.WithDialFunc(dqDial(i, c.N)),
			driver.WithConnectionTimeout(5*time.Second), driver.WithContextTimeout(10*time.Second))
		if err != nil {
			log.Fatal(err)
		}
		sql.Register(name, drv)
	}
	db, err := sql.Open(name, "bench.db")
	if err != nil {
		log.Fatal(err)
	}
	return db
}

// ---------------------------------------------------------------- prototype client

type PClient struct {
	c   net.Conn
	r   *bufio.Scanner
	enc *json.Encoder
}

func DialProto(i int) (*PClient, error) {
	c, err := net.DialTimeout("tcp", addr(protoClientBase+i), time.Second)
	if err != nil {
		return nil, err
	}
	sc := bufio.NewScanner(c)
	sc.Buffer(make([]byte, 1<<20), 1<<24)
	return &PClient{c, sc, json.NewEncoder(c)}, nil
}

func (p *PClient) Close() { p.c.Close() }

func (p *PClient) do(req proto.ClientReq, out any) error {
	p.c.SetDeadline(time.Now().Add(15 * time.Second))
	if err := p.enc.Encode(req); err != nil {
		return err
	}
	if !p.r.Scan() {
		return fmt.Errorf("connection closed")
	}
	return json.Unmarshal(p.r.Bytes(), out)
}

func (p *PClient) Q(sqlText string) proto.Result {
	var r proto.Result
	if err := p.do(proto.ClientReq{Op: "q", SQL: sqlText}, &r); err != nil {
		return proto.Result{Err: "conn: " + err.Error()}
	}
	return r
}

// one-shot helpers for tests
func pq(i int, sqlText string) proto.Result {
	p, err := DialProto(i)
	if err != nil {
		return proto.Result{Err: "conn: " + err.Error()}
	}
	defer p.Close()
	return p.Q(sqlText)
}

type Status struct {
	ID       string         `json:"id"`
	Role     string         `json:"role"`
	Term     uint64         `json:"term"`
	Leader   string         `json:"leader"`
	Log      uint64         `json:"log"`
	Commit   uint64         `json:"commit"`
	Applied  uint64         `json:"applied"`
	Diverged map[string]any `json:"diverged"`
	Stats    proto.Stats    `json:"stats"`
}

func pstatus(i int) *Status {
	p, err := DialProto(i)
	if err != nil {
		return nil
	}
	defer p.Close()
	var s Status
	if p.do(proto.ClientReq{Op: "status"}, &s) != nil {
		return nil
	}
	return &s
}

func padmin(i int, req proto.ClientReq) {
	if p, err := DialProto(i); err == nil {
		var r proto.Result
		p.do(req, &r)
		p.Close()
	}
}

// ---------------------------------------------------------------- replica checksums

func replicaChecksum(dir string) string {
	db, err := sqlite.Open("file:" + filepath.Join(dir, "data.db") + "?mode=ro")
	if err != nil {
		return "ERR:" + err.Error()
	}
	defer db.Close()
	h := sha256.New()
	tables, _ := db.Query("SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%' AND name != '_raft' ORDER BY name")
	for _, t := range tables {
		rows, err := db.Query(fmt.Sprintf("SELECT * FROM %q ORDER BY 1", t[0].(string)))
		if err != nil {
			return "ERR:" + err.Error()
		}
		fmt.Fprintf(h, "%s:%#v;", t[0], rows)
	}
	return hex.EncodeToString(h.Sum(nil))[:12]
}
