# sqlite_bkrepl

A prototype of SQLite replicated over its own Raft, with local reads under a leader lease, and a
benchmark harness that compares it with [rqlite](https://rqlite.io), [dqlite](https://dqlite.io)
and PostgreSQL 16 with [Patroni](https://patroni.readthedocs.io). The harness measures throughput
and latency at 0–100% writes on 1–20 nodes, replication bytes per write, and what each system does
under crashes and partitions.

Everything runs in Docker. You need only `docker` and `make`:

    make run

That runs the unit and cluster tests, the TLA+ model checks, the benchmark matrix (three times),
the fault tests, and regenerates the report tables and charts in `article/`. A full run takes
about 1.5 hours. `make help` lists the individual targets.

**Status: research prototype.** No snapshots, log compaction or membership changes.

## The prototype

`proto/` is the replica (Go, with a small cgo binding to SQLite in `sqlite/`).

- **Writes (broadcast commit).** The node that receives a write broadcasts it to every node. The
  leader assigns its log position and sends followers only a reference. Each follower, once the
  entry is on its disk, confirms the position straight to the receiving node, which commits on a
  majority, answers the client and tells every node the committed (index, term). About 1.5 round
  trips instead of Raft's 2.
- **Reads (leader lease).** Every node answers reads from its local SQLite. The leader's
  heartbeats carry a lease flag while a majority has acknowledged it within the last two
  heartbeats; a follower may read for two heartbeats (100 ms) after receiving one. Followers answer
  the leader every quarter heartbeat, and at once when they detect a gap. Reads are therefore
  bounded-stale (about 100 ms at worst), not linearizable.
- **Leader stickiness.** Followers ignore vote requests for 300 ms after hearing from a leader, and
  a leader ignores them while a majority has been in contact within 300 ms. Together with the
  lease timing (2 × lease + one-way delay ≤ minimum election timeout) this keeps a reader from
  serving reads once a newer leader can exist.
- **Determinism.** The receiving node picks the random seed and timestamp for each write
  (`random()`, `CURRENT_TIMESTAMP` and friends are rewritten), and followers verify a per-write
  checksum.
- **Off the hot lock.** Log writes (one fsync per batch) and applying SQL run in their own
  goroutines, so a slow disk never delays heartbeats, lease renewal or reads. Acknowledgements only
  ever claim entries that are on disk, and elections compare only the durable log.

## TLA+ models

`tla/BcastRaft.tla` models the broadcast commit path and `tla/LeaseRead.tla` the read lease.
`make tla` runs TLC (in a Java container) on the configurations listed in the `Makefile`: the safe
ones must pass, and each "bug" configuration must find the violation it documents (for example,
counting order-acks delivered by a leader of a different term, Figure 8 of the Raft paper).

## The benchmark harness

`matrix.go`, `faults.go`, `systems.go`, `netsim.go` and `pgwire.go` run all four systems through
one workload inside a single privileged container:

- **Nodes.** Every node is a separate process with its own loopback address (127.0.1.i+1) and OS
  user (uid 2000+i). Node data goes on a tmpfs, so one node's fsync can't stall another's, as it
  would on a shared disk.
- **Network.** `tc netem` adds 1 ms of one-way delay between nodes; `iptables` cuts links for
  partitions (including established connections) and counts the bytes each node sends.
- **Workload.** Closed-loop clients, two per node (one on a single node), run point reads and
  single-row updates on a 1,000-row table at 0, 5, 10, 50, 90 and 100% writes, 10 s per cell.
  Each client talks to its own node; PostgreSQL clients send writes to the primary and reads to
  their own standby.
- **PostgreSQL.** Three Patroni nodes with etcd and one synchronous standby; additional nodes are
  plain asynchronous read replicas.
- **Fault tests** (5 nodes; PostgreSQL on its 3 Patroni nodes): concurrent writes, leader
  `kill -9`, partition with the leader in the minority, an isolated server and an isolated
  client. After each heal the harness checks for lost acknowledged writes, phantom rows, counter
  drift and replicas that differ, and records stale reads and write outages.

Results land in `results/` (JSON plus logs); `tools/report.py` and `tools/charts.py` turn them
into `article/tables.md` and the SVG figures. Narrow a run with, for example:

    make matrix MATRIX_ARGS="-systems proto-bcast-lease -sizes 5,20 -writes 0.05 -diag" RUNS=matrix

(`-diag` prints per-node lease, lock and fsync timings for the prototype.)

## Layout

| path | what |
|---|---|
| `proto/` | the replica: Raft, broadcast commit, lease reads, state machine |
| `sqlite/` | minimal cgo binding to the system libsqlite3 |
| `godqlite/` | trimmed copy of canonical/go-dqlite v1.21.0 (Apache-2.0, see `godqlite/LICENSE`) |
| `tla/` | TLA+ models and TLC configurations |
| `*.go` (root) | the `dqbench` harness: node launchers, network simulation, matrix, fault tests |
| `tools/` | report tables and charts (Python, standard library only) |
| `results/` | benchmark and fault-test results |
| `article/` | report tables and figures generated from `results/` |

Note: go-dqlite's `init()` switches SQLite to single-thread mode for the whole process; `main()`
switches back to multi-thread mode for every subcommand except `dqnode`.
