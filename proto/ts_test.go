package proto

import (
	"fmt"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"dqbench/sqlite"
)

// A leader whose clock is behind the log's last timestamp (say it just took over from a
// leader with a faster clock) must still stamp new entries after it.
func TestLeaderTimestampsNeverGoBack(t *testing.T) {
	ahead := nowTS() + 100
	n := &Node{term: 2, log: []Entry{{}, {Term: 1, Req: "old", TS: ahead}}, reqIdx: map[string]uint64{},
		persistQ: make(chan persistOp, 8)}
	n.leaderAppend(Entry{Req: "a", TS: 1}) // a receiver's TS is ignored
	n.leaderAppend(Entry{Req: "b"})
	n.leaderAppend(Entry{Req: "a"}) // duplicate: not appended again
	if len(n.log) != 4 {
		t.Fatalf("log has %d entries, want 4", len(n.log))
	}
	for j := 2; j < len(n.log); j++ {
		if n.log[j].TS <= n.log[j-1].TS {
			t.Errorf("log[%d].TS = %.6f, not after log[%d].TS = %.6f", j, n.log[j].TS, j-1, n.log[j-1].TS)
		}
	}
}

// Concurrent writes through every node, in both commit modes: each replica's log must carry
// strictly increasing timestamps, and CURRENT_TIMESTAMP / 'now' must never go backwards in
// commit order, identically on every replica.
func TestTimestampsFollowLogOrder(t *testing.T) {
	for _, mode := range []struct{ bcast, payload bool }{{false, false}, {true, false}, {true, true}} {
		t.Run(fmt.Sprintf("bcast=%v/payload=%v", mode.bcast, mode.payload), func(t *testing.T) {
			cfg, cmds := startCluster(t, 3, Config{Bcast: mode.bcast, BcastPayload: mode.payload, LeaseReads: true})
			q := func(i int, s string) Result { return callNode(cfg[i].ClientAdr, ClientReq{Op: "q", SQL: s}) }
			var setup Result
			for deadline := time.Now().Add(12 * time.Second); time.Now().Before(deadline); {
				if setup = q(0, "CREATE TABLE e(at, sec, node)"); setup.OK {
					break
				}
				time.Sleep(100 * time.Millisecond)
			}
			if !setup.OK {
				t.Fatalf("setup: %+v", setup)
			}
			const perClient = 40
			var wg sync.WaitGroup
			errs := make(chan string, 6*perClient)
			for c := 0; c < 6; c++ {
				wg.Add(1)
				go func(node int) {
					defer wg.Done()
					for k := 0; k < perClient; k++ {
						r := q(node, fmt.Sprintf("INSERT INTO e VALUES(strftime('%%Y-%%m-%%d %%H:%%M:%%f','now'), CURRENT_TIMESTAMP, %d)", node))
						if !r.OK {
							errs <- r.Err
						}
					}
				}(c % 3)
			}
			wg.Wait()
			close(errs)
			for e := range errs {
				t.Fatal(e)
			}
			// A write through every node makes each one's next read wait until it has applied
			// everything before it.
			for i := range cfg {
				if r := q(i, "INSERT INTO e VALUES('9999', '9999', -1)"); !r.OK {
					t.Fatal(r.Err)
				}
			}
			var first [][]any
			for i := range cfg {
				var r Result
				for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); {
					if r = q(i, "SELECT at, sec FROM e ORDER BY rowid"); r.OK && len(r.Rows) == 6*perClient+3 {
						break
					}
					time.Sleep(50 * time.Millisecond)
				}
				if !r.OK || len(r.Rows) != 6*perClient+3 {
					t.Fatalf("node %d: %d rows (%s), want %d", i, len(r.Rows), r.Err, 6*perClient+3)
				}
				for k := 1; k < len(r.Rows); k++ {
					for c := 0; c < 2; c++ {
						if r.Rows[k][c].(string) < r.Rows[k-1][c].(string) {
							t.Errorf("node %d row %d: column %d %v before %v", i, k, c, r.Rows[k][c], r.Rows[k-1][c])
						}
					}
				}
				if i == 0 {
					first = r.Rows
				} else if fmt.Sprint(r.Rows) != fmt.Sprint(first) {
					t.Errorf("node %d's rows differ from node 0's", i)
				}
			}
			for i, c := range cmds {
				c.Process.Kill()
				c.Wait()
				db, err := sqlite.Open(filepath.Join(cfg[i].Dir, "raft.db"))
				if err != nil {
					t.Fatal(err)
				}
				rows, err := db.Query("SELECT idx, ts FROM log ORDER BY idx")
				db.Close()
				if err != nil {
					t.Fatal(err)
				}
				for k := 1; k < len(rows); k++ {
					if rows[k][1].(float64) <= rows[k-1][1].(float64) {
						t.Errorf("node %d: log[%d].ts = %.6f, not after log[%d].ts = %.6f",
							i, rows[k][0], rows[k][1], rows[k-1][0], rows[k-1][1])
					}
				}
			}
		})
	}
}
