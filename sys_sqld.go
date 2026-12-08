package main

// libSQL server (sqld, Turso's SQLite fork run as a server): one primary and read replicas.
// Node 0 is the primary; every other node runs sqld as a replica of it over gRPC. A replica
// answers reads from its own copy and forwards writes to the primary, which acknowledges a write
// after committing it locally; replicas pull new frames from the primary asynchronously.
//
// sqld has no failover: the primary is fixed by configuration, so after it dies writes stop
// until it is back.
//
// Clients talk to their own node over Hrana-over-HTTP (POST /v2/pipeline).

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	sqldHTTPPort = 8090
	sqldGRPCPort = 5091
)

type sqldSys struct {
	n   int
	dir string
	p   procs
}

func newSqld(_ string, n int) System { return &sqldSys{n: n} }

func (s *sqldSys) Name() string     { return "sqld" }
func (s *sqldSys) N() int           { return s.n }
func (s *sqldSys) Dialect() Dialect { return sqliteDialect }
func (s *sqldSys) ReadMode() string {
	return "local read on the client's replica (async replication; may be stale); writes forwarded to the fixed primary"
}
func (s *sqldSys) Kill(i int) { s.p.kill(i) }
func (s *sqldSys) Stop()      { s.p.killAll() }

func (s *sqldSys) Start() {
	s.dir = freshDir(fmt.Sprintf("sqld-%d", s.n))
	for i := 0; i < s.n; i++ {
		s.Restart(i)
	}
	if !waitFor(120*time.Second, func() bool {
		for i := 0; i < s.n; i++ {
			c, _ := s.Dial(clientHost(3), i)
			if _, err := c.QueryInt("SELECT 1"); err != nil {
				return false
			}
		}
		return true
	}) {
		log.Fatalf("sqld: cluster did not come up")
	}
}

func (s *sqldSys) Restart(i int) {
	d := nodeDir(s.dir, i, nodeUID(i))
	args := []string{"--db-path", filepath.Join(d, "data.sqld"), "--http-listen-addr", hostport(i, sqldHTTPPort),
		"--no-welcome"}
	if i == 0 {
		args = append(args, "--grpc-listen-addr", hostport(0, sqldGRPCPort))
	} else {
		args = append(args, "--primary-grpc-url", "http://"+hostport(0, sqldGRPCPort))
	}
	s.p.spawn(i, nodeUID(i), filepath.Join(s.dir, fmt.Sprintf("n%d.log", i)), "sqld", args...)
}

// Leader is the configured primary, if it answers.
func (s *sqldSys) Leader() int {
	c, _ := s.Dial(clientHost(3), 0)
	if _, err := c.QueryInt("SELECT 1"); err != nil {
		return -1
	}
	return 0
}

func (s *sqldSys) Dial(from host, i int) (Conn, error) {
	return &sqldConn{hc: rqHTTP(from), url: "http://" + hostport(i, sqldHTTPPort) + "/v2/pipeline"}, nil
}

func (s *sqldSys) ReplicaDigest(i int) (string, error) {
	c, _ := s.Dial(host(i), i)
	return sqlDigest(c)
}

type sqldConn struct {
	hc  *http.Client
	url string
}

type hranaValue struct {
	Type  string `json:"type"`
	Value any    `json:"value"`
}

func (c *sqldConn) run(q string) ([][]hranaValue, error) {
	body, _ := json.Marshal(map[string]any{"requests": []any{
		map[string]any{"type": "execute", "stmt": map[string]any{"sql": q}},
		map[string]any{"type": "close"},
	}})
	resp, err := c.hc.Post(c.url, "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("http %d: %s", resp.StatusCode, strings.TrimSpace(string(b)))
	}
	var r struct {
		Results []struct {
			Type     string                    `json:"type"`
			Error    *struct{ Message string } `json:"error"`
			Response struct {
				Result struct {
					Rows [][]hranaValue `json:"rows"`
				} `json:"result"`
			} `json:"response"`
		} `json:"results"`
	}
	if err := json.Unmarshal(b, &r); err != nil {
		return nil, err
	}
	if len(r.Results) == 0 {
		return nil, errors.New("no results")
	}
	if r.Results[0].Type != "ok" {
		if r.Results[0].Error != nil {
			return nil, errors.New(r.Results[0].Error.Message)
		}
		return nil, errors.New("hrana: " + r.Results[0].Type)
	}
	return r.Results[0].Response.Result.Rows, nil
}

func (c *sqldConn) Exec(q string) error { _, err := c.run(q); return err }

func (c *sqldConn) QueryInt(q string) (int64, error) {
	rows, err := c.run(q)
	if err != nil {
		return 0, err
	}
	if len(rows) == 0 || len(rows[0]) == 0 {
		return 0, errors.New("no rows")
	}
	return strconv.ParseInt(fmt.Sprint(rows[0][0].Value), 10, 64)
}

func (c *sqldConn) QueryStrings(q string) ([]string, error) {
	rows, err := c.run(q)
	if err != nil {
		return nil, err
	}
	out := make([]string, len(rows))
	for i, r := range rows {
		out[i] = fmt.Sprint(r[0].Value)
	}
	return out, nil
}

func (c *sqldConn) Close() {}
