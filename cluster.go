package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"

	"dqbench/proto"
	"dqbench/sqlite"
)

// Cluster is the prototype-only cluster used by the `test` command (test.go). It runs on the
// same per-node addresses and delay setup as the cross-system harness.
type Cluster struct {
	N     int
	Dir   string
	Delay time.Duration
	sys   *protoSys
	up    map[int]bool
}

func self() string { p, _ := os.Executable(); return p }

func NewCluster(kind string, n int, dir string, delay time.Duration, flags ...string) *Cluster {
	if kind != "proto" {
		log.Fatalf("Cluster supports only the prototype; use the System adapters for %s", kind)
	}
	if !strings.HasPrefix(dir, dataRoot) {
		log.Fatalf("refusing to use data dir outside %s: %s", dataRoot, dir)
	}
	name := strings.TrimPrefix(dir, dataRoot)
	return &Cluster{N: n, Dir: dir, Delay: delay, up: map[int]bool{},
		sys: &protoSys{name: name, n: n, flags: flags}}
}

func (c *Cluster) Start() {
	SetupNet(c.N, c.Delay)
	c.sys.dir = freshDir(strings.TrimPrefix(c.Dir, dataRoot))
	for i := 0; i < c.N; i++ {
		c.StartNode(i)
	}
}

func (c *Cluster) StartNode(i int)  { c.sys.Restart(i); c.up[i] = true }
func (c *Cluster) Kill(i int)       { c.sys.Kill(i); delete(c.up, i) }
func (c *Cluster) Alive(i int) bool { return c.up[i] }
func (c *Cluster) Stop()            { c.sys.Stop(); c.up = map[int]bool{} }

// ---------------------------------------------------------------- prototype client

type PClient struct {
	c   net.Conn
	r   *bufio.Scanner
	enc *json.Encoder
}

// DialProto connects a client located on node i to node i.
func DialProto(i int) (*PClient, error) {
	c, err := dialFrom(host(i), hostport(i, protoClientPort))
	if err != nil {
		return nil, err
	}
	return newPClient(c), nil
}

func newPClient(c net.Conn) *PClient {
	sc := bufio.NewScanner(c)
	sc.Buffer(make([]byte, 1<<20), 1<<24)
	return &PClient{c, sc, json.NewEncoder(c)}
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
