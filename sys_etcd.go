package main

// etcd: the Raft key-value store that configuration and coordination services usually run on.
// It is not SQL, so etcdConn understands the fixed set of statements the matrix and the fault
// tests send (etcdDialect's commands plus the SELECTs in faults.go) and maps each to a key or a
// key prefix.
//
// Every client talks to its own node. etcd forwards writes to the leader, and reads are
// linearizable (etcd's default: the node confirms the leader's commit index with a ReadIndex
// round before answering). A write is a single-key put: etcd has no server-side increment, so the
// matrix's "UPDATE kv SET v = v + 1" becomes a blind put of a new value, and the fault tests'
// counter increment is a compare-and-swap transaction retried on conflict.

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	etcdBenchClient = 2479
	etcdBenchPeer   = 2480
)

type etcdSys struct {
	n   int
	dir string
	p   procs
	ids map[string]int // member id -> node
}

func newEtcd(_ string, n int) System { return &etcdSys{n: n} }

func (s *etcdSys) Name() string     { return "etcd" }
func (s *etcdSys) N() int           { return s.n }
func (s *etcdSys) Dialect() Dialect { return etcdDialect }
func (s *etcdSys) ReadMode() string {
	return "linearizable read on the client's node (ReadIndex round to the leader)"
}
func (s *etcdSys) Kill(i int) { s.p.kill(i) }
func (s *etcdSys) Stop()      { s.p.killAll() }

func (s *etcdSys) Start() {
	s.dir = freshDir(fmt.Sprintf("etcd-%d", s.n))
	s.ids = map[string]int{}
	for i := 0; i < s.n; i++ {
		s.Restart(i)
	}
	if !waitFor(120*time.Second, func() bool {
		for i := 0; i < s.n; i++ {
			if _, _, err := s.status(i); err != nil {
				return false
			}
		}
		return s.Leader() >= 0
	}) {
		log.Fatalf("etcd: cluster did not form")
	}
}

func (s *etcdSys) Restart(i int) {
	var cluster []string
	for j := 0; j < s.n; j++ {
		cluster = append(cluster, fmt.Sprintf("e%d=http://%s", j, hostport(j, etcdBenchPeer)))
	}
	d := nodeDir(s.dir, i, nodeUID(i))
	// Heartbeat and election timeout as in etcd's tuning guide for a low-latency network, and
	// the same as the PostgreSQL configuration's etcd.
	s.p.spawn(i, nodeUID(i), filepath.Join(s.dir, fmt.Sprintf("n%d.log", i)), "etcd-bench",
		"--name", fmt.Sprintf("e%d", i), "--data-dir", filepath.Join(d, "data"),
		"--listen-peer-urls", "http://"+hostport(i, etcdBenchPeer),
		"--initial-advertise-peer-urls", "http://"+hostport(i, etcdBenchPeer),
		"--listen-client-urls", "http://"+hostport(i, etcdBenchClient),
		"--advertise-client-urls", "http://"+hostport(i, etcdBenchClient),
		"--initial-cluster", strings.Join(cluster, ","), "--initial-cluster-state", "new",
		"--heartbeat-interval", "100", "--election-timeout", "1000",
		"--quota-backend-bytes", "4294967296", "--log-level", "warn")
}

// status returns node i's member id and the leader id it knows.
func (s *etcdSys) status(i int) (id, leader string, err error) {
	c := &etcdConn{hc: rqHTTP(clientHost(3)), base: "http://" + hostport(i, etcdBenchClient)}
	var r struct {
		Header struct {
			MemberID string `json:"member_id"`
		} `json:"header"`
		Leader string `json:"leader"`
	}
	if err := c.call("/v3/maintenance/status", map[string]any{}, &r); err != nil {
		return "", "", err
	}
	s.ids[r.Header.MemberID] = i
	return r.Header.MemberID, r.Leader, nil
}

func (s *etcdSys) Leader() int {
	for i := 0; i < s.n; i++ {
		_, l, err := s.status(i)
		if err != nil || l == "" || l == "0" {
			continue
		}
		if li, ok := s.ids[l]; ok {
			return li
		}
		for j := 0; j < s.n; j++ { // learn the other members' ids
			s.status(j)
		}
		if li, ok := s.ids[l]; ok {
			return li
		}
	}
	return -1
}

func (s *etcdSys) Dial(from host, i int) (Conn, error) {
	return &etcdConn{hc: rqHTTP(from), base: "http://" + hostport(i, etcdBenchClient)}, nil
}

// ReplicaDigest hashes every key and value in node i's own copy (a serializable range, answered
// locally without contacting the leader).
func (s *etcdSys) ReplicaDigest(i int) (string, error) {
	c := &etcdConn{hc: rqHTTP(host(i)), base: "http://" + hostport(i, etcdBenchClient), serializable: true}
	kvs, err := c.rangePrefix("", false, false)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	for _, kv := range kvs {
		fmt.Fprintf(h, "%s=%s\n", kv.Key, kv.Value)
	}
	return hex.EncodeToString(h.Sum(nil))[:16], nil
}

// ---------------------------------------------------------------- statements

// The matrix and fault tests write through the dialect; these commands are etcdConn's.
var etcdDialect = Dialect{
	Setup:    []string{"SETUP"},
	ReadKV:   sqliteDialect.ReadKV,
	WriteKV:  func(k int) string { return fmt.Sprintf("PUT kv/%04d", k) },
	Insert:   func(key string, node int) string { return fmt.Sprintf("PUT ev/%s %d", key, node) },
	Incr:     "INCR counter",
	Register: func(v int64) string { return fmt.Sprintf("PUT reg %d", v) },
}

var (
	etcdSelectKV = regexp.MustCompile(`^SELECT v FROM kv WHERE k = (\d+)$`)
	etcdQueries  = map[string]struct {
		key   string
		count bool // count the keys under the prefix key + "/"
	}{
		"SELECT count(*) FROM kv":            {"kv", true},
		"SELECT count(*) FROM ev":            {"ev", true},
		"SELECT v FROM counter WHERE id = 1": {"counter", false},
		"SELECT v FROM reg WHERE id = 1":     {"reg", false},
	}
)

type etcdConn struct {
	hc           *http.Client
	base         string
	serializable bool
}

type etcdKV struct {
	Key, Value string
	ModRev     string
}

func b64(s string) string { return base64.StdEncoding.EncodeToString([]byte(s)) }
func unb64(s string) string {
	b, _ := base64.StdEncoding.DecodeString(s)
	return string(b)
}

func (c *etcdConn) call(path string, body any, out any) error {
	b, _ := json.Marshal(body)
	resp, err := c.hc.Post(c.base+path, "application/json", bytes.NewReader(b))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	rb, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		return fmt.Errorf("http %d: %s", resp.StatusCode, strings.TrimSpace(string(rb)))
	}
	if out != nil {
		return json.Unmarshal(rb, out)
	}
	return nil
}

func (c *etcdConn) put(key, value string) error {
	return c.call("/v3/kv/put", map[string]any{"key": b64(key), "value": b64(value)}, nil)
}

type etcdRangeResp struct {
	Kvs []struct {
		Key         string `json:"key"`
		Value       string `json:"value"`
		ModRevision string `json:"mod_revision"`
	} `json:"kvs"`
	Count string `json:"count"`
}

func (c *etcdConn) get(key string) (*etcdKV, error) {
	var r etcdRangeResp
	if err := c.call("/v3/kv/range", map[string]any{"key": b64(key), "serializable": c.serializable}, &r); err != nil {
		return nil, err
	}
	if len(r.Kvs) == 0 {
		return nil, errors.New("no rows")
	}
	return &etcdKV{key, unb64(r.Kvs[0].Value), r.Kvs[0].ModRevision}, nil
}

// rangePrefix lists the keys under prefix ("" = every key), or with count only counts them.
func (c *etcdConn) rangePrefix(prefix string, count, keysOnly bool) ([]etcdKV, error) {
	key, end := b64(prefix), ""
	if prefix == "" {
		key, end = b64("\x00"), b64("\x00")
	} else {
		end = b64(prefix[:len(prefix)-1] + string(prefix[len(prefix)-1]+1))
	}
	var r etcdRangeResp
	if err := c.call("/v3/kv/range", map[string]any{"key": key, "range_end": end, "count_only": count,
		"keys_only": keysOnly, "serializable": c.serializable}, &r); err != nil {
		return nil, err
	}
	if count {
		n, _ := strconv.Atoi(r.Count) // omitted when 0
		return make([]etcdKV, n), nil
	}
	out := make([]etcdKV, len(r.Kvs))
	for i, kv := range r.Kvs {
		out[i] = etcdKV{unb64(kv.Key), unb64(kv.Value), kv.ModRevision}
	}
	sort.Slice(out, func(a, b int) bool { return out[a].Key < out[b].Key })
	return out, nil
}

// incr adds 1 to key with a compare-and-swap on its modification revision, retrying on
// conflict; one attempt is a linearizable read and a transaction.
func (c *etcdConn) incr(key string) error {
	for {
		kv, err := c.get(key)
		if err != nil {
			return err
		}
		v, _ := strconv.ParseInt(kv.Value, 10, 64)
		var r struct {
			Succeeded bool `json:"succeeded"`
		}
		err = c.call("/v3/kv/txn", map[string]any{
			"compare": []any{map[string]any{"key": b64(key), "target": "MOD", "result": "EQUAL", "mod_revision": kv.ModRev}},
			"success": []any{map[string]any{"request_put": map[string]any{"key": b64(key), "value": b64(fmt.Sprint(v + 1))}}},
		}, &r)
		if err != nil || r.Succeeded {
			return err
		}
	}
}

func (c *etcdConn) Exec(q string) error {
	f := strings.Fields(q)
	switch {
	case q == "SETUP":
		for k := 1; k <= 1000; k++ {
			if err := c.put(fmt.Sprintf("kv/%04d", k), "0"); err != nil {
				return err
			}
		}
		for _, k := range []string{"counter", "reg"} {
			if err := c.put(k, "0"); err != nil {
				return err
			}
		}
		return nil
	case f[0] == "PUT" && len(f) == 2:
		return c.put(f[1], fmt.Sprint(rand.Int63n(1e9)))
	case f[0] == "PUT" && len(f) == 3:
		return c.put(f[1], f[2])
	case f[0] == "INCR":
		return c.incr(f[1])
	}
	return fmt.Errorf("etcd: unsupported statement %q", q)
}

func (c *etcdConn) QueryInt(q string) (int64, error) {
	if m := etcdSelectKV.FindStringSubmatch(q); m != nil {
		kv, err := c.get(fmt.Sprintf("kv/%04d", atoi(m[1])))
		if err != nil {
			return 0, err
		}
		return strconv.ParseInt(kv.Value, 10, 64)
	}
	e, ok := etcdQueries[q]
	if !ok {
		return 0, fmt.Errorf("etcd: unsupported query %q", q)
	}
	if e.count {
		kvs, err := c.rangePrefix(e.key+"/", true, false)
		return int64(len(kvs)), err
	}
	kv, err := c.get(e.key)
	if err != nil {
		return 0, err
	}
	return strconv.ParseInt(kv.Value, 10, 64)
}

func (c *etcdConn) QueryStrings(q string) ([]string, error) {
	if q != "SELECT k FROM ev" {
		return nil, fmt.Errorf("etcd: unsupported query %q", q)
	}
	kvs, err := c.rangePrefix("ev/", false, true)
	if err != nil {
		return nil, err
	}
	out := make([]string, len(kvs))
	for i, kv := range kvs {
		out[i] = strings.TrimPrefix(kv.Key, "ev/")
	}
	return out, nil
}

func (c *etcdConn) Close() {}
