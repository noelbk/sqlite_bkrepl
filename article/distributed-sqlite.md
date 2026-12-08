---
title: "Replicated SQLite: sqlite_bkrepl vs rqlite, dqlite, LiteFS, libSQL, Bedrock, etcd and PostgreSQL"
date: 2026-12-06
tags: [sqlite, raft, distributed-systems, databases, benchmarks]
description: "A prototype that replicates SQLite over its own Raft, measured against rqlite, dqlite, LiteFS, libSQL, Bedrock, etcd and PostgreSQL with Patroni: throughput from 5 to 20 nodes, replication bandwidth, and what happens under partitions."
draft: true
---

**sqlite_bkrepl** is my prototype: SQLite replicated by its own Raft, with local reads under a leader
lease. I measured it against the other replicated SQLite systems,
[rqlite](https://rqlite.io), [dqlite](https://dqlite.io), [LiteFS](https://fly.io/docs/litefs/),
[libSQL](https://github.com/tursodatabase/libsql) (its `sqld` server) and
[Bedrock](https://bedrockdb.com), and against two references outside SQLite: PostgreSQL with
[Patroni](https://patroni.readthedocs.io), and [etcd](https://etcd.io) as a mature Raft. The
measurements answer three questions:

- How fast is each system at 0–100% writes on 5–20 nodes, and on a single node without replication?
- How many bytes does replication put on the network per write?
- Does any system lose data or serve stale reads under failures?

([Litestream](https://gcore.com/learning/comparing-litestream-rqlite-dqlite) is left out: it is a
backup stream with no replicas serving traffic and no failover.)

**TL;DR.**

- **PostgreSQL is fastest** at most sizes and write mixes. sqlite_bkrepl matches it on pure reads
  up to 10 nodes.
- **sqlite_bkrepl leads the SQLite systems at 5% writes:** 2–3× rqlite, and ahead of Bedrock at
  every size. From 10% writes up, Bedrock is ahead.
- **Bedrock is fastest on write-heavy work at 5 nodes** (8.6k ops/s at 100% writes, 3×
  sqlite_bkrepl), because its leader acknowledges a write without waiting for any follower. That
  is also why it was the only system to lose acknowledged writes.
- **Replication costs writes, not reads:** a write goes from about 0.1 ms on one node to 2.5–6 ms
  on five (dqlite: 24 ms). Local reads stay under 1 ms at the median on five nodes.
- **dqlite, LiteFS and libSQL ship whole 4 KB pages** for a one-row update, about 10× the bytes of
  the statement-based systems.
- **Data loss:** only Bedrock lost acknowledged writes (3, after a leader crash), and its crashed
  leader could not rejoin.
- **Failover:** sqlite_bkrepl fails over in about 0.6 s; PostgreSQL + Patroni and LiteFS take
  16–26 s; libSQL has no failover, and LiteFS didn't fail over at all in a partition.

**At a glance, on 10 nodes at 10% writes** (failover from the 5-node fault tests; the other sizes
and mixes are in [tables.md](tables.md)):

![Read and write latency, failover time and replication overhead on 10 nodes at 10% writes](fig-summary.svg)

## The contenders

| | replicates | reads served by | write path |
|---|---|---|---|
| **PostgreSQL + Patroni** | WAL records | local hot standby; nothing limits how stale | primary + 1 synchronous standby |
| **sqlite_bkrepl** | SQL statements | local node, under a 100 ms leader lease | Raft (own, Go); receiver broadcasts the write |
| **rqlite** | SQL statements | the leader (`weak`, the default read level) | Raft (hashicorp/raft) via HTTP |
| **dqlite** | SQLite WAL pages | the leader only | Raft (C); one write transaction at a time |
| **LiteFS** | changed SQLite pages (LTX files) | local replica, asynchronous | the primary holding a Consul lease commits locally; replicas stream afterwards |
| **libSQL (sqld)** | SQLite WAL frames | local replica, asynchronous | a fixed primary commits locally; replicas pull afterwards |
| **Bedrock** | SQL statements | local node, asynchronous | the highest-priority node leads; it commits locally and streams to followers without waiting |
| **etcd** | key-value operations (not SQL) | the leader confirms each read (linearizable) | Raft (Go), majority |

- **PostgreSQL** always has exactly three Patroni nodes (primary plus two failover candidates,
  with etcd). Every additional node is an asynchronous read replica of the current primary:
  PostgreSQL scales by adding replicas, not voters.
- **sqlite_bkrepl** makes writes deterministic with a receiver-chosen random seed and timestamp,
  and followers verify a per-write checksum. Log writes and applying SQL run off the main lock,
  so a slow fsync never delays heartbeats or reads, and acknowledgements only claim entries
  already on disk. The commit path (including crashes and asynchronous log writes) and the read
  lease are model-checked in TLA+. Snapshots and membership changes are not built yet.
- **LiteFS** is a FUSE file system that replicates the SQLite file underneath an application.
  Consul (servers on three nodes) holds the primary's lease, and every node is a candidate.
- **libSQL's `sqld`** has no election: the primary is set in configuration, and the other nodes
  replicate from it and forward writes to it.
- **Bedrock** elects its leader with Paxos and is what Expensify runs in production.
- **etcd** is not SQL. It is the reference for a mature Raft: the harness maps the workload to
  gets, puts and a compare-and-swap counter, and reads use etcd's default, linearizable reads.

## Method

All systems run on one host: a Docker container with 10 CPUs. Each node has its own loopback
address and OS user.

- **Images:** etcd, Consul, LiteFS and libSQL run from their official Docker images (etcd 3.6.6,
  Consul 1.21.5, LiteFS 0.5.11, sqld 0.24.33). Bedrock has no official image, so it is built
  from a pinned commit.
- **Network:** `tc netem` adds 1 ms of one-way delay between nodes; `iptables` cuts links for
  partitions, including established connections.
- **Storage:** node data is on a RAM-backed tmpfs, so each node behaves as if it had its own
  disk. On a shared virtual disk, one node's fsync stalled every other node's for up to a
  second, which measured the host's disk rather than the systems.
- **Workload:** two closed-loop clients per node run point reads and single-row updates on a
  1,000-row table, at 0, 5, 10, 50, 90 and 100% writes. Each client sends its queries to its own
  node. Two per node keeps the host from saturating, except at 20 nodes and 0–5% writes, where
  host CPU reaches 82–96% for sqlite_bkrepl, PostgreSQL, Bedrock and libSQL (90% for LiteFS on
  pure reads); those cells partly measure the host.
- **1 node:** each system also ran as a single node with one client: how fast it reads and
  writes without replication.
- **Adapters:** LiteFS needs an application on every node, so each node runs a small HTTP server
  that reads its local copy and sends writes to the primary. Bedrock refuses non-deterministic
  SQL such as `random()`, so its client picks the random value.
- **Latency percentiles weigh every client equally.** A closed-loop client sends its next query
  as soon as the last one returns, so clients with fast queries make many more of them. Pooled,
  the clients on the leader's own node would supply most of the samples for systems that read
  on the leader, and drag the median down to their local latency. Instead each sample counts
  1/(that client's sample count), so a percentile is what a typical client sees. On 10 nodes at
  10% writes this moves dqlite's median read from 0.06 ms (pooled) to 2.2 ms, and its median
  write from 21 to 56 ms. [tables.md](tables.md) also lists the pooled medians, and an idle
  latency: one client on a non-leader node with nothing else running.
- **Runs:** each cell is measured for 10 s. The whole matrix ran three times, and the charts show
  the median. The charts use log scales, because the values span two to four orders of
  magnitude; [tables.md](tables.md) has the exact numbers, with min–max ranges.

## Throughput

![Operations per second, grouped by cluster size, then system, then write mix](fig-throughput.svg)

With two clients per node no system is saturated. Each client waits for its answer before
sending the next query, so throughput is roughly the number of clients divided by the average
latency. That is why PostgreSQL gets faster as nodes are added: more clients, and its latency
barely changes. Its reads are local, and each write waits for one synchronous standby rather than
a majority.

- **1 node:** at 5% writes sqlite_bkrepl does 23k ops/s (0.04 ms reads, 0.10 ms writes), about
  the same as PostgreSQL (24k) and dqlite (25k). rqlite does 13k, paying for HTTP on every query.
  Bedrock does 10k, etcd 6.7k, LiteFS 6.2k (FUSE plus the HTTP front end) and libSQL 3.4k.
- **Reads only:** sqlite_bkrepl and PostgreSQL both read locally and scale with the number of
  clients: 109k vs 114k ops/s at 5 nodes, 192k vs 187k at 10. At 20 nodes the host runs out of
  CPU (171k vs 235k). rqlite stays at 21–23k at every size, because its reads go to the leader.
- **Read-heavy:** at 5% writes sqlite_bkrepl leads the SQLite systems, because its reads never
  leave the node: 36k ops/s at 5 nodes against Bedrock's 33k and rqlite's 12k; 29k against 26k
  and 15k at 20 nodes. At 10% writes its slower writes start to tell, and Bedrock passes it.
- **Write-heavy:** Bedrock leads at 5 nodes (8.6k ops/s at 100% writes, against 2.7k for
  sqlite_bkrepl and 2.6k for PostgreSQL), because a write costs one hop to the leader and back.
  At 10 nodes it is level with PostgreSQL, and at 20 it falls to 2.8k with the host's CPU at 94%.
  sqlite_bkrepl is ahead of rqlite at 5 nodes (2.7k vs 2.0k at 100% writes), but rqlite is ahead
  by 1.1–1.4× at 10 nodes and 1.9–2.5× at 20, because sqlite_bkrepl's write latency grows with
  cluster size.
- **LiteFS and libSQL** read locally, but manage only 13–74k ops/s on pure reads: every query
  crosses HTTP (and, for LiteFS, FUSE). At 100% writes they do 0.6–1.3k ops/s, ahead only of
  dqlite.
- **etcd** gets faster as the write fraction rises (1.2k ops/s at 0% writes on 5 nodes, 2.5k at
  100%), because its reads are slower than its writes.
- **dqlite** stays 5–10× below sqlite_bkrepl once writes are in the mix: every query goes to the
  leader, and writers queue behind a single write lock.

## Latency

![Read and write latency at 5% writes, grouped by cluster size and system](fig-latency.svg)

- **Reads:** local reads (sqlite_bkrepl, PostgreSQL standbys, Bedrock, LiteFS) have a median
  under 1 ms at every size. At 20 nodes, with the host near full CPU, the p99 rises to 1.4 ms for
  PostgreSQL and 10 ms for sqlite_bkrepl. libSQL's local reads are slower and grow with the
  cluster, from 0.8 ms at 5 nodes to 4.4 ms at 20. Reads that go to the leader (rqlite, dqlite) take
  2.1–2.8 ms, one round trip. etcd's take about 10 ms, twice its writes: each linearizable read
  waits for the leader to confirm its leadership with a heartbeat round, and a read that arrives
  during one waits for the next.
- **Writes:** on one node every system writes in about 0.1 ms. On five nodes the median is
  2.5 ms (Bedrock) to 5.7 ms (libSQL): at least one 2 ms round trip, plus queueing. Bedrock is
  still lowest at 10 nodes (3.1 ms), because it doesn't wait for followers; at 20 (5.7 ms) it is
  behind PostgreSQL (4.8 ms).
- **sqlite_bkrepl's writes** have the lowest median and p99 of the systems that wait for a replica
  on 5 nodes (3.7 ms, p99 4.4 ms; PostgreSQL 4.2 ms, rqlite 4.5 ms), but grow with cluster size:
  6.0 ms at 10 nodes and 18 ms at 20 (p99 44 ms), against 6.0 ms for rqlite and 4.8 ms for
  PostgreSQL, whose extra nodes are asynchronous. The leader still sends one append message per
  write to every follower; batching them is the obvious next fix.
- **dqlite's writes** wait in line. It runs one write transaction at a time and turns the rest
  away with "database is locked", and the client retries. Clients on the leader's node retry
  2 ms sooner than everyone else and win most of the races, so a typical client's median write
  is 24 ms at 5 nodes, 45 ms at 10 and 136 ms at 20, with p99 0.25–1.05 s. With no one to race,
  a write takes 5–6 ms.
- **The others:** etcd's writes stay at 4.9–5.6 ms at every size, and libSQL's go from 5.7 to
  12 ms. LiteFS's median goes from 4.1 ms at 5 nodes to 61 ms at 20, and its tail is the longest
  after dqlite's: p99 60 ms at 5 nodes and 0.7 s at 20.
- **No refused reads:** no system returned an error on a healthy cluster. (An earlier run had
  sqlite_bkrepl followers refusing up to 0.3% of reads; fsync stalls on the shared disk were
  holding up lease heartbeats. Per-node storage and moving log writes off the main lock fixed it.)

## Replication bandwidth

![Node-to-node bytes per write, grouped by cluster size](fig-bandwidth.svg)

**The systems that replicate pages use about 10× the bandwidth.** dqlite, LiteFS and libSQL ship
whole 4 KB pages to every replica, even for a one-row update. LiteFS and libSQL send about 4 KB
per replica per write (17–18 KB at 5 nodes, 78–83 KB at 20). dqlite is worst: 21 KB per write at
5 nodes and 185 KB at 20, growing faster than the cluster; at 1,000 writes/s on 20 nodes that is
185 MB/s.

The others (the statement-based sqlite_bkrepl, rqlite and Bedrock, plus etcd and PostgreSQL)
send a few hundred bytes per replica per write: 1.5–12 KB in total. sqlite_bkrepl's broadcast
commit costs 2–3× rqlite: the receiving node sends the statement to every node, acknowledgements
go to both the leader and the receiver, and the receiver tells every node when the write commits.
That is still harmless on a LAN.

Bytes come from `iptables` byte counters, fitted against the write fraction, so they don't depend
on how fast each system runs.

## Failure modes

Each system was tested on 5 nodes (PostgreSQL on its 3 Patroni nodes), with writers on every
node, through four scenarios: a leader crash (`kill -9`), a partition with the leader in the
minority, one follower cut off from everything, and an application host cut off from every node.
After each heal, the harness checks for lost acknowledged writes, phantom rows, counter drift,
and replicas that differ.

**Only Bedrock lost acknowledged writes or left a replica behind.** For the others, the
differences are in how long writes stop and in what reads return:

![Write outage after a leader crash, and time to elect after a partition](fig-failover.svg)

- **sqlite_bkrepl** passed every check. It fails over in about 0.6 s after a crash and elects in
  0.5 s after a partition. On a healthy cluster lease reads were at most 3 ms stale, and a node
  cut off from the leader stopped serving reads within the lease.
- **etcd** passed every check: 4 s to fail over after a crash, 1.9 s after a partition, and its
  reads were never stale.
- **rqlite** fails over in 1.4–2.3 s. A deposed leader served a few stale reads before stepping
  down, and an isolated follower refused reads. After the isolated-client test the counter was
  one above the acknowledged count; most likely an increment from the previous test, whose
  outcome the client never learned, landed after the harness read the starting value. No
  acknowledged write was lost and the replicas matched.
- **dqlite** is never stale, because every query runs on the leader. Failover took 5.6 s, and a
  partition 9 s to resolve.
- **PostgreSQL + Patroni:**
  - **Slow failover:** Patroni's leader key has a minimum TTL of 20 s, so failover takes 20–26 s.
  - **Isolating the synchronous standby stalled every write,** even though the other two nodes
    were healthy. Patroni 3.2 waits on one named standby; Patroni 4's quorum mode fixes this.
  - **Stale standby reads:** a standby cut off from the primary kept answering reads from data
    frozen at the cut, for the whole partition. Nothing in PostgreSQL or Patroni stops it, and a
    failover doesn't either: Patroni moves the primary, not the clients reading a standby.
- **LiteFS** lost no acknowledged write, but its failover depends on the Consul lease:
  - **Crash:** writes stopped for 16.5 s, until the dead primary's 10 s Consul session expired
    (Consul allows up to twice the TTL) and another node took the lease.
  - **Partition:** the cut-off primary kept acknowledging writes until its session expired,
    about 20 s after the cut. Then nobody took over: when the test gave up at 60 s, the majority
    side still pointed at the old primary, apparently because their replication streams to it
    never errored. A partition drops packets silently; a crashed process's connections reset.
  - **Stale reads:** replicas lag the primary by a few milliseconds on a healthy cluster, and a
    cut-off replica keeps serving reads from its frozen copy.
- **libSQL (sqld)** has no failover, by design: the primary is fixed in configuration. After a
  crash, writes stopped until the primary was restarted (70 s in the test). In a partition, a
  primary on the minority side keeps acknowledging writes while the majority side can't write at
  all; nothing is lost, because there is only ever one primary. Like LiteFS, its replicas are a
  few milliseconds behind and keep serving reads when cut off.
- **Bedrock** is fast while healthy, but the only system that lost data:
  - **Crash:** the next node took over in 0.1 s, but **three acknowledged writes were lost**:
    the leader acknowledges a write before any follower has it, as Bedrock's documentation says.
    (On one host, `kill -9` closes the dead node's connections at once, and Bedrock reacts to
    that; after a power loss its peers would wait for a timeout.)
  - **The crashed leader could not rejoin.** On restart it found its history had diverged,
    logged that it had "forked from over half the cluster" and exited. Getting it back means
    rebuilding its database by hand.
  - **Partition:** the majority side took 30 s to elect a new leader, while the cut-off leader
    kept acknowledging writes: 15,274 in the first 5 s. None were lost in this run, but nothing
    guarantees that, since the leader commits without waiting for a quorum.
  - **Isolated follower:** after 4 s cut off it was 12,500 commits behind, so it closed its
    client port to catch up and refused every connection for the rest of the test, over a
    minute.

## Limitations

- **One machine.** At 20 nodes, CPU contention is part of what is measured (82–96% busy on
  read-heavy mixes). Runs with 50 and 100 nodes, one VM per node, are next.
- **Light load and one workload.** Two clients per node shows latency-bound throughput, not each
  system's peak, and the workload is point reads and single-row updates only.
- **Some systems ran with help.** LiteFS ran behind my small HTTP front end rather than an
  application of its own, and some of its latency may be that front end's. etcd's "SQL" is the
  harness's mapping onto gets, puts and a compare-and-swap.
- **Crashes on one host are kinder than real ones.** A killed process's connections reset at
  once, which Bedrock in particular reacts to; a real machine failure would make every system
  wait for its timeouts.
- **Default settings.** Every system ran with its defaults, apart from what the harness needed to
  run several nodes on one host. Bedrock's per-command consistency levels, LiteFS's lease timings
  and etcd's serializable reads would all change the picture.
- **PostgreSQL's extra nodes are read replicas, not voters.** Its commits wait for one standby at
  any size, while the Raft systems wait for a majority.
- **sqlite_bkrepl is a prototype.** It has no snapshots, no log compaction and no membership
  changes.
- **Model checking is bounded.** TLC checked the commit model exhaustively for 3 nodes, 2 terms
  and 1 crash, and explored 400 million distinct states of the 3-term, 2-crash model without
  finding a violation, but did not finish it.
