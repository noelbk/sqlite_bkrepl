package main

// Bedrock (Expensify): SQLite with Paxos-elected leadership. Every node is a full replica;
// clients talk to their own node, which answers reads from its local database and escalates
// writes to the leader. The leader commits a write locally and streams it to the followers
// without waiting for them (Bedrock's docs: a leader that crashes with commits nobody else has
// loses them), then replies through the escalating node.
//
// The node with the highest priority leads; node i gets priority 100-i, so n0 leads and takes
// leadership back when it returns after a failure, as Bedrock's docs describe.

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Bedrock replicates statements, so it refuses non-deterministic SQL such as random(); the
// client draws the random value instead.
var bedrockDialect = func() Dialect {
	d := sqliteDialect
	d.WriteKV = func(k int) string {
		return fmt.Sprintf("UPDATE kv SET v = v + 1, r = %d WHERE k = %d", rand.Int63n(1e18), k)
	}
	return d
}()

const (
	bedrockClientPort = 8888
	bedrockPeerPort   = 8889
	bedrockPrivPort   = 8890 // followers escalate writes to the leader's private command port
	bedrockCtlPort    = 8891
)

type bedrockSys struct {
	n       int
	dir     string
	p       procs
	started map[int]bool
}

func newBedrock(_ string, n int) System { return &bedrockSys{n: n} }

func (s *bedrockSys) Name() string     { return "bedrock" }
func (s *bedrockSys) N() int           { return s.n }
func (s *bedrockSys) Dialect() Dialect { return bedrockDialect }
func (s *bedrockSys) ReadMode() string {
	return "local read on the client's node (async replication; may be stale); writes escalated to the leader"
}
func (s *bedrockSys) Kill(i int) { s.p.kill(i) }
func (s *bedrockSys) Stop()      { s.p.killAll() }

func (s *bedrockSys) Start() {
	s.dir = freshDir(fmt.Sprintf("bedrock-%d", s.n))
	s.started = map[int]bool{}
	for i := 0; i < s.n; i++ {
		s.Restart(i)
	}
	if !waitFor(120*time.Second, func() bool {
		if s.Leader() < 0 {
			return false
		}
		for i := 0; i < s.n; i++ {
			if st := s.state(i); st != "LEADING" && st != "FOLLOWING" {
				return false
			}
		}
		return true
	}) {
		log.Fatalf("bedrock: cluster did not form (leader=%d)", s.Leader())
	}
}

func (s *bedrockSys) Restart(i int) {
	d := nodeDir(s.dir, i, nodeUID(i))
	var peers []string
	for j := 0; j < s.n; j++ {
		if j != i {
			peers = append(peers, fmt.Sprintf("%s?nodeName=n%d", hostport(j, bedrockPeerPort), j))
		}
	}
	args := []string{"-db", filepath.Join(d, "bedrock.db"), "-serverHost", hostport(i, bedrockClientPort),
		"-nodeHost", hostport(i, bedrockPeerPort), "-nodeName", fmt.Sprintf("n%d", i),
		// both default to localhost, which every node on this one host would share
		"-commandPortPrivate", hostport(i, bedrockPrivPort), "-controlPort", hostport(i, bedrockCtlPort),
		"-priority", fmt.Sprint(100 - i), "-plugins", "db", "-cacheSize", "65536", "-workerThreads", "8"}
	if len(peers) > 0 {
		args = append(args, "-peerList", strings.Join(peers, ","))
	}
	if !s.started[i] {
		args = append(args, "-clean")
		s.started[i] = true
	}
	s.p.spawn(i, nodeUID(i), filepath.Join(s.dir, fmt.Sprintf("n%d.log", i)), "bedrock", args...)
}

// state is node i's cluster state (LEADING, FOLLOWING, SEARCHING, ...), "" if unreachable.
func (s *bedrockSys) state(i int) string {
	c := &bedrockConn{from: clientHost(3), addr: hostport(i, bedrockClientPort)}
	defer c.Close()
	_, body, err := c.request("Status", nil)
	if err != nil {
		return ""
	}
	var st struct {
		State string `json:"state"`
	}
	json.Unmarshal(body, &st)
	return st.State
}

func (s *bedrockSys) Leader() int {
	for i := 0; i < s.n; i++ {
		if s.state(i) == "LEADING" {
			return i
		}
	}
	return -1
}

func (s *bedrockSys) Dial(from host, i int) (Conn, error) {
	return &bedrockConn{from: from, addr: hostport(i, bedrockClientPort)}, nil
}

func (s *bedrockSys) ReplicaDigest(i int) (string, error) {
	c := &bedrockConn{from: host(i), addr: hostport(i, bedrockClientPort)}
	defer c.Close()
	return sqlDigest(c)
}

// bedrockConn: one persistent connection, requests in Bedrock's line protocol.
type bedrockConn struct {
	from host
	addr string
	c    net.Conn
	r    *bufio.Reader
}

func (b *bedrockConn) request(method string, hdr map[string]string) (status string, body []byte, err error) {
	if b.c == nil {
		c, err := dialFrom(b.from, b.addr)
		if err != nil {
			return "", nil, err
		}
		b.c, b.r = c, bufio.NewReader(c)
	}
	defer func() {
		if err != nil && b.c != nil {
			b.c.Close()
			b.c = nil
		}
	}()
	var sb strings.Builder
	sb.WriteString(method + "\r\n")
	for k, v := range hdr {
		sb.WriteString(k + ": " + v + "\r\n")
	}
	sb.WriteString("\r\n")
	b.c.SetDeadline(time.Now().Add(10 * time.Second))
	if _, err = io.WriteString(b.c, sb.String()); err != nil {
		return "", nil, err
	}
	status, err = b.r.ReadString('\n')
	if err != nil {
		return "", nil, err
	}
	status = strings.TrimSpace(status)
	n := 0
	for {
		l, err := b.r.ReadString('\n')
		if err != nil {
			return "", nil, err
		}
		l = strings.TrimSpace(l)
		if l == "" {
			break
		}
		if k, v, ok := strings.Cut(l, ":"); ok && strings.EqualFold(k, "Content-Length") {
			n, _ = strconv.Atoi(strings.TrimSpace(v))
		}
	}
	body = make([]byte, n)
	if _, err = io.ReadFull(b.r, body); err != nil {
		return "", nil, err
	}
	return status, body, nil
}

func (b *bedrockConn) query(q string) ([][]any, error) {
	status, body, err := b.request("Query", map[string]string{"query": strings.TrimRight(q, ";") + ";", "format": "json"})
	if err != nil {
		return nil, err
	}
	if !strings.HasPrefix(status, "200") {
		return nil, errors.New(status)
	}
	if len(body) == 0 {
		return nil, nil
	}
	var r struct {
		Rows [][]any `json:"rows"`
	}
	d := json.NewDecoder(bytes.NewReader(body))
	d.UseNumber() // keep large integers exact
	if err := d.Decode(&r); err != nil {
		return nil, fmt.Errorf("bad response %q: %v", body, err)
	}
	return r.Rows, nil
}

func (b *bedrockConn) Exec(q string) error { _, err := b.query(q); return err }

func (b *bedrockConn) QueryInt(q string) (int64, error) {
	rows, err := b.query(q)
	if err != nil {
		return 0, err
	}
	if len(rows) == 0 || len(rows[0]) == 0 {
		return 0, errors.New("no rows")
	}
	return strconv.ParseInt(fmt.Sprint(rows[0][0]), 10, 64)
}

func (b *bedrockConn) QueryStrings(q string) ([]string, error) {
	rows, err := b.query(q)
	if err != nil {
		return nil, err
	}
	out := make([]string, len(rows))
	for i, r := range rows {
		out[i] = fmt.Sprint(r[0])
	}
	return out, nil
}

func (b *bedrockConn) Close() {
	if b.c != nil {
		b.c.Close()
		b.c = nil
	}
}
