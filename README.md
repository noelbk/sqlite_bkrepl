# sqlite_bkrepl

There are several systems that replicate [SQLite](https://www.sqlite.org/)
across machines.  Each makes different trade-offs.
I was curious how they were implemented and how they compared to each
other.  I wrote my own prototype,
[sqlite_bkrepl](https://github.com/noelbk/sqlite_bkrepl), and compared
it to other replicated SQLite systems, PostgreSQL, and etcd.  I tested
latency (speed) of reads and writes, how they handled faults, and
network overhead.

Here's a summary at 10 nodes, 10% writes and 90% reads, 250 µs one-way
delay between nodes. The full report, with the contenders, method,
caveats, detailed results and conclusions, is published at
[burton-krahn.com/20261206-replicated-sqlite](https://burton-krahn.com/20261206-replicated-sqlite); its source is
[article/distributed-sqlite.md](article/distributed-sqlite.md).

![Read and write latency, failover time and network overhead on 10 nodes at 10% writes](article/fig-summary.svg)

## This repository

A prototype of SQLite replicated over its own Raft, with local reads under a leader lease, and a
benchmark harness that compares it with [rqlite](https://rqlite.io), [dqlite](https://dqlite.io),
[LiteFS](https://fly.io/docs/litefs/), [libSQL's sqld](https://github.com/tursodatabase/libsql),
[Bedrock](https://bedrockdb.com), [etcd](https://etcd.io) and PostgreSQL 16 with
[Patroni](https://patroni.readthedocs.io). The harness measures throughput
and latency at 0–100% writes on 1–20 nodes, network bytes per read and per write, and what each system does
under crashes and partitions.

Everything runs in Docker. You need only `docker` and `make`:

    make run

That runs the unit and cluster tests, the TLA+ model checks, the benchmark matrix (three times),
the fault tests, and regenerates the report tables and charts in [`article/`](article/). A full run takes
about 1.5 hours: 30 minutes of TLA+ checks and an hour of benchmarks and fault tests.
`make tla-long` runs the two large safe configurations, which take many hours.
Nothing is installed on the host: everything is built and run inside `--rm` containers.
`make clean` removes a run's scratch output (TLC output, logs); `make distclean` also removes
the downloaded TLA+ tools and the Docker images the run built or pulled. `make help` lists the individual targets.

**Status: research prototype.** No snapshots, log compaction or membership changes.

## The prototype

[`proto/`](proto/) is the replica (Go, with a small cgo binding to SQLite in [`sqlite/`](sqlite/)).

- **Writes (direct acks).** The node that receives a write forwards it to the leader, which
  assigns its log position and sends it to every follower, batching writes that arrive together.
  Each follower, once the entry is on its disk, confirms the position straight to the receiving
  node, which commits on a majority, answers the client and tells the leader the committed
  (index, term); the leader passes the commit index on in its next append. About 1.5 round trips
  instead of Raft's 2, and about 3 messages per follower per write. `-bcast-payload` (system
  `proto-bcastpay-lease`) runs the original variant, in which the receiver broadcasts the write
  to every node, the leader sends only a reference, and the receiver tells every node about the
  commit: the same round trips, but about 4 messages per follower per write, none batched.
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

[`tla/BcastRaft.tla`](tla/BcastRaft.tla) models the broadcast commit path: asynchronous log writes (an entry is in
memory before it is on disk), crashes that lose what was not yet written, order-acks to the
receiving node and the leader, and commit notices. [`tla/LeaseRead.tla`](tla/LeaseRead.tla) is a timed model of the
read lease. `make tla` runs TLC (in a Java container) on the configurations listed in the
[`Makefile`](Makefile): the safe ones must pass, and each "bug" configuration must find the violation it
documents. The model already matches the leader-forwarding path: a client's write message is
consumed only by the leader, followers get the payload inside the append, and commit notices to
nodes other than the leader may be dropped like any message, which is the same as sending them to
the leader alone.

| configuration | what it checks | result |
|---|---|---|
| [`MCBcastRaftDurableSmall`](tla/MCBcastRaftDurableSmall.cfg) | 3 nodes, 2 terms, 1 crash | passes, exhaustive |
| [`MCBcastRaftDurable`](tla/MCBcastRaftDurable.cfg) | 3 nodes, 3 terms, 2 crashes | no violation in 400M distinct states (not exhaustive) |
| [`MCBcastRaftSafe2`](tla/MCBcastRaftSafe2.cfg) | 3 nodes, 4 terms, no crashes | no violation in 100M distinct states (not exhaustive) |
| [`MCBcastRaftBug2`](tla/MCBcastRaftBug2.cfg) | count acks from any leader, not the entry's own (Raft fig. 8) | violation |
| [`MCBcastRaftAckEarly`](tla/MCBcastRaftAckEarly.cfg) | followers ack entries before they are on disk | violation |
| [`MCBcastRaftAckOldTerm`](tla/MCBcastRaftAckOldTerm.cfg) | followers ack after moving to a newer term | violation |
| [`MCLease10_safe`](tla/MCLease10_safe.cfg) | lease with 2 × lease + delay ≤ election timeout, sticky votes | passes, exhaustive |
| [`MCLease10_timing3`](tla/MCLease10_timing3.cfg), [`MCLease_leaderL`](tla/MCLease_leaderL.cfg), [`MCLeaseS_nosticky`](tla/MCLeaseS_nosticky.cfg) | timing too tight; leader votes when its lease lapses; no stickiness | violations |

`AckOldTerm` is a bug TLC found in the prototype: a follower holding an entry only in memory
votes, on its durable log, for a candidate that lacks the entry, then writes the entry and
acknowledges it under the old term, so the old leader can commit a write the new leader will
overwrite. Followers now acknowledge only entries delivered in their current term.

## The benchmark harness

[`matrix.go`](matrix.go), [`faults.go`](faults.go), [`systems.go`](systems.go), `sys_*.go`, [`netsim.go`](netsim.go) and [`pgwire.go`](pgwire.go) run all eight
systems through one workload inside a single privileged container. Binaries come from each
project's official Docker image (etcd 3.6.6, Consul 1.21.5, LiteFS 0.5.11, sqld 0.24.33); rqlite
8.36.4 and Bedrock (no official image) are built from pinned sources in the [`Dockerfile`](Dockerfile).

- **Nodes.** Every node is a separate process with its own loopback address (127.0.1.i+1) and OS
  user (uid 2000+i). Node data goes on a tmpfs, so one node's fsync can't stall another's, as it
  would on a shared disk.
- **Simulated disk.** `make matrix` passes `-fsync 100us` (`MATRIX_ARGS`), which gives each node
  its own simulated disk: every node process runs under `dqbench fsyncwrap`, a seccomp
  user-notification filter that makes each sync call (fsync, fdatasync, durable
  `sync_file_range`/`msync`, and writes to `O_DSYNC` files, which is how dqlite's libraft makes its
  log durable) wait for a simulated flush. A flush covers every sync queued before it starts, as a
  device cache flush does; the trap adds about 40 µs per sync. io_uring is refused so that syncs
  can't bypass the filter. `-fsync-log` reports which kinds of sync each process makes. See
  [fsyncwrap.go](fsyncwrap.go). The results in `results/` use a 100 µs flush; a run with 1 ms
  flushes is in `results/fsync-1ms/`
  (`make matrix RUNS="fsync-1ms/matrix fsync-1ms/matrix-b fsync-1ms/matrix-c" MATRIX_ARGS="-fsync 1ms"`).
  Without `-fsync`, node data sits on tmpfs and a sync costs nothing.
- **Network.** `tc netem` adds 250 µs of one-way delay between nodes (`-delay`; the fault
  tests use 1 ms); `iptables` cuts links for
  partitions (including established connections) and counts the bytes each node sends.
- **Workload.** One closed-loop client per node (`-clients-per-node`) runs point reads and
  single-row updates on a 1,000-row table at 0, 5, 10, 50, 90 and 100% writes, 10 s per cell.
  Each client talks to its own node; PostgreSQL clients send writes to the primary and reads to
  their own standby.
- **PostgreSQL.** Three Patroni nodes with etcd and one synchronous standby; additional nodes are
  plain asynchronous read replicas.
- **LiteFS.** A Consul agent on every node (servers on the first three) holds the primary lease;
  `dqbench sqlserve` stands in for the application that opens the database on each node's FUSE
  mount. Clients read locally and send writes to the lease holder.
- **libSQL (sqld).** Node 0 is the primary, the rest replicate from it over gRPC and forward
  writes to it. sqld has no failover.
- **Bedrock.** Every node is a full replica; followers escalate writes to the leader, which
  commits without waiting for followers.
- **etcd.** Not SQL: [`sys_etcd.go`](sys_etcd.go) maps the workload's statements to keys. Writes are single-key
  puts, reads are linearizable (etcd's default).
- **Fault tests** (5 nodes; PostgreSQL on its 3 Patroni nodes): concurrent writes, leader
  `kill -9`, partition with the leader in the minority, an isolated server and an isolated
  client. After each heal the harness checks for lost acknowledged writes, phantom rows, counter
  drift and replicas that differ, and records stale reads and write outages.

Results land in [`results/`](results/) (JSON, plus logs that are not tracked); `make report` runs
[`tools/report.py`](tools/report.py) and [`tools/charts.py`](tools/charts.py) to turn them into [`article/tables.md`](article/tables.md) and the SVG figures. Narrow a run with, for example:

    make matrix MATRIX_ARGS="-systems proto-bcast-lease -sizes 5,20 -writes 0.05 -diag" RUNS=matrix

(`-diag` prints per-node lease, lock and fsync timings for the prototype.)

## Layout

| path | what |
|---|---|
| [`proto/`](proto/) | the replica: Raft, broadcast commit, lease reads, state machine |
| [`proto/wire/`](proto/wire/) | peer message schema ([`msg.proto`](proto/wire/msg.proto)) and its generated protobuf/vtprotobuf code; `make proto` regenerates it |
| [`sqlite/`](sqlite/) | minimal cgo binding to the system libsqlite3 |
| [`godqlite/`](godqlite/) | trimmed copy of canonical/go-dqlite v1.21.0 (Apache-2.0, see [`godqlite/LICENSE`](godqlite/LICENSE)) |
| [`tla/`](tla/) | TLA+ models and TLC configurations |
| `*.go` (root) | the `dqbench` harness: node launchers, network simulation, matrix, fault tests |
| [`tools/`](tools/) | report tables and charts (Python, standard library only) |
| [`results/`](results/) | benchmark and fault-test results |
| [`article/`](article/) | the write-up ([`distributed-sqlite.md`](article/distributed-sqlite.md)), with [`tables.md`](article/tables.md) and the figures generated from [`results/`](results/) |

Note: go-dqlite's `init()` switches SQLite to single-thread mode for the whole process; `main()`
switches back to multi-thread mode for every subcommand except `dqnode`.

## License

Public domain ([the Unlicense](LICENSE)), except [`godqlite/`](godqlite/), a copy of go-dqlite under
its own Apache License 2.0.
