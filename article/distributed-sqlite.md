---
title: Comparing Replicated SQLite
author: Noel Burton-Krahn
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
writes and 90% reads, 250 µs one-way delay between nodes and a 100 µs disk flush.

![Read and write latency, failover time and network overhead on 10 nodes at 10% writes](fig-summary.svg)

GitHub: [sqlite_bkrepl](https://github.com/noelbk/sqlite_bkrepl)<br/>
Posted: [Comparing Replicated SQLite](https://burton-krahn.com/20261206-replicated-sqlite)

## Methodology

- **One host, shared CPUs.** Tested on a MacBook Air M4 (10 cores, 24 GB). Each node is its own
  process with its own loopback address, and every node and client runs in one Docker container
  that shares the host's 10 CPUs.
- **Network: 250 µs one-way delay.** That's a 0.5 ms round trip, about
  what you see between zones of one cloud region. `tc netem` adds the
  delay.  `iptables` cuts links for partitions and counts bytes. The fault tests ran with 1 ms
  of one-way delay and no simulated disk.
- **Disk: 100 µs per flush.** Node data sits on tmpfs, and each node runs under a small wrapper
  that uses seccomp to trap its sync calls (`fsync`, `fdatasync` and the like) and hold each one
  for a simulated 100 µs flush, about what a fast NVMe drive takes. Each node has its own
  simulated disk, and like a real drive one flush covers every sync that arrived before it
  started. Trapping a call adds about 40 µs. dqlite writes its log with Linux AIO to files opened
  with `O_DSYNC` and never calls fsync, so the wrapper delays those writes too.
- **Host CPU.** The harness records how busy the host's CPUs are during every run. At 10% writes
  it stays under 55% on 5 nodes and under 80% on 10, so those numbers measure the systems, not
  the host. On 20 nodes it reaches 71–96%, so 20-node numbers partly measure the host.
- **Workload.** One client per node runs point reads and single-row
  updates on a 1,000-row table. Each client waits for an answer before
  sending the next query.  Figures show 10% writes unless they say
  otherwise; the latency figure shows 5–90% writes, and
  [tables.md](tables.md) has every write mix from 0% to 100%.
- **Medians per client.** A client next to the leader gets answers faster and so sends many more
  queries; pooling every sample would let those few clients set the median. Each client counts
  equally instead.
- **Three runs.** Each combination of system, cluster size and write mix ran for 10 s, three
  times, and the figures show the median run.
- **Images.** etcd, Consul, LiteFS and libSQL run from their official Docker images; rqlite and
  Bedrock are built from pinned sources.

### Caveats

- **One machine.** A `kill -9` on one host is kinder than a real machine failure: the dead
  process's connections reset at once.
- **A model disk.** The simulated disk charges for each sync, but it has no write bandwidth
  limit, and every node's disk is equally fast.
- **Default settings and light load.** Every system ran with its defaults, and one client per
  node measures latency, not peak throughput. LiteFS ran behind a small HTTP front end of mine,
  and etcd's "SQL" is the harness's mapping onto keys.
- **sqlite_bkrepl is a prototype.** It has no snapshots, log compaction or membership changes
  yet, and adding them could reduce its performance.

## Evaluated systems

Replicated SQLite systems synchronize multiple instances, each with
its own local storage.  They must choose design trade-offs like:

1. What is synchronized?  SQL statements or the stored results on
   disk?  If SQL statements, how do you handle functions like
   `random()` and the current time, which give different results on
   different hosts?
2. How are reads and writes synchronized?  Serve reads from local
   storage, or always ask the leader?
3. How is leadership determined and failures handled?

### [sqlite_bkrepl](https://github.com/noelbk/sqlite_bkrepl) – a prototype

- **Replicates SQL statements**, using Raft to elect a single leader, with
  followers acknowledging writes straight to the node that received
  them.
- **Reads are local, under a leader lease.** Every node answers reads from its own SQLite as
  long as it has heard from the leader within the last two heartbeats (100 ms). Reads are fast
  on every node, at the cost of being slightly stale: at most about 100 ms, and 4 ms in
  practice on a healthy cluster. A node cut off from the leader stops serving reads when its
  lease runs out.
- **Writes wait for a majority.** The node that receives a write forwards it to the leader,
  which sends it to every follower, batching writes that arrive together. Each follower
  acknowledges straight to the receiving node rather than back through the leader, so a write
  commits in about 1.5 round trips instead of Raft's 2. An acknowledged write survives as long
  as a majority of nodes does.
- **Statements must be deterministic,** so the receiving node fixes `random()` and the leader
  fixes the time for each write, and followers verify a checksum. In exchange, a write costs
  only a few hundred bytes per follower, not whole pages. The commit path and the lease are model-checked in TLA+.

### Other systems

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


## Results

### Latency

![Median read latency (left) and write latency (right) per client for each system, in chunks for 1, 5, 10 and 20 nodes, at 5%, 10%, 50% and 90% writes](fig-latency.svg)

The numbers below are at 10% writes unless they say otherwise.

- **Local reads stay fast at every size:** sqlite_bkrepl 0.06–0.23 ms, PostgreSQL 0.06–0.16 ms,
  LiteFS 0.29–0.39 ms, Bedrock 0.15–0.53 ms. libSQL's local reads grow with the cluster, from
  0.56 ms on 5 nodes to 2.6 ms on 20.
- **Reads on the leader cost a round trip:** rqlite and dqlite take 0.6–1.1 ms. etcd takes
  1.4–4.1 ms, because a read that arrives while the leader is confirming its leadership waits for
  the next confirmation round.
- **On one node every system writes in 0.13–1 ms.** Replication adds at least one 0.5 ms round
  trip, the follower's disk flush and the work of replicating: on 5 nodes writes take 0.86 ms
  (Bedrock), then sqlite_bkrepl 1.5 ms, PostgreSQL 1.6 ms, etcd 1.7 ms, rqlite 2.2 ms, libSQL 2.8 ms,
  LiteFS 3.1 ms and dqlite 3.6 ms.
- **Write latency as the cluster grows to 20 nodes:**
  - PostgreSQL barely moves (1.6 to 2.4 ms). Its extra nodes are asynchronous replicas, so a write
    still waits for just one standby.
  - Bedrock grows to 2.6 ms, sqlite_bkrepl to 2.1 ms on 10 nodes and 3.8 ms on 20, etcd to
    3.8 ms and rqlite to 4.1 ms. Every sqlite_bkrepl node handles every write, and on 20 nodes
    the shared host's CPU is 90% busy.
  - libSQL grows to 14 ms and LiteFS to 17 ms.
  - dqlite's writes queue behind its single write lock: 9.6 ms on 10 nodes, 34 ms on 20.
    Clients on the leader's node retry a round trip sooner than everyone else and win most of
    the races for the lock.
- **More writes slow some systems down and leave others alone.** From 10% to 90% writes on 20
  nodes, dqlite goes from 34 to 54 ms, libSQL from 14 to 32 ms, Bedrock from 2.6 to 5.2 ms,
  sqlite_bkrepl from 3.8 to 5.7 ms and rqlite from 4.1 to 5.1 ms. PostgreSQL, etcd and LiteFS
  stay within about 1.3 ms of their 10% numbers.

### Fault handling

Each system ran on 5 nodes (PostgreSQL on its 3 Patroni nodes) with writers on every node,
through a leader crash (`kill -9`), a partition with the leader on the minority side, a follower
cut off from everything, and a client cut off from every node. After each test the harness
checked for lost acknowledged writes, phantom rows and replicas that differ. A read counts as
stale when it misses a write that was acknowledged before the read started. These tests ran with
1 ms of one-way delay between nodes and no simulated disk.

**Only Bedrock lost acknowledged writes.** The others differ in how long writes stop and in what
reads return.

- **sqlite_bkrepl** passed every check. Writes resumed about 0.6 s after a leader crash, and the
  majority elected a new leader 0.3 s after a partition. Lease reads were at most 4 ms stale, and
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

![Network bytes per read and per write at 5, 10 and 20 nodes](fig-bandwidth.svg)

Network overhead here is every byte sent between hosts for one read or one write, all nodes and
clients together. It grows with the cluster, since every follower has to receive each write.

**Replicating pages costs about 10× the bandwidth of replicating statements.** On 10 nodes, a
one-row update costs 38 KB in LiteFS, 39 KB in libSQL and 47 KB in dqlite, which ship whole 4 KB
pages to every follower. The statement-based systems (sqlite_bkrepl, rqlite, Bedrock), etcd and
PostgreSQL send 3.3–4.4 KB. sqlite_bkrepl costs 1.0–1.35× rqlite on 5–20 nodes. A write takes
about three messages per follower: the leader's append, the follower's acknowledgement to the
receiving node, and the commit index, which rides on the leader's next append. Under load the
leader packs many writes into each append, as rqlite's leader does. An earlier version, in which
the receiving node broadcast each write and its commit notice itself, sent four messages per
follower per write and cost 1.2–2.4× rqlite.

**Reads are nearly free unless they go to the leader.** Systems that read locally send under
100 bytes per read, mostly background traffic such as heartbeats. rqlite forwards reads to the
leader, at 180–530 bytes per read. etcd's linearizable reads cost the most: the leader confirms
its leadership with the followers for each batch of reads, so a read costs 1.5 KB on 5 nodes and
4.9 KB on 20. dqlite also sends every read to the leader, but its clients on the leader's own node
read without the network and make most of its reads, so its average is near zero.

## Related work

I couldn't find another benchmark that runs these systems on the same workload. Each project
publishes its own numbers or design notes, and they agree with the results here once you allow
for this setup's 0.5 ms round trip and 100 µs disk flush:

- **etcd's [performance guide](https://etcd.io/docs/v3.5/op-guide/performance/)** measured a
  3-member cluster on Google Cloud with SSDs: 1.6 ms per write and 0.7 ms per linearizable read
  for a single client (etcd 3.2). It puts the minimum write time at one network round trip plus
  one disk sync. Here, with a 0.5 ms round trip and a 100 µs flush, writes on 5 nodes took 1.7 ms.
- **rqlite's [performance guide](https://rqlite.io/docs/guides/performance/)** says writes are
  limited by fsync on a fast network and by the network on a slow one, and that a RAM-backed
  filesystem can be up to 100× faster. It syncs twice per write (an uncontended write on one
  node takes 0.4 ms here, against 0.25 ms for sqlite_bkrepl and dqlite), so a slow disk costs it
  more than the others.
- **The [LiteFS FAQ](https://fly.io/docs/litefs/faq)** puts LiteFS's write limit at about 100
  transactions per second, because of FUSE. Here LiteFS reached 360–610 writes per second at
  100% writes.
- **PostgreSQL's synchronous replication** costs about one extra round trip per commit, in
  [EDB's measurements](https://enterprisedb.com/blog/the-varying-cost-synchronous-replication)
  and in a [PGConf.DE 2025 talk by a Patroni maintainer](https://www.postgresql.eu/events/pgconfde2025/sessions/session/6559/slides/663/Myths%20and%20Truths%20about%20Synchronous%20Replication%20in%20PostgreSQL.pdf).
  Here a write on 5 nodes took 1.6 ms: two round trips, one from the client to the primary and
  one from the primary to the synchronous standby, plus a flush on each.
- **An independent [Jepsen-style test of rqlite](https://github.com/wildarch/jepsen.rqlite/blob/main/doc/blog.md)**
  found it linearizable only with "strong" reads. That matches the stale reads seen here after a
  leader change with its default reads.
- **[A 2025 Aalto University thesis](https://aaltodoc.aalto.fi/server/api/core/bitstreams/e3df40d2-a6e3-4a6a-8341-d10837b2f834/content)**
  compares the designs of LiteFS, libSQL, rqlite and others for edge computing, without
  measuring performance. [Gcore](https://gcore.com/blog/comparing-litestream-rqlite-dqlite/)
  compares Litestream, rqlite and dqlite the same way.
- **[mvSQLite's benchmark](https://su3.io/posts/mvsqlite-bench-20220930)** compares mvSQLite on
  FoundationDB with rqlite using YCSB. It's the closest published head-to-head, but it covers
  neither the other systems nor failures.

## Conclusions

- **Local reads are much faster, but can be stale.** Systems that answer reads from the local
  copy (sqlite_bkrepl, PostgreSQL, Bedrock, LiteFS) mostly read in under a millisecond. Systems
  that send reads to the leader (rqlite, dqlite) pay a network round trip, and etcd's
  linearizable reads take 1.4–4 ms. A local read can miss writes the leader has already
  committed: by at most the lease in sqlite_bkrepl, and with no limit in the others.
- **Then again, any read can be stale.** A write can always land after a read runs but before
  the client acts on the answer. Reading from the leader shortens that window, but it does not
  close it. Read-then-update is a race unless both happen in one transaction or one statement,
  so updates should do their own reading, as in `UPDATE ... SET v = v + 1` or
  `UPDATE ... SET v = 6 WHERE v = 5`.
- **Every replicated write costs at least a network round trip and a flush.** A write goes from
  0.1–1 ms on one node to 0.9–3.6 ms on five. A slower disk adds its sync time on top, often
  twice, since the leader and a follower each sync. Bedrock is fastest because it waits for
  neither a follower nor the disk; not waiting for a follower is also why it was the only system
  to lose acknowledged writes.
- **Failover time ranges from a fraction of a second to never.** After a leader crash, Bedrock
  took over in 0.1 s but lost writes, and it took 30 s in a partition. sqlite_bkrepl recovered in
  0.3–0.6 s, rqlite in 1.4–2.3 s, etcd in 1.9–4 s and dqlite in 5.6–9 s. PostgreSQL with Patroni
  and LiteFS took 16–26 s, LiteFS didn't fail over in a partition, and libSQL has no failover at
  all.
- **Replicating SQL statements sends about a tenth of the bytes of replicating pages, but every
  replica must get the same result.** dqlite, LiteFS and libSQL ship whole 4 KB pages for a
  one-row update. Statement replication has to handle values that differ from node to node,
  such as `current_timestamp`, `random()` and `last_insert_rowid()`: the system has to pin
  them for every replica, or the application has to avoid them.
- **sqlite_bkrepl is incomplete.** Its writes slow down as the cluster grows, from 1.5 ms on 5
  nodes to 3.8 ms on 20, and the snapshots, log compaction and membership changes it still lacks
  could cost it performance.

## Changes since first publication

- **Fixed a sqlite_bkrepl bug.** An earlier version of this article had sqlite_bkrepl writing in
  12 ms on 20 nodes. On every send, the leader rescanned its 5,000 most recent checksums once per
  follower, which held its lock for a whole core on 20 nodes.
- **Changed sqlite_bkrepl's write path.** The receiving node used to broadcast each write and its
  commit notice to every node itself. It now forwards the write to the leader, which batches
  writes to the followers. That took 20-node writes from 4.9 to 3.8 ms and cut bytes per write
  from 1.2–2.4× rqlite's to 1.0–1.35×.
