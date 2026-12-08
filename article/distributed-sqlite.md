---
title: "Replicated SQLite: sqlite_bkrepl vs rqlite, dqlite, LiteFS, libSQL, Bedrock, etcd and PostgreSQL"
date: 2026-12-06
tags: [sqlite, raft, distributed-systems, databases, benchmarks]
description: "I wrote my own replicated SQLite, then measured it against rqlite, dqlite, LiteFS, libSQL, Bedrock, etcd and PostgreSQL: latency, behaviour under failures, and network overhead."
draft: true
---

![Read and write latency, failover time and replication overhead on 10 nodes at 10% writes](fig-summary.svg)

## Overview

I got interested in running SQLite on more than one machine: keep the simplicity of an embedded
database, but survive losing a server. So I wrote my own, **sqlite_bkrepl**: SQLite replicated
over its own Raft, with every node answering reads from its local copy.

Then I looked around and found that plenty of other people have had the same idea. rqlite,
dqlite, LiteFS, libSQL and Bedrock all replicate SQLite, and each makes different trade-offs.
So I ran all of them, plus PostgreSQL and etcd as references, through the same tests on 5–20
nodes: how fast reads and writes are, what happens when a node crashes or the network
partitions, and how many bytes replication puts on the wire.

What I found:

- **Local reads are the big win.** Systems that answer reads from the local copy (sqlite_bkrepl,
  PostgreSQL, Bedrock, LiteFS) read in well under a millisecond. Systems that send reads to the
  leader (rqlite, dqlite) pay a network round trip, and etcd's linearizable reads take about
  10 ms.
- **Writes always cost a round trip.** A write goes from about 0.1 ms on one node to 2.5–6 ms
  on five (dqlite: 25 ms). Bedrock is fastest because it doesn't wait for any follower, which is also why it was
  the only system to lose acknowledged writes.
- **sqlite_bkrepl fails over in about half a second.** PostgreSQL with Patroni and LiteFS take
  16–26 s, libSQL has no failover at all, and LiteFS didn't fail over in a partition.
- **Replicating pages is expensive.** dqlite, LiteFS and libSQL ship whole 4 KB pages for a
  one-row update, about 10× the bytes of the systems that replicate statements.
- **sqlite_bkrepl's writes slow down as the cluster grows:** 3.7 ms on 5 nodes, 15 ms on 20.
  That is the next thing to fix.

## The contenders

Each system answers two questions differently: where reads are served, and when a write counts
as committed. Those two choices decide most of what follows.

- **sqlite_bkrepl** (my prototype) replicates SQL statements over its own Raft.
  - **Reads are local, under a leader lease.** Every node answers reads from its own SQLite as
    long as it has heard from the leader within the last two heartbeats (100 ms). Reads are fast
    on every node, at the cost of being slightly stale: at most about 100 ms, and 3 ms in
    practice on a healthy cluster. A node cut off from the leader stops serving reads when its
    lease runs out.
  - **Writes wait for a majority.** The node that receives a write broadcasts it to every node,
    so a write commits in about 1.5 round trips instead of Raft's 2. Nothing acknowledged is lost
    when a node fails.
  - **Statements must be deterministic,** so the receiving node fixes `random()` and the time
    for each write, and followers verify a checksum. In exchange, replication costs a few hundred
    bytes per write. The commit path and the lease are model-checked in TLA+.
- **rqlite** replicates SQL statements over Raft (hashicorp/raft), with an HTTP API. By default
  reads go to the leader, so they are almost never stale but every read from another node costs
  a round trip. (rqlite can read locally if you ask for no consistency, but then nothing limits
  how stale a read is.)
- **dqlite** (Canonical) replicates SQLite's WAL pages over Raft and runs every query on the
  leader, with one write transaction at a time. Reads are never stale, but remote reads pay a
  round trip, concurrent writers queue for the lock, and shipping pages costs bandwidth.
- **LiteFS** (Fly.io) is a FUSE file system under SQLite. The primary holds a lease in Consul,
  commits locally and streams changed pages to replicas afterwards. Reads are local and a few
  milliseconds stale, writes don't wait for replicas, and failover waits for the lease to expire.
- **libSQL** (Turso's SQLite fork, run as the `sqld` server) has a primary fixed in
  configuration; replicas pull WAL frames from it and forward writes to it. Reads are local and
  slightly stale. Simple, but there is no failover: if the primary dies, writes stop.
- **Bedrock** (Expensify) elects a leader with Paxos and replicates statements. The leader
  commits locally and acknowledges the write before any follower has it. Writes are fast, reads
  are local and slightly stale, and a leader crash can lose acknowledged writes, as Bedrock's
  documentation says.
- **PostgreSQL with Patroni** is the conventional choice: a primary, one synchronous standby and
  a failover manager (Patroni, using etcd), plus asynchronous read replicas on the other nodes.
  Reads are local with no limit on staleness, and failover waits for Patroni's leader key to
  expire.
- **etcd** is not SQL. It is the reference for a mature Raft: writes wait for a majority, and
  every read is linearizable, which means the leader confirms it is still leader before
  answering.

([Litestream](https://litestream.io) is left out: it is a backup stream, with no replicas
serving traffic and no failover.)

## Results

### Latency

![Median read latency (left) and write latency (right) per client for each system, in chunks for 1, 5, 10 and 20 nodes, at 10% writes](fig-latency.svg)

- **Local reads stay fast at every size:** sqlite_bkrepl 0.08–0.16 ms, PostgreSQL 0.05–0.16 ms,
  LiteFS 0.3–0.4 ms, Bedrock 0.2–0.9 ms. libSQL's local reads grow with the cluster, from
  0.8 ms on 5 nodes to 5.6 ms on 20.
- **Reads on the leader cost a round trip:** rqlite and dqlite take 2.1–3 ms. etcd takes about
  10 ms, because a read that arrives while the leader is confirming its leadership waits for the
  next confirmation round.
- **On one node every system writes in about 0.1–0.4 ms.** Replication adds at least one 2 ms
  round trip: on 5 nodes writes take 2.5 ms (Bedrock) to 5.8 ms (libSQL), dqlite aside, and sqlite_bkrepl's
  3.7 ms is the fastest of the systems that wait for a replica.
- **Write latency as the cluster grows:**
  - PostgreSQL and etcd barely move (4.2–5.8 ms). PostgreSQL's extra nodes are asynchronous
    replicas, so a write still waits for just one standby.
  - rqlite grows slowly (4.5 to 6.6 ms), Bedrock to 7 ms.
  - sqlite_bkrepl grows to 6.3 ms on 10 nodes and 15 ms on 20. Bundling its acknowledgements
    and commit notices and encoding peer messages as protobuf instead of JSON brought 20 nodes
    down from 20 ms. What remains is probably the cost of broadcast itself: every node handles
    every write from every other node, all on one shared host.
  - libSQL grows to 18 ms and LiteFS to 59 ms.
  - dqlite's writes queue behind its single write lock: 25 ms on 5 nodes, 180 ms on 20. Clients
    on the leader's node retry 2 ms sooner than everyone else and win most of the races for the
    lock.

### Failures

Each system ran on 5 nodes (PostgreSQL on its 3 Patroni nodes) with writers on every node,
through a leader crash (`kill -9`), a partition with the leader on the minority side, a follower
cut off from everything, and a client cut off from every node. After each test the harness
checked for lost acknowledged writes, phantom rows and replicas that differ.

**Only Bedrock lost acknowledged writes.** The others differ in how long writes stop and in what
reads return.

- **sqlite_bkrepl** passed every check. Writes resumed about 0.6 s after a leader crash, and the
  majority elected a new leader 0.5 s after a partition. Lease reads were at most 3 ms stale, and
  a node cut off from the leader stopped serving reads within the lease.
- **etcd** passed every check: 4 s to recover from a crash, 1.9 s from a partition, never stale.
- **rqlite** recovered in 1.4–2.3 s. A deposed leader served a few stale reads before stepping
  down, and an isolated follower refused reads.
- **dqlite** was never stale, since every query runs on the leader. It took 5.6 s to recover
  from a crash and 9 s from a partition.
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
the write and the commit notice to every node; that is still harmless on a LAN.

## How I measured

- **One host, many nodes.** Every node is its own process with its own loopback address, in one
  Docker container with 10 CPUs. `tc netem` adds 1 ms of one-way delay between nodes, `iptables`
  cuts links for partitions and counts bytes, and node data sits on tmpfs so one node's fsync
  can't stall another's.
- **Workload.** Two clients per node run point reads and single-row updates on a 1,000-row
  table, each talking to its own node. Each client waits for an answer before sending the next
  query. The figures show 10% writes; [tables.md](tables.md) has 0–100%.
- **Medians per client.** A client next to the leader gets answers faster and so sends many more
  queries; pooling every sample would let those few clients set the median. Each client counts
  equally instead.
- **Three runs.** Each cell ran for 10 s, three times, and the figures show the median run.
- **Images.** etcd, Consul, LiteFS and libSQL run from their official Docker images; rqlite and
  Bedrock are built from pinned sources.

## Caveats

- **One machine.** At 20 nodes with mostly reads, the host's CPU is 82–96% busy, so those numbers
  partly measure the host. A `kill -9` on one host is also kinder than a real machine failure:
  the dead process's connections reset at once.
- **Default settings and light load.** Every system ran with its defaults, and two clients per
  node measures latency, not peak throughput. LiteFS ran behind a small HTTP front end of mine,
  and etcd's "SQL" is the harness's mapping onto keys.
- **sqlite_bkrepl is a prototype:** no snapshots, log compaction or membership changes yet.
