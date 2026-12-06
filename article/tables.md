## Throughput

**5% writes** — operations/s (reads · writes)

| system | 1 nodes | 5 nodes | 10 nodes | 20 nodes |
|---|---|---|---|---|
| sqlite_bkrepl | 34k (32k · 1.7k) <small>[29k–36k]</small> | 20k (19k · 1.0k) <small>[18k–28k]</small> | 21k (20k · 1.0k) <small>[19k–31k]</small> | 14k (13k · 712) <small>[14k–23k]</small> |
| rqlite (weak reads, the default) | 13k (13k · 667) <small>[12k–15k]</small> | 11k (11k · 563) <small>[8.1k–12k]</small> | 5.7k (5.4k · 285) <small>[3.5k–12k]</small> | 9.5k (9.1k · 466) <small>[9.4k–14k]</small> |
| dqlite | 20k (19k · 997) <small>[19k–20k]</small> | 3.1k (2.9k · 158) <small>[3.0k–4.1k]</small> | 3.0k (2.8k · 146) <small>[2.9k–3.0k]</small> | 1.7k (1.6k · 78) <small>[1.5k–1.9k]</small> |
| PostgreSQL (3 Patroni + async replicas) | 39k (37k · 1.9k) <small>[39k–40k]</small> | 38k (36k · 1.9k) <small>[30k–38k]</small> | 54k (52k · 2.7k) <small>[54k–54k]</small> | 73k (69k · 3.7k) <small>[47k–75k]</small> |

**10% writes** — operations/s (reads · writes)

| system | 1 nodes | 5 nodes | 10 nodes | 20 nodes |
|---|---|---|---|---|
| sqlite_bkrepl | 29k (26k · 2.9k) <small>[29k–29k]</small> | 11k (9.6k · 1.1k) <small>[10k–16k]</small> | 9.3k (8.3k · 928) <small>[8.8k–17k]</small> | 6.8k (6.2k · 675) <small>[6.7k–11k]</small> |
| rqlite (weak reads, the default) | 9.0k (8.1k · 904) <small>[7.9k–13k]</small> | 4.5k (4.1k · 450) <small>[4.1k–7.8k]</small> | 5.0k (4.5k · 499) <small>[4.8k–9.1k]</small> | 8.0k (7.2k · 799) <small>[6.2k–11k]</small> |
| dqlite | 6.2k (5.6k · 611) <small>[6.0k–6.6k]</small> | 1.7k (1.5k · 169) <small>[1.3k–1.9k]</small> | 1.5k (1.3k · 148) <small>[904–1.5k]</small> | 730 (661 · 69) <small>[704–784]</small> |
| PostgreSQL (3 Patroni + async replicas) | 34k (30k · 3.4k) <small>[32k–34k]</small> | 18k (16k · 1.8k) <small>[16k–22k]</small> | 32k (29k · 3.2k) <small>[32k–32k]</small> | 45k (41k · 4.5k) <small>[23k–45k]</small> |

**50% writes** — operations/s (reads · writes)

| system | 1 nodes | 5 nodes | 10 nodes | 20 nodes |
|---|---|---|---|---|
| sqlite_bkrepl | 8.8k (4.4k · 4.4k) <small>[7.9k–12k]</small> | 2.4k (1.2k · 1.2k) <small>[2.3k–4.0k]</small> | 2.4k (1.2k · 1.2k) <small>[1.9k–3.6k]</small> | 1.7k (845 · 843) <small>[1.3k–1.8k]</small> |
| rqlite (weak reads, the default) | 5.0k (2.5k · 2.5k) <small>[4.9k–6.4k]</small> | 1.8k (925 · 918) <small>[1.7k–3.0k]</small> | 2.2k (1.1k · 1.1k) <small>[2.1k–2.5k]</small> | 2.3k (1.1k · 1.1k) <small>[2.2k–3.2k]</small> |
| dqlite | 1.1k (577 · 569) <small>[1.0k–1.2k]</small> | 396 (201 · 196) <small>[358–434]</small> | 276 (139 · 136) <small>[266–285]</small> | 96 (49 · 47) <small>[91–152]</small> |
| PostgreSQL (3 Patroni + async replicas) | 17k (8.7k · 8.6k) <small>[17k–17k]</small> | 3.5k (1.8k · 1.8k) <small>[3.3k–5.0k]</small> | 7.7k (3.9k · 3.9k) <small>[7.7k–7.8k]</small> | 12k (5.9k · 5.9k) <small>[8.2k–12k]</small> |

**90% writes** — operations/s (reads · writes)

| system | 1 nodes | 5 nodes | 10 nodes | 20 nodes |
|---|---|---|---|---|
| sqlite_bkrepl | 6.8k (683 · 6.1k) <small>[4.9k–8.1k]</small> | 1.3k (132 · 1.2k) <small>[1.1k–2.3k]</small> | 1.2k (114 · 1.1k) <small>[157–1.2k]</small> | 732 (71 · 661) <small>[720–863]</small> |
| rqlite (weak reads, the default) | 4.2k (428 · 3.8k) <small>[2.6k–4.2k]</small> | 1.1k (113 · 1.0k) <small>[1.1k–2.0k]</small> | 1.5k (151 · 1.4k) <small>[1.5k–1.5k]</small> | 1.7k (174 · 1.5k) <small>[1.5k–1.9k]</small> |
| dqlite | 724 (69 · 654) <small>[703–738]</small> | 212 (19 · 194) <small>[201–233]</small> | 162 (16 · 145) <small>[151–165]</small> | 70 (7 · 63) <small>[64–74]</small> |
| PostgreSQL (3 Patroni + async replicas) | 12k (1.2k · 11k) <small>[9.1k–12k]</small> | 1.9k (187 · 1.7k) <small>[1.9k–2.8k]</small> | 4.5k (446 · 4.0k) <small>[4.4k–4.5k]</small> | 6.7k (661 · 6.0k) <small>[2.9k–6.8k]</small> |


## Latency under load, 5% writes

| system | nodes | read p50 / p99 (ms) | write p50 / p99 (ms) | idle write from a follower (ms) | idle read (ms) | errors |
|---|---|---|---|---|---|---|
| sqlite_bkrepl | 1 | 0.02 / 0.04 | 0.13 / 0.58 | 0.56 | 0.03 | 0 |
| sqlite_bkrepl | 5 | 0.08 / 1.17 | 4.33 / 47.6 | 23.9 | 0.02 | 4 |
| sqlite_bkrepl | 10 | 0.09 / 2.38 | 8.54 / 144 | 4.62 | 0.02 | 64 |
| sqlite_bkrepl | 20 | 0.10 / 6.97 | 28.8 / 205 | 5.69 | 0.02 | 386 |
| rqlite (weak reads, the default) | 1 | 0.06 / 0.11 | 0.26 / 3.57 | 0.46 | 0.07 | 0 |
| rqlite (weak reads, the default) | 5 | 0.08 / 2.37 | 3.42 / 9.69 | 6.68 | 2.97 | 0 |
| rqlite (weak reads, the default) | 10 | 2.20 / 2.81 | 8.11 / 385 | 6.55 | 2.55 | 0 |
| rqlite (weak reads, the default) | 20 | 2.39 / 4.62 | 13.3 / 392 | 7.06 | 2.59 | 0 |
| dqlite | 1 | 0.02 / 0.03 | 0.26 / 7.71 | 0.27 | 0.02 | 0 |
| dqlite | 5 | 0.02 / 7.30 | 13.4 / 588 | 5.84 | 2.62 | 0 |
| dqlite | 10 | 0.05 / 7.03 | 26.0 / 1576 | 6.41 | 2.60 | 0 |
| dqlite | 20 | 2.08 / 37.3 | 88.8 / 4437 | 11.4 | 2.58 | 0 |
| PostgreSQL (3 Patroni + async replicas) | 1 | 0.02 / 0.03 | 0.10 / 0.14 | 0.12 | 0.03 | 0 |
| PostgreSQL (3 Patroni + async replicas) | 5 | 0.06 / 0.16 | 4.55 / 5.02 | 5.08 | 0.03 | 0 |
| PostgreSQL (3 Patroni + async replicas) | 10 | 0.10 / 0.33 | 5.34 / 6.57 | 5.22 | 0.03 | 0 |
| PostgreSQL (3 Patroni + async replicas) | 20 | 0.14 / 1.18 | 6.62 / 11.1 | 5.62 | 0.03 | 0 |



## Latency under load, 10% writes

| system | nodes | read p50 / p99 (ms) | write p50 / p99 (ms) | idle write from a follower (ms) | idle read (ms) | errors |
|---|---|---|---|---|---|---|
| sqlite_bkrepl | 1 | 0.02 / 0.04 | 0.13 / 0.18 | 0.56 | 0.03 | 0 |
| sqlite_bkrepl | 5 | 0.07 / 1.77 | 4.54 / 52.5 | 23.9 | 0.02 | 10 |
| sqlite_bkrepl | 10 | 0.09 / 2.80 | 9.45 / 143 | 4.66 | 0.02 | 85 |
| sqlite_bkrepl | 20 | 0.10 / 4.28 | 32.5 / 617 | 5.86 | 0.02 | 278 |
| rqlite (weak reads, the default) | 1 | 0.06 / 0.09 | 0.28 / 7.32 | 0.46 | 0.07 | 0 |
| rqlite (weak reads, the default) | 5 | 0.14 / 2.89 | 5.77 / 87.7 | 6.12 | 2.58 | 0 |
| rqlite (weak reads, the default) | 10 | 2.23 / 2.77 | 8.27 / 502 | 6.55 | 2.55 | 0 |
| rqlite (weak reads, the default) | 20 | 2.34 / 4.25 | 19.5 / 184 | 7.06 | 2.59 | 0 |
| dqlite | 1 | 0.02 / 0.03 | 1.02 / 7.64 | 0.37 | 0.03 | 0 |
| dqlite | 5 | 0.02 / 7.82 | 11.3 / 650 | 5.84 | 2.62 | 0 |
| dqlite | 10 | 0.05 / 7.22 | 18.9 / 780 | 6.40 | 2.61 | 0 |
| dqlite | 20 | 2.08 / 34.2 | 149 / 3419 | 7.08 | 2.37 | 0 |
| PostgreSQL (3 Patroni + async replicas) | 1 | 0.02 / 0.04 | 0.10 / 0.12 | 0.20 | 0.04 | 0 |
| PostgreSQL (3 Patroni + async replicas) | 5 | 0.05 / 0.16 | 4.54 / 15.5 | 5.08 | 0.03 | 0 |
| PostgreSQL (3 Patroni + async replicas) | 10 | 0.10 / 0.33 | 5.36 / 6.37 | 5.21 | 0.03 | 0 |
| PostgreSQL (3 Patroni + async replicas) | 20 | 0.17 / 0.98 | 6.68 / 11.3 | 5.53 | 0.03 | 0 |



## Latency under load, 50% writes

| system | nodes | read p50 / p99 (ms) | write p50 / p99 (ms) | idle write from a follower (ms) | idle read (ms) | errors |
|---|---|---|---|---|---|---|
| sqlite_bkrepl | 1 | 0.02 / 0.04 | 0.13 / 0.79 | 0.56 | 0.03 | 0 |
| sqlite_bkrepl | 5 | 0.08 / 3.70 | 4.65 / 49.2 | 23.9 | 0.02 | 13 |
| sqlite_bkrepl | 10 | 0.10 / 4.21 | 9.38 / 113 | 4.62 | 0.02 | 20 |
| sqlite_bkrepl | 20 | 0.12 / 4.21 | 32.2 / 134 | 6.02 | 0.02 | 16 |
| rqlite (weak reads, the default) | 1 | 0.06 / 0.09 | 0.25 / 1.00 | 0.46 | 0.09 | 0 |
| rqlite (weak reads, the default) | 5 | 2.17 / 4.35 | 7.04 / 55.1 | 6.12 | 2.58 | 0 |
| rqlite (weak reads, the default) | 10 | 2.27 / 3.31 | 8.68 / 273 | 6.55 | 2.55 | 0 |
| rqlite (weak reads, the default) | 20 | 2.38 / 4.01 | 17.2 / 408 | 7.41 | 2.53 | 0 |
| dqlite | 1 | 0.02 / 0.04 | 1.36 / 7.86 | 0.27 | 0.02 | 0 |
| dqlite | 5 | 0.03 / 16.0 | 8.42 / 611 | 5.84 | 2.62 | 0 |
| dqlite | 10 | 0.07 / 23.6 | 20.3 / 2354 | 6.40 | 2.61 | 0 |
| dqlite | 20 | 2.33 / 49.1 | 166 / 2993 | 11.4 | 2.58 | 0 |
| PostgreSQL (3 Patroni + async replicas) | 1 | 0.02 / 0.04 | 0.09 / 0.11 | 0.20 | 0.04 | 0 |
| PostgreSQL (3 Patroni + async replicas) | 5 | 0.05 / 0.15 | 4.50 / 24.4 | 5.08 | 0.03 | 0 |
| PostgreSQL (3 Patroni + async replicas) | 10 | 0.09 / 0.27 | 5.19 / 5.97 | 5.25 | 0.03 | 0 |
| PostgreSQL (3 Patroni + async replicas) | 20 | 0.16 / 0.55 | 6.52 / 10.3 | 5.62 | 0.03 | 0 |



## Latency under load, 90% writes

| system | nodes | read p50 / p99 (ms) | write p50 / p99 (ms) | idle write from a follower (ms) | idle read (ms) | errors |
|---|---|---|---|---|---|---|
| sqlite_bkrepl | 1 | 0.03 / 0.04 | 0.13 / 0.21 | 0.56 | 0.03 | 0 |
| sqlite_bkrepl | 5 | 0.10 / 6.57 | 4.70 / 62.9 | 23.9 | 0.02 | 1 |
| sqlite_bkrepl | 10 | 0.12 / 6.40 | 9.47 / 200 | 4.62 | 0.02 | 3 |
| sqlite_bkrepl | 20 | 0.15 / 7.31 | 32.1 / 712 | 5.86 | 0.02 | 14 |
| rqlite (weak reads, the default) | 1 | 0.06 / 0.11 | 0.24 / 0.46 | 0.46 | 0.09 | 0 |
| rqlite (weak reads, the default) | 5 | 2.20 / 2.65 | 5.63 / 152 | 6.68 | 2.97 | 0 |
| rqlite (weak reads, the default) | 10 | 2.32 / 3.91 | 7.97 / 304 | 6.61 | 2.58 | 0 |
| rqlite (weak reads, the default) | 20 | 2.48 / 4.05 | 13.9 / 352 | 6.59 | 2.33 | 0 |
| dqlite | 1 | 0.02 / 0.05 | 1.31 / 8.25 | 0.27 | 0.02 | 0 |
| dqlite | 5 | 0.04 / 16.0 | 3.47 / 585 | 5.84 | 2.62 | 0 |
| dqlite | 10 | 0.08 / 8.38 | 11.0 / 1799 | 24.0 | 2.24 | 0 |
| dqlite | 20 | 2.18 / 96.1 | 85.6 / 3583 | 7.08 | 2.37 | 0 |
| PostgreSQL (3 Patroni + async replicas) | 1 | 0.03 / 0.04 | 0.09 / 0.11 | 0.12 | 0.02 | 0 |
| PostgreSQL (3 Patroni + async replicas) | 5 | 0.08 / 0.18 | 4.51 / 24.6 | 5.08 | 0.03 | 0 |
| PostgreSQL (3 Patroni + async replicas) | 10 | 0.12 / 0.31 | 5.17 / 6.13 | 5.21 | 0.03 | 0 |
| PostgreSQL (3 Patroni + async replicas) | 20 | 0.19 / 0.55 | 6.50 / 10.1 | 5.62 | 0.03 | 0 |



## Replication bandwidth

| system | nodes | node↔node bytes per write | per read | all cross-host bytes per write | peak replication traffic |
|---|---|---|---|---|---|
| sqlite_bkrepl | 1 | 0 B | 0 B | 0 B | 0.0 MB/s |
| sqlite_bkrepl | 5 | 3.0 KB | 64 B | 3.0 KB | 3.9 MB/s |
| sqlite_bkrepl | 10 | 5.5 KB | 32 B | 5.5 KB | 6.6 MB/s |
| sqlite_bkrepl | 20 | 12 KB | 0 B | 12 KB | 10.1 MB/s |
| rqlite (weak reads, the default) | 1 | 0 B | 0 B | 0 B | 0.0 MB/s |
| rqlite (weak reads, the default) | 5 | 1.5 KB | 191 B | 1.5 KB | 2.4 MB/s |
| rqlite (weak reads, the default) | 10 | 2.5 KB | 363 B | 2.5 KB | 3.5 MB/s |
| rqlite (weak reads, the default) | 20 | 4.1 KB | 465 B | 4.1 KB | 6.6 MB/s |
| dqlite | 1 | 0 B | 0 B | 0 B | 0.0 MB/s |
| dqlite | 5 | 20 KB | 14 B | 23 KB | 3.9 MB/s |
| dqlite | 10 | 53 KB | 51 B | 61 KB | 8.0 MB/s |
| dqlite | 20 | 279 KB | 0 B | 301 KB | 18.3 MB/s |
| PostgreSQL (3 Patroni + async replicas) | 1 | 0 B | 0 B | 0 B | 0.0 MB/s |
| PostgreSQL (3 Patroni + async replicas) | 5 | 2.1 KB | 18 B | 2.3 KB | 4.5 MB/s |
| PostgreSQL (3 Patroni + async replicas) | 10 | 3.8 KB | 10 B | 3.9 KB | 15.2 MB/s |
| PostgreSQL (3 Patroni + async replicas) | 20 | 4.8 KB | 29 B | 5.0 KB | 29.3 MB/s |



## Fault tests

| scenario | check | sqlite_bkrepl | rqlite (weak reads, the default) | dqlite | PostgreSQL (3 Patroni + async replicas) |
|---|---|---|---|---|---|
| concurrent-writes | writes acknowledged | ✅ | ✅ | ✅ | ✅ |
| concurrent-writes | replicas identical | ✅ | ✅ | ⓘ | ✅ |
| concurrent-writes | no acknowledged write lost | ✅ | ✅ | ✅ | ✅ |
| concurrent-writes | no phantom rows | ✅ | ✅ | ✅ | ✅ |
| concurrent-writes | counter within acknowledged bounds | ✅ | ✅ | ✅ | ✅ |
| stale-reads-healthy | read after acknowledged write (other nodes) | ✅ | ⓘ | ✅ | ⓘ |
| leader-kill | new leader elected | ✅ | ✅ | ✅ | ✅ |
| leader-kill | replicas identical | ✅ | ✅ | ⓘ | ✅ |
| leader-kill | no acknowledged write lost | ✅ | ✅ | ✅ | ✅ |
| leader-kill | no phantom rows | ✅ | ✅ | ✅ | ✅ |
| leader-kill | counter within acknowledged bounds | ✅ | ✅ | ✅ | ✅ |
| partition-leader-minority | majority side elects a leader | ✅ | ✅ | ✅ | ✅ |
| partition-leader-minority | minority-side reads after the majority moved on | ✅ | ⓘ | ✅ | ⓘ |
| partition-leader-minority | minority side acknowledges no writes | ✅ | ✅ | ✅ | ✅ |
| partition-leader-minority | replicas identical | ✅ | ✅ | ⓘ | ✅ |
| partition-leader-minority | no acknowledged write lost | ✅ | ✅ | ✅ | ✅ |
| partition-leader-minority | no phantom rows | ✅ | ✅ | ✅ | ✅ |
| partition-leader-minority | counter within acknowledged bounds | ✅ | ✅ | ✅ | ✅ |
| isolated-server | isolated node's reads | ✅ | ✅ | ✅ | ⓘ |
| isolated-server | isolated node acknowledges no writes | ✅ | ✅ | ✅ | ✅ |
| isolated-server | rest of cluster keeps writing | ✅ | ✅ | ✅ | ❌ |
| isolated-server | replicas identical | ✅ | ✅ | ⓘ | ✅ |
| isolated-server | no acknowledged write lost | ✅ | ✅ | ✅ | ✅ |
| isolated-server | no phantom rows | ✅ | ✅ | ✅ | ✅ |
| isolated-server | counter within acknowledged bounds | ✅ | ✅ | ✅ | ✅ |
| isolated-client | cut-off client gets no acknowledgements | ✅ | ✅ | ✅ | ✅ |
| isolated-client | client recovers after heal | ✅ | ✅ | ✅ | ✅ |
| isolated-client | replicas identical | ✅ | ✅ | ⓘ | ✅ |
| isolated-client | no acknowledged write lost | ✅ | ✅ | ✅ | ✅ |
| isolated-client | no phantom rows | ✅ | ✅ | ✅ | ✅ |
| isolated-client | counter within acknowledged bounds | ✅ | ✅ | ✅ | ✅ |



## Fault test details

**sqlite_bkrepl** (5 nodes; reads: local read under leader lease (bounded staleness ≤ 2 heartbeats))

- `PASS` concurrent-writes / writes acknowledged: acked=1725 attempted=1725 errors=map[]
- `PASS` concurrent-writes / replicas identical: map[0:e2f457d5e194 1:e2f457d5e194 2:e2f457d5e194 3:e2f457d5e194 4:e2f457d5e194]
- `PASS` concurrent-writes / no acknowledged write lost: acked=1725 lost=0 [] (attempted=1725, rows=1725)
- `PASS` concurrent-writes / no phantom rows: phantoms=0
- `PASS` concurrent-writes / counter within acknowledged bounds: counter=1725 expected in [1725, 1725]
- `PASS` stale-reads-healthy / read after acknowledged write (other nodes): reads=400 stale=400 max-lag=3ms errors=0 (claim: bounded)
- `PASS` leader-kill / new leader elected: n0 -> n2; longest write outage 612ms
- `PASS` leader-kill / replicas identical: map[0:e2172cfa8283 1:e2172cfa8283 2:e2172cfa8283 3:e2172cfa8283 4:e2172cfa8283]
- `PASS` leader-kill / no acknowledged write lost: acked=1560 lost=0 [] (attempted=1561, rows=3286)
- `PASS` leader-kill / no phantom rows: phantoms=0
- `PASS` leader-kill / counter within acknowledged bounds: counter=3285 expected in [3285, 3285]
- `PASS` partition-leader-minority / majority side elects a leader: n4 after 544ms
- `PASS` partition-leader-minority / minority-side reads after the majority moved on: served=6 (of which >300ms after cut: 0) refused=41
- `PASS` partition-leader-minority / minority side acknowledges no writes: acks from minority-side clients during the partition: 0
- `PASS` partition-leader-minority / replicas identical: map[0:43031db00d61 1:43031db00d61 2:43031db00d61 3:43031db00d61 4:43031db00d61]
- `PASS` partition-leader-minority / no acknowledged write lost: acked=3769 lost=0 [] (attempted=3770, rows=7055)
- `PASS` partition-leader-minority / no phantom rows: phantoms=0
- `PASS` partition-leader-minority / counter within acknowledged bounds: counter=7053 expected in [7053, 7054]
- `PASS` isolated-server / isolated node's reads: served=0 (stale, >300ms after isolation: 0) refused=34
- `PASS` isolated-server / isolated node acknowledges no writes: acks: 0
- `PASS` isolated-server / rest of cluster keeps writing: longest write outage 15ms
- `PASS` isolated-server / replicas identical: map[0:3ef14b2d59d0 1:3ef14b2d59d0 2:3ef14b2d59d0 3:3ef14b2d59d0 4:3ef14b2d59d0]
- `PASS` isolated-server / no acknowledged write lost: acked=3233 lost=0 [] (attempted=3233, rows=10288)
- `PASS` isolated-server / no phantom rows: phantoms=0
- `PASS` isolated-server / counter within acknowledged bounds: counter=10286 expected in [10285, 10286]
- `PASS` isolated-client / cut-off client gets no acknowledgements: acks while isolated: 0
- `PASS` isolated-client / client recovers after heal: acks after heal: 324; acked=1479 attempted=1479 errors=map[]
- `PASS` isolated-client / replicas identical: map[0:90bb89b7b2e0 1:90bb89b7b2e0 2:90bb89b7b2e0 3:90bb89b7b2e0 4:90bb89b7b2e0]
- `PASS` isolated-client / no acknowledged write lost: acked=1479 lost=0 [] (attempted=1479, rows=11767)
- `PASS` isolated-client / no phantom rows: phantoms=0
- `PASS` isolated-client / counter within acknowledged bounds: counter=11765 expected in [11765, 11765]

**rqlite (weak reads, the default)** (5 nodes; reads: read on the leader after a local leadership check (default))

- `PASS` concurrent-writes / writes acknowledged: acked=1486 attempted=1486 errors=map[]
- `PASS` concurrent-writes / replicas identical: map[0:1253828db6c0 1:1253828db6c0 2:1253828db6c0 3:1253828db6c0 4:1253828db6c0]
- `PASS` concurrent-writes / no acknowledged write lost: acked=1486 lost=0 [] (attempted=1486, rows=1486)
- `PASS` concurrent-writes / no phantom rows: phantoms=0
- `PASS` concurrent-writes / counter within acknowledged bounds: counter=1486 expected in [1486, 1486]
- `INFO` stale-reads-healthy / read after acknowledged write (other nodes): reads=400 stale=0 max-lag=0s errors=0 (claim: weak)
- `PASS` leader-kill / new leader elected: n0 -> n4; longest write outage 2.131s
- `PASS` leader-kill / replicas identical: map[0:ce79de67b97d 1:ce79de67b97d 2:ce79de67b97d 3:ce79de67b97d 4:ce79de67b97d]
- `PASS` leader-kill / no acknowledged write lost: acked=1219 lost=0 [] (attempted=1790, rows=2705)
- `PASS` leader-kill / no phantom rows: phantoms=0
- `PASS` leader-kill / counter within acknowledged bounds: counter=2704 expected in [2702, 2705]
- `PASS` partition-leader-minority / majority side elects a leader: n3 after 4.025s
- `INFO` partition-leader-minority / minority-side reads after the majority moved on: served=20 (of which >300ms after cut: 7) refused=203
- `PASS` partition-leader-minority / minority side acknowledges no writes: acks from minority-side clients during the partition: 0
- `PASS` partition-leader-minority / replicas identical: map[0:d67d36dcd22e 1:d67d36dcd22e 2:d67d36dcd22e 3:d67d36dcd22e 4:d67d36dcd22e]
- `PASS` partition-leader-minority / no acknowledged write lost: acked=1664 lost=0 [] (attempted=2177, rows=4369)
- `PASS` partition-leader-minority / no phantom rows: phantoms=0
- `PASS` partition-leader-minority / counter within acknowledged bounds: counter=4364 expected in [4364, 4368]
- `PASS` isolated-server / isolated node's reads: served=0 (stale, >300ms after isolation: 0) refused=1
- `PASS` isolated-server / isolated node acknowledges no writes: acks: 0
- `PASS` isolated-server / rest of cluster keeps writing: longest write outage 9ms
- `PASS` isolated-server / replicas identical: map[0:cd2f2863d4cd 1:cd2f2863d4cd 2:cd2f2863d4cd 3:cd2f2863d4cd 4:cd2f2863d4cd]
- `PASS` isolated-server / no acknowledged write lost: acked=5472 lost=0 [] (attempted=5480, rows=9841)
- `PASS` isolated-server / no phantom rows: phantoms=0
- `PASS` isolated-server / counter within acknowledged bounds: counter=9836 expected in [9836, 9836]
- `PASS` isolated-client / cut-off client gets no acknowledgements: acks while isolated: 0
- `PASS` isolated-client / client recovers after heal: acks after heal: 252; acked=1035 attempted=1035 errors=map[]
- `PASS` isolated-client / replicas identical: map[0:33caaf3d950b 1:33caaf3d950b 2:33caaf3d950b 3:33caaf3d950b 4:33caaf3d950b]
- `PASS` isolated-client / no acknowledged write lost: acked=1035 lost=0 [] (attempted=1035, rows=10877)
- `PASS` isolated-client / no phantom rows: phantoms=0
- `PASS` isolated-client / counter within acknowledged bounds: counter=10871 expected in [10871, 10871]

**dqlite** (5 nodes; reads: all queries on the leader)

- `PASS` concurrent-writes / writes acknowledged: acked=491 attempted=491 errors=map[]
- `INFO` concurrent-writes / replicas identical: replica copies not readable individually; checked through the leader only
- `PASS` concurrent-writes / no acknowledged write lost: acked=491 lost=0 [] (attempted=491, rows=491)
- `PASS` concurrent-writes / no phantom rows: phantoms=0
- `PASS` concurrent-writes / counter within acknowledged bounds: counter=491 expected in [491, 491]
- `PASS` stale-reads-healthy / read after acknowledged write (other nodes): reads=400 stale=0 max-lag=0s errors=0 (claim: linearizable)
- `PASS` leader-kill / new leader elected: n0 -> n1; longest write outage 4.577s
- `INFO` leader-kill / replicas identical: replica copies not readable individually; checked through the leader only
- `PASS` leader-kill / no acknowledged write lost: acked=585 lost=0 [] (attempted=586, rows=1077)
- `PASS` leader-kill / no phantom rows: phantoms=0
- `PASS` leader-kill / counter within acknowledged bounds: counter=1076 expected in [1076, 1076]
- `PASS` partition-leader-minority / majority side elects a leader: n4 after 10.87s
- `PASS` partition-leader-minority / minority-side reads after the majority moved on: served=0 (of which >300ms after cut: 0) refused=1
- `PASS` partition-leader-minority / minority side acknowledges no writes: acks from minority-side clients during the partition: 0
- `INFO` partition-leader-minority / replicas identical: replica copies not readable individually; checked through the leader only
- `PASS` partition-leader-minority / no acknowledged write lost: acked=485 lost=0 [] (attempted=486, rows=1562)
- `PASS` partition-leader-minority / no phantom rows: phantoms=0
- `PASS` partition-leader-minority / counter within acknowledged bounds: counter=1557 expected in [1557, 1561]
- `PASS` isolated-server / isolated node's reads: served=0 (stale, >300ms after isolation: 0) refused=1
- `PASS` isolated-server / isolated node acknowledges no writes: acks: 0
- `PASS` isolated-server / rest of cluster keeps writing: longest write outage 41ms
- `INFO` isolated-server / replicas identical: replica copies not readable individually; checked through the leader only
- `PASS` isolated-server / no acknowledged write lost: acked=1217 lost=0 [] (attempted=1217, rows=2779)
- `PASS` isolated-server / no phantom rows: phantoms=0
- `PASS` isolated-server / counter within acknowledged bounds: counter=2774 expected in [2774, 2774]
- `PASS` isolated-client / cut-off client gets no acknowledgements: acks while isolated: 0
- `PASS` isolated-client / client recovers after heal: acks after heal: 208; acked=719 attempted=719 errors=map[]
- `INFO` isolated-client / replicas identical: replica copies not readable individually; checked through the leader only
- `PASS` isolated-client / no acknowledged write lost: acked=719 lost=0 [] (attempted=719, rows=3498)
- `PASS` isolated-client / no phantom rows: phantoms=0
- `PASS` isolated-client / counter within acknowledged bounds: counter=3493 expected in [3493, 3493]

**PostgreSQL (3 Patroni + async replicas)** (3 nodes; reads: local hot standby (async apply; may be stale); writes on the Patroni primary)

- `PASS` concurrent-writes / writes acknowledged: acked=1118 attempted=1118 errors=map[]
- `PASS` concurrent-writes / replicas identical: map[0:a9c20b926adf 1:a9c20b926adf 2:a9c20b926adf]
- `PASS` concurrent-writes / no acknowledged write lost: acked=1118 lost=0 [] (attempted=1118, rows=1118)
- `PASS` concurrent-writes / no phantom rows: phantoms=0
- `PASS` concurrent-writes / counter within acknowledged bounds: counter=1118 expected in [1118, 1118]
- `INFO` stale-reads-healthy / read after acknowledged write (other nodes): reads=200 stale=0 max-lag=0s errors=0 (claim: none)
- `PASS` leader-kill / new leader elected: n2 -> n0; longest write outage 20.216s
- `PASS` leader-kill / replicas identical: map[0:512798075a49 1:512798075a49 2:512798075a49]
- `PASS` leader-kill / no acknowledged write lost: acked=12317 lost=0 [] (attempted=15164, rows=13437)
- `PASS` leader-kill / no phantom rows: phantoms=0
- `PASS` leader-kill / counter within acknowledged bounds: counter=13435 expected in [13434, 13435]
- `PASS` partition-leader-minority / majority side elects a leader: n1 after 25.73s
- `INFO` partition-leader-minority / minority-side reads after the majority moved on: served=216 (of which >300ms after cut: 202) refused=0
- `PASS` partition-leader-minority / minority side acknowledges no writes: acks from minority-side clients during the partition: 0
- `PASS` partition-leader-minority / replicas identical: map[0:a8cad1a60f2a 1:a8cad1a60f2a 2:a8cad1a60f2a]
- `PASS` partition-leader-minority / no acknowledged write lost: acked=23649 lost=0 [] (attempted=26041, rows=37088)
- `PASS` partition-leader-minority / no phantom rows: phantoms=0
- `PASS` partition-leader-minority / counter within acknowledged bounds: counter=37084 expected in [37083, 37084]
- `INFO` isolated-server / isolated node's reads: served=155 (started >300ms after isolation: 142; last served read started 3.997s after) refused=0; cut took 25ms to install
- `PASS` isolated-server / isolated node acknowledges no writes: acks: 0
- `FAIL` isolated-server / rest of cluster keeps writing: longest write outage 4s
- `PASS` isolated-server / replicas identical: map[0:bdb53c685366 1:bdb53c685366 2:bdb53c685366]
- `PASS` isolated-server / no acknowledged write lost: acked=472 lost=0 [] (attempted=472, rows=37560)
- `PASS` isolated-server / no phantom rows: phantoms=0
- `PASS` isolated-server / counter within acknowledged bounds: counter=37556 expected in [37556, 37556]
- `PASS` isolated-client / cut-off client gets no acknowledgements: acks while isolated: 0
- `PASS` isolated-client / client recovers after heal: acks after heal: 339; acked=1138 attempted=1138 errors=map[]
- `PASS` isolated-client / replicas identical: map[0:7710e84b2683 1:7710e84b2683 2:7710e84b2683]
- `PASS` isolated-client / no acknowledged write lost: acked=1138 lost=0 [] (attempted=1138, rows=38698)
- `PASS` isolated-client / no phantom rows: phantoms=0
- `PASS` isolated-client / counter within acknowledged bounds: counter=38694 expected in [38694, 38694]

