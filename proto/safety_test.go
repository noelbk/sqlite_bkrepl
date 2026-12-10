package proto

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"dqbench/sqlite"
)

func TestSQLPolicy(t *testing.T) {
	db, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.Exec("CREATE TABLE t(v); CREATE TABLE _raft(k,v)"); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{"BEGIN", "COMMIT", "SAVEPOINT s", "PRAGMA writable_schema=ON", "ATTACH ':memory:' AS other", "SELECT last_insert_rowid()", "INSERT INTO t VALUES(changes())", "DELETE FROM _raft"} {
		if _, err := db.UserQuery(q); err == nil {
			t.Errorf("accepted %s", q)
		}
		if db.InTxn() {
			t.Fatalf("request leaked a transaction: %s", q)
		}
	}
	if _, err := db.UserQuery("INSERT INTO t VALUES(42)"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.UserQuery("SELECT * FROM t"); err != nil {
		t.Fatal(err)
	}
}

func TestCommitMarker(t *testing.T) {
	sm, err := OpenSM(filepath.Join(t.TempDir(), "data.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer sm.db.Close()
	// No open transaction: COMMIT must fail and must not publish an applied index.
	if err := sm.CommitAt(7); err == nil {
		t.Fatal("expected COMMIT failure")
	}
	if sm.applied != 0 {
		t.Fatalf("published failed commit: %d", sm.applied)
	}
}

func TestNodeProcess(t *testing.T) {
	raw := os.Getenv("DQBENCH_TEST_NODE")
	if raw == "" {
		return
	}
	var cfg Config
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		panic(err)
	}
	if _, err := Start(cfg); err != nil {
		panic(err)
	}
	select {}
}

func unusedAddr(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	a := l.Addr().String()
	l.Close()
	return a
}

// startCluster runs n replicas, each in its own process (this test binary running
// TestNodeProcess), with base's mode flags and a 20 ms heartbeat. Logs go to <dir>/<i>.log.
func startCluster(t *testing.T, n int, base Config) ([]Config, []*exec.Cmd) {
	t.Helper()
	dir := t.TempDir()
	cfg := make([]Config, n)
	cmds := make([]*exec.Cmd, n)
	for i := range cfg {
		cfg[i] = base
		cfg[i].ID, cfg[i].PeerListen, cfg[i].ClientAdr = fmt.Sprint(i), unusedAddr(t), unusedAddr(t)
		cfg[i].Dir, cfg[i].HB = filepath.Join(dir, fmt.Sprint(i)), 20*time.Millisecond
	}
	for i := range cfg {
		cfg[i].Peers = map[string]string{}
		for j := range cfg {
			if i != j {
				cfg[i].Peers[cfg[j].ID] = cfg[j].PeerListen
			}
		}
		raw, _ := json.Marshal(cfg[i])
		cmds[i] = exec.Command(os.Args[0], "-test.run=^TestNodeProcess$")
		cmds[i].Env = append(os.Environ(), "DQBENCH_TEST_NODE="+string(raw))
		f, err := os.Create(filepath.Join(dir, fmt.Sprintf("%d.log", i)))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { f.Close() })
		cmds[i].Stdout = f
		cmds[i].Stderr = f
		if err := cmds[i].Start(); err != nil {
			t.Fatal(err)
		}
		cmd := cmds[i]
		t.Cleanup(func() { cmd.Process.Kill(); cmd.Wait() })
	}
	return cfg, cmds
}

func callNode(addr string, req ClientReq) Result {
	c, err := net.DialTimeout("tcp", addr, time.Second)
	if err != nil {
		return Result{Err: err.Error()}
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(7 * time.Second))
	if err := json.NewEncoder(c).Encode(req); err != nil {
		return Result{Err: err.Error()}
	}
	var r Result
	if err := json.NewDecoder(c).Decode(&r); err != nil {
		return Result{Err: err.Error()}
	}
	return r
}

func TestBarrierCluster(t *testing.T) {
	for _, mode := range []struct{ bcast, payload, leader bool }{
		{false, false, false}, {true, false, false}, {true, true, false}, {false, false, true}, {true, false, true}} {
		bcast := mode.bcast
		t.Run(fmt.Sprintf("bcast=%v/payload=%v/leader=%v", bcast, mode.payload, mode.leader), func(t *testing.T) {
			cfg, cmds := startCluster(t, 3, Config{Bcast: bcast, BcastPayload: mode.payload, LeaderReads: mode.leader})
			var setup Result
			for deadline := time.Now().Add(12 * time.Second); time.Now().Before(deadline); {
				setup = callNode(cfg[0].ClientAdr, ClientReq{Op: "q", SQL: "CREATE TABLE t(v INTEGER)"})
				if setup.OK {
					break
				}
				time.Sleep(100 * time.Millisecond)
			}
			if !setup.OK {
				t.Fatalf("setup: %+v", setup)
			}
			q := func(i int, s string) Result { return callNode(cfg[i].ClientAdr, ClientReq{Op: "q", SQL: s}) }
			if r := q(1, "INSERT INTO t VALUES(0)"); !r.OK {
				t.Fatal(r.Err)
			}
			for i := 0; i < 9; i++ {
				if r := q(i%3, "UPDATE t SET v=v+1"); !r.OK {
					t.Fatal(r.Err)
				}
				r := q((i+1)%3, "SELECT v FROM t")
				if !r.OK || len(r.Rows) != 1 || r.Rows[0][0] != float64(i+1) {
					t.Fatalf("read after write %d: %+v", i, r)
				}
			}
			for _, sql := range []string{"BEGIN", "SELECT last_insert_rowid()", "DELETE FROM _raft"} {
				if r := q(0, sql); r.OK {
					t.Fatalf("accepted %s", sql)
				}
			}
			// Restart a replica and require it to catch up before returning the next read.
			cmds[1].Process.Kill()
			cmds[1].Wait()
			old := cmds[1]
			cmds[1] = exec.Command(os.Args[0], "-test.run=^TestNodeProcess$")
			cmds[1].Env = old.Env
			cmds[1].Stdout = old.Stdout
			cmds[1].Stderr = old.Stderr
			if err := cmds[1].Start(); err != nil {
				t.Fatal(err)
			}
			restarted := cmds[1]
			t.Cleanup(func() { restarted.Process.Kill(); restarted.Wait() })
			var after Result
			for deadline := time.Now().Add(12 * time.Second); time.Now().Before(deadline); {
				after = q(1, "SELECT v FROM t")
				if after.OK {
					break
				}
				time.Sleep(50 * time.Millisecond)
			}
			if !after.OK || len(after.Rows) != 1 || after.Rows[0][0] != float64(9) {
				t.Fatalf("read after restart: %+v", after)
			}
			// The isolated replica cannot complete a newly proposed barrier, irrespective of leases.
			if r := callNode(cfg[0].ClientAdr, ClientReq{Op: "part", Peers: []string{"1", "2"}}); !r.OK {
				t.Fatal(r.Err)
			}
			// Leader-local reads may remain stale until check-quorum steps the old leader down.
			if mode.leader {
				time.Sleep(700 * time.Millisecond)
			}
			if r := q(0, "SELECT v FROM t"); r.OK {
				t.Fatalf("isolated read succeeded: %+v", r)
			}
			if r := q(2, "UPDATE t SET v=v+1"); !r.OK {
				t.Fatal(r.Err)
			}
		})
	}
}
