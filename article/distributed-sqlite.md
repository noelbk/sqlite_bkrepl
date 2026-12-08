---
title: Comparing Replicated SQLite
date: 2026-12-06
tags: [sqlite, raft, distributed-systems, databases, benchmarks]
description: "Comparison of distributed SQLite systems, including etcd, PostgreSQL, and my own sqlite_bkrepl: latency, behaviour under failures, and network overhead."
---

## Introduction

There are several systems that replicate [SQLite](https://www.sqlite.org/)
across machines.  Each makes different trade-offs.
I was curious how they were implemented and how they compared to each
other.  I wrote my own prototype,
[sqlite_bkrepl](https://github.com/noelbk/sqlite_bkrepl), and compared
it to other replicated SQLite systems, PostgreSQL, and etcd.  I tested
latency (speed) of reads and writes, how they handled faults, and
network overhead.

Complete [results are below](#results), but here's a summary at 10 nodes, 10%
writes and 90% reads, 1 ms one-way delay between nodes.

![Read and write latency, failover time and replication overhead on 10 nodes at 10% writes](fig-summary.svg)

GitHub: [sqlite_bkrepl](https://github.com/noelbk/sqlite_bkrepl)<br/>
Posted: [Comparing Replicated SQLite](https://burton-krahn.com/20261206-replicated-sqlite)

## The Contenders

These replicated SQLite systems synchronize multiple instances each
with their own local storage.  They must choose:

1. How are reads and writes synchronized?  Serve reads from local
   storage, or always ask the leader?
2. What is synchronized?  SQL statements or the stored results on
   disk?  If SQL statements, how do you handle functions like
   `random()` and the current time, which give different results on
   different hosts?
3. How is leadership determined and failures handled?

- **[sqlite_bkrepl](https://github.com/noelbk/sqlite_bkrepl)** (my own prototype) replicates SQL
  statements, using Raft to elect a single leader, and broadcasting updates.
  - **Reads are local, under a leader lease.** Every node answers reads from its own SQLite as
    long as it has heard from the leader within the last two heartbeats (100 ms). Reads are fast
    on every node, at the cost of being slightly stale: at most about 100 ms, and 3 ms in
    practice on a healthy cluster. A node cut off from the leader stops serving reads when its
    lease runs out.
  - **Writes wait for a majority.** The node that receives a write broadcasts it to every node,
    so a write commits in about 1.5 round trips instead of Raft's 2. An acknowledged write
    survives as long as a majority of nodes does.
  - **Statements must be deterministic,** so the receiving node fixes `random()` and the time
    for each write, and followers verify a checksum. In exchange, replication costs a few hundred
    bytes per write. The commit path and the lease are model-checked in TLA+.
- **[rqlite](https://github.com/rqlite/rqlite)** replicates SQL statements over Raft
  (hashicorp/raft), with an HTTP API. By default reads go to the leader, which checks that it
  still believes it is leader before answering, so every read from another node costs a round
  trip. A deposed leader can serve a few stale reads before it notices. (rqlite can read locally
  if you ask for no consistency, but then nothing limits how stale a read is.)
- **[dqlite](https://github.com/canonical/dqlite)** (Canonical) replicates SQLite's WAL pages
  over Raft and runs every query on the leader, with one write transaction at a time. Reads see
  every write committed before they run, but remote reads pay a round trip, concurrent writers
  queue for the lock, and shipping pages costs bandwidth.
- **[LiteFS](https://github.com/superfly/litefs)** (Fly.io) is a FUSE file system under SQLite.
  The primary holds a lease in Consul, commits locally and streams changed pages to replicas
  afterwards. Reads are local and a few milliseconds stale, writes don't wait for replicas, and
  failover waits for the lease to expire.
- **[libSQL](https://github.com/tursodatabase/libsql)** (Turso's SQLite fork, run as the `sqld`
  server) has a primary fixed in configuration; replicas pull WAL frames from it and forward
  writes to it. Reads are local and slightly stale. There is no failover: if the primary dies,
  writes stop.
- **[Bedrock](https://github.com/Expensify/Bedrock)** (Expensify) elects a leader with Paxos and
  replicates statements. The leader commits locally and acknowledges the write before any
  follower has it. Writes are fast, reads are local and slightly stale, and a leader crash can
  lose acknowledged writes, as Bedrock's documentation says.
- **[PostgreSQL](https://github.com/postgres/postgres) with
  [Patroni](https://github.com/patroni/patroni)** is the non-SQLite baseline: a primary, one
  synchronous standby and a failover manager (Patroni, using etcd), plus asynchronous read
  replicas on the other nodes. Reads are local with no limit on staleness, and failover waits for
  Patroni's leader key to expire.
- **[etcd](https://github.com/etcd-io/etcd)** is not SQL. It is a widely used Raft
  implementation, included as a reference: writes wait for a majority, and every read is
  linearizable, which means the leader confirms it is still leader before answering.
- **[Litestream](https://github.com/benbjohnson/litestream)** is left out of the measurements.
  It streams SQLite's WAL to object storage as a backup, with no replicas serving traffic and no
  failover.

## Methodology

- **One host, virtual nodes.** Tested on my MacBook Air M4: 10 cores,
  24 GB.  Every node is its own process with its own loopback address,
  in one Docker container with 10 CPUs. `tc netem` adds 1 ms of
  one-way delay between nodes, `iptables` cuts links for partitions
  and counts bytes, and node data sits on tmpfs so one node's fsync
  can't stall another's.
- **Workload.** Two clients per node run point reads and single-row updates on a 1,000-row
  table, each talking to its own node. Each client waits for an answer before sending the next
  query. The latency figure shows 5–90% writes and the others 10%; [tables.md](tables.md) has
  0–100%.
- **Medians per client.** A client next to the leader gets answers faster and so sends many more
  queries; pooling every sample would let those few clients set the median. Each client counts
  equally instead.
- **Three runs.** Each cell ran for 10 s, three times, and the figures show the median run.
- **Images.** etcd, Consul, LiteFS and libSQL run from their official Docker images; rqlite and
  Bedrock are built from pinned sources.

### Caveats

- **One machine.** At 20 nodes with mostly reads, the host's CPU is 82–96% busy, so those numbers
  partly measure the host. A `kill -9` on one host is also kinder than a real machine failure:
  the dead process's connections reset at once.
- **Default settings and light load.** Every system ran with its defaults, and two clients per
  node measures latency, not peak throughput. LiteFS ran behind a small HTTP front end of mine,
  and etcd's "SQL" is the harness's mapping onto keys.
- **sqlite_bkrepl is a prototype.** It has no snapshots, log compaction or membership changes
  yet, and adding them could reduce its performance.

## Results

### Latency

![Median read latency (left) and write latency (right) per client for each system, in chunks for 1, 5, 10 and 20 nodes, at 5%, 10%, 50% and 90% writes](fig-latency.svg)

The numbers below are at 10% writes unless they say otherwise.

- **Local reads stay fast at every size:** sqlite_bkrepl 0.08–0.16 ms, PostgreSQL 0.05–0.16 ms,
  LiteFS 0.3–0.4 ms, Bedrock 0.2–0.9 ms. libSQL's local reads grow with the cluster, from
  0.8 ms on 5 nodes to 5.6 ms on 20.
- **Reads on the leader cost a round trip:** rqlite and dqlite take 2.1–3 ms. etcd takes about
  10 ms, because a read that arrives while the leader is confirming its leadership waits for the
  next confirmation round.
- **On one node every system writes in about 0.1–0.4 ms.** Replication adds at least one 2 ms
  round trip: on 5 nodes writes take 2.5 ms (Bedrock) to 5.8 ms (libSQL), dqlite aside, and
  sqlite_bkrepl's 3.7 ms is the fastest of the systems that wait for a replica.
- **Write latency as the cluster grows:**
  - PostgreSQL and etcd barely move (4.2–5.8 ms). PostgreSQL's extra nodes are asynchronous
    replicas, so a write still waits for just one standby.
  - rqlite grows slowly (4.5 to 6.6 ms), Bedrock to 7 ms.
  - sqlite_bkrepl grows to 6.3 ms on 10 nodes and 15 ms on 20, probably from the cost of
    broadcast itself: every node handles every write from every other node, all on one shared
    host.
  - libSQL grows to 18 ms and LiteFS to 59 ms.
  - dqlite's writes queue behind its single write lock: 25 ms on 5 nodes, 180 ms on 20. Clients
    on the leader's node retry 2 ms sooner than everyone else and win most of the races for the
    lock.
- **More writes slow some systems down and leave others alone.** From 10% to 90% writes, dqlite
  goes from 56 to 84 ms on 10 nodes, libSQL from 18 to 53 ms on 20, and Bedrock from 7 to 13 ms
  on 20. sqlite_bkrepl, PostgreSQL and etcd stay within 2 ms of their 10% numbers, and LiteFS
  writes get slightly faster.

### Failures

Each system ran on 5 nodes (PostgreSQL on its 3 Patroni nodes) with writers on every node,
through a leader crash (`kill -9`), a partition with the leader on the minority side, a follower
cut off from everything, and a client cut off from every node. After each test the harness
checked for lost acknowledged writes, phantom rows and replicas that differ. A read counts as
stale when it misses a write that was acknowledged before the read started.

**Only Bedrock lost acknowledged writes.** The others differ in how long writes stop and in what
reads return.

- **sqlite_bkrepl** passed every check. Writes resumed about 0.6 s after a leader crash, and the
  majority elected a new leader 0.5 s after a partition. Lease reads were at most 3 ms stale, and
  a node cut off from the leader stopped serving reads within the lease.
- **etcd** passed every check: 4 s to recover from a crash, 1.9 s from a partition, and no stale
  reads.
- **rqlite** recovered in 1.4–2.3 s. A deposed leader served a few stale reads before stepping
  down, and an isolated follower refused reads.
- **dqlite** returned no stale reads, since every query runs on the leader. It took 5.6 s to
  recover from a crash and 9 s from a partition.
- **PostgreSQL with Patroni** took 20–26 s to fail over, because Patroni's leader key has a
  minimum TTL of 20 s. Cutting off the synchronous standby stalled every write, even with the
  other two nodes healthy (Patroni 4's quorum mode fixes this). A cut-off standby kept serving
  reads from data frozen at the cut, for as long as the partition lasted.
- **LiteFS** lost nothing, but its failover follows the Consul lease. After a crash, writes
  stopped for 16.5 s until the lease expired. In the partition, the cut-off primary kept
  accepting writes for about 20 s, and then no node took over before the test gave up at 60 s:
  the other nodes still pointed at the old primary. Cut-off replicas kept serving stale reads.
- **libSQL** has no failover: after the primary crashed, writes stopped until it was restarted.
  In the partition, the primary on the minority side kept accepting writes while the majority
  could not write at all. Nothing was lost, since there is only ever one primary.
- **Bedrock** took over in 0.1 s after a crash, but **lost three acknowledged writes**, and the
  crashed leader could not rejoin: on restart it found its history had diverged ("forked from
  over half the cluster") and exited. In the partition the majority took 30 s to elect a new
  leader, while the cut-off leader kept acknowledging writes. A follower cut off for 4 s fell
  12,500 commits behind and refused connections for over a minute while it caught up.

### Network overhead

![Node-to-node bytes per write at 5, 10 and 20 nodes](fig-bandwidth.svg)

**Replicating pages costs about 10× the bandwidth of replicating statements.** dqlite, LiteFS and
libSQL ship whole 4 KB pages to every replica, even for a one-row update: LiteFS and libSQL about
4 KB per replica per write, dqlite more (185 KB per write on 20 nodes). The statement-based
systems (sqlite_bkrepl, rqlite, Bedrock), etcd and PostgreSQL send a few hundred bytes per
replica. sqlite_bkrepl's broadcast commit costs 1.5–2× rqlite, because the receiving node sends
the write and the commit notice to every node.

## Conclusions

- **Local reads are much faster, but can be stale.** Systems that answer reads from the local
  copy (sqlite_bkrepl, PostgreSQL, Bedrock, LiteFS) mostly read in under a millisecond. Systems
  that send reads to the leader (rqlite, dqlite) pay a network round trip, and etcd's
  linearizable reads take about 10 ms. A local read can miss writes the leader has already
  committed: by at most the lease in sqlite_bkrepl, and with no limit in the others.
- **Then again, any read can be stale.** A write can always land after a read runs but before
  the client acts on the answer. Reading from the leader shortens that window, but it does not
  close it. Read-then-update is a race unless both happen in one transaction or one statement,
  so updates should do their own reading, as in `UPDATE ... SET v = v + 1` or
  `UPDATE ... SET v = 6 WHERE v = 5`.
- **Every replicated write costs at least a network round trip.** A write goes from about 0.1 ms
  on one node to 2.5–6 ms on five (dqlite: 25 ms). Bedrock is fastest because it doesn't wait
  for any follower, which is also why it was the only system to lose acknowledged writes.
- **Failover time ranges from a fraction of a second to never.** After a leader crash, Bedrock
  took over in 0.1 s but lost writes, and it took 30 s in a partition. sqlite_bkrepl recovered in
  0.5–0.6 s, rqlite in 1.4–2.3 s, etcd in 1.9–4 s and dqlite in 5.6–9 s. PostgreSQL with Patroni
  and LiteFS took 16–26 s, LiteFS didn't fail over in a partition, and libSQL has no failover at
  all.
- **Replicating SQL statements sends about a tenth of the bytes of replicating pages, but every
  replica must get the same result.** dqlite, LiteFS and libSQL ship whole 4 KB pages for a
  one-row update. Statement replication has to handle values that differ from node to node,
  such as `current_timestamp`, `random()` and `last_insert_rowid()`: the system has to pin
  them for every replica, or the application has to avoid them.
- **sqlite_bkrepl is incomplete.** Its writes slow down as the cluster grows, from 3.7 ms on 5
  nodes to 15 ms on 20, and the snapshots, log compaction and membership changes it still lacks
  could cost it performance.
