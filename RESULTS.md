# Benchmark results

5 replicas on one 2-vCPU VM; a delay proxy on every node-to-node link (and on dqlite clients' links to a remote leader).
Workload: 4 closed-loop clients per node (20 total), 80% point reads / 20% single-row UPDATEs with random(), 1000-row table, 15 s measured after 2 s warm-up.
"Single" = one client on a non-leader node, idle cluster. Latencies in ms (p50 unless noted).

## One-way delay 0.5 ms (measured RTT through proxy ≈ 1.33 ms)

| system | single write | single read | loaded write p50 / p99 | non-leader write p50 | non-leader read p50 | ops/s (reads / writes) | errors |
|---|---|---|---|---|---|---|---|
| dqlite | 3.9 | 1.42 | 41.8 / 825 | 143.3 | 2.85 | 824 (660 / 164) | 0 |
| raft | 5.3 | 0.06 | 25.3 / 76 | 27.6 | 0.30 | 2912 (2332 / 581) | 0 |
| raft-spec | 5.1 | 0.08 | 26.6 / 72 | 29.4 | 0.35 | 2827 (2267 / 560) | 0 |
| bcast | 4.6 | 0.08 | 24.2 / 74 | 24.4 | 0.37 | 3005 (2409 / 596) | 2 |
| bcast-spec | 4.6 | 0.04 | 23.4 / 68 | 23.9 | 0.39 | 3017 (2424 / 592) | 5 |

## One-way delay 5 ms (measured RTT through proxy ≈ 10.69 ms)

| system | single write | single read | loaded write p50 / p99 | non-leader write p50 | non-leader read p50 | ops/s (reads / writes) | errors |
|---|---|---|---|---|---|---|---|
| dqlite | 22.6 | 10.61 | 81.8 / 2904 | 618.5 | 10.64 | 300 (238 / 62) | 0 |
| raft | 23.8 | 0.05 | 36.3 / 77 | 39.0 | 0.27 | 2359 (1885 / 474) | 0 |
| raft-spec | 23.9 | 0.06 | 35.9 / 67 | 38.6 | 0.32 | 2412 (1931 / 481) | 1 |
| bcast | 18.6 | 0.06 | 29.4 / 64 | 30.6 | 0.37 | 2625 (2100 / 525) | 4 |
| bcast-spec | 18.9 | 0.06 | 32.9 / 99 | 34.2 | 0.43 | 2224 (1780 / 445) | 4 |

## One-way delay 20 ms (measured RTT through proxy ≈ 40.69 ms)

| system | single write | single read | loaded write p50 / p99 | non-leader write p50 | non-leader read p50 | ops/s (reads / writes) | errors |
|---|---|---|---|---|---|---|---|
| dqlite | 83.4 | 40.89 | 173.8 / 6738 | 2962.2 | 40.47 | 99 (77 / 21) | 5 |
| raft | 85.1 | 0.07 | 85.5 / 118 | 87.2 | 0.17 | 1295 (1037 / 259) | 0 |
| raft-spec | 85.2 | 0.08 | 85.5 / 119 | 87.3 | 0.16 | 1280 (1021 / 259) | 0 |
| bcast | 63.9 | 0.07 | 64.6 / 151 | 65.8 | 0.16 | 1505 (1199 / 306) | 0 |
| bcast-spec | 63.7 | 0.06 | 65.1 / 105 | 66.5 | 0.18 | 1521 (1220 / 301) | 0 |
## Notes and caveats

- **Errors**: for the prototype these are reads refused because no heartbeat had arrived within 2 intervals (100 ms) on an overloaded CPU, out of 20k–36k reads per run. For dqlite they are writes that were still getting "database is locked" after 10 s of retrying.
- **dqlite runs one write transaction at a time** and fails concurrent ones with "database is locked" immediately; the client retries with 0.2–1 ms backoff (as applications such as LXD do), and retries count in latency. That caps dqlite's write rate at about 1 / (commit time), and clients far from the leader lose most retry races, hence the huge non-leader write latencies. Batching writes in the application would help dqlite; the prototype pipelines writes through the Raft log instead.
- **Consistency differs**: dqlite reads go through the leader (always fresh); prototype reads are local and may be up to ~2 heartbeats (≤100 ms) stale, as agreed.
- **CPU-bound at 0.5 ms**: 5 nodes, 20 clients and the proxy share 2 vCPUs, so loaded latencies there reflect CPU queuing more than the network. Treat throughput as relative, not absolute.
- **Delay proxy** adds ~0.3 ms per hop on top of the configured delay; RTTs above are measured.
- **One run per cell**; a repeat run of the 0.5 ms and 5 ms rows was within ~10%.
- dqlite 1.16.0 / libraft 0.22.0 (Ubuntu 24.04 packages), go-dqlite v1.21.0 client code. The prototype has no snapshots or log compaction and no membership changes.
