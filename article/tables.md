## Throughput

**0% writes** — operations/s (reads · writes)

| system | 1 nodes | 5 nodes | 10 nodes | 20 nodes |
|---|---|---|---|---|
| PostgreSQL (3 Patroni + async replicas) | 23k (23k · 0) <small>[23k–24k]</small> | 114k (114k · 0) <small>[83k–115k]</small> | 187k (187k · 0) <small>[171k–207k]</small> | 235k (235k · 0) <small>[140k–238k]</small> |
| sqlite_bkrepl | 26k (26k · 0) <small>[26k–28k]</small> | 107k (107k · 0) <small>[106k–111k]</small> | 193k (193k · 0) <small>[155k–200k]</small> | 210k (210k · 0) <small>[138k–212k]</small> |
| rqlite (weak reads, the default) | 14k (14k · 0) <small>[13k–15k]</small> | 21k (21k · 0) <small>[20k–30k]</small> | 23k (23k · 0) <small>[21k–28k]</small> | 22k (22k · 0) <small>[19k–29k]</small> |
| dqlite | 28k (28k · 0) <small>[28k–28k]</small> | 88k (88k · 0) <small>[87k–91k]</small> | 88k (88k · 0) <small>[87k–89k]</small> | 85k (85k · 0) <small>[85k–86k]</small> |
| LiteFS (Consul lease, async replicas) | 7.0k (7.0k · 0) <small>[7.0k–7.0k]</small> | 27k (27k · 0) <small>[24k–27k]</small> | 57k (57k · 0) <small>[45k–59k]</small> | 74k (74k · 0) <small>[54k–78k]</small> |
| libSQL sqld (fixed primary, async replicas) | 3.4k (3.4k · 0) <small>[3.4k–3.4k]</small> | 13k (13k · 0) <small>[7.9k–13k]</small> | 14k (14k · 0) <small>[8.5k–15k]</small> | 13k (13k · 0) <small>[11k–14k]</small> |
| Bedrock (async commit) | 10k (10k · 0) <small>[10k–10k]</small> | 46k (46k · 0) <small>[46k–47k]</small> | 53k (53k · 0) <small>[51k–56k]</small> | 52k (52k · 0) <small>[44k–56k]</small> |
| etcd (key-value, linearizable reads) | 6.9k (6.9k · 0) <small>[6.5k–7.0k]</small> | 1.2k (1.2k · 0) <small>[1.2k–1.2k]</small> | 2.2k (2.2k · 0) <small>[2.2k–2.3k]</small> | 4.4k (4.4k · 0) <small>[4.1k–4.4k]</small> |

**5% writes** — operations/s (reads · writes)

| system | 1 nodes | 5 nodes | 10 nodes | 20 nodes |
|---|---|---|---|---|
| PostgreSQL (3 Patroni + async replicas) | 24k (23k · 1.2k) <small>[23k–24k]</small> | 41k (39k · 2.1k) <small>[37k–41k]</small> | 65k (62k · 3.2k) <small>[61k–67k]</small> | 86k (82k · 4.3k) <small>[56k–90k]</small> |
| sqlite_bkrepl | 23k (22k · 1.2k) <small>[23k–25k]</small> | 36k (34k · 1.8k) <small>[36k–38k]</small> | 42k (40k · 2.1k) <small>[37k–44k]</small> | 39k (37k · 1.9k) <small>[32k–39k]</small> |
| rqlite (weak reads, the default) | 13k (13k · 674) <small>[13k–14k]</small> | 12k (11k · 603) <small>[12k–13k]</small> | 15k (14k · 720) <small>[14k–16k]</small> | 15k (14k · 722) <small>[13k–19k]</small> |
| dqlite | 25k (24k · 1.3k) <small>[25k–26k]</small> | 6.8k (6.4k · 343) <small>[6.3k–7.0k]</small> | 6.0k (5.7k · 298) <small>[5.8k–6.1k]</small> | 4.4k (4.2k · 214) <small>[4.3k–4.5k]</small> |
| LiteFS (Consul lease, async replicas) | 6.2k (5.9k · 307) <small>[6.2k–6.2k]</small> | 13k (12k · 652) <small>[11k–13k]</small> | 11k (10.0k · 527) <small>[8.3k–11k]</small> | 7.5k (7.2k · 360) <small>[6.2k–7.6k]</small> |
| libSQL sqld (fixed primary, async replicas) | 3.4k (3.2k · 175) <small>[3.4k–3.4k]</small> | 9.7k (9.3k · 498) <small>[5.8k–9.9k]</small> | 10k (9.6k · 519) <small>[6.8k–10k]</small> | 8.0k (7.6k · 404) <small>[7.1k–8.6k]</small> |
| Bedrock (async commit) | 10.0k (9.5k · 508) <small>[10.0k–10k]</small> | 33k (31k · 1.6k) <small>[32k–33k]</small> | 33k (31k · 1.6k) <small>[33k–36k]</small> | 26k (24k · 1.3k) <small>[21k–26k]</small> |
| etcd (key-value, linearizable reads) | 6.7k (6.3k · 335) <small>[6.2k–6.8k]</small> | 1.3k (1.2k · 65) <small>[1.3k–1.3k]</small> | 2.4k (2.3k · 118) <small>[2.4k–2.4k]</small> | 4.2k (4.0k · 212) <small>[3.8k–4.2k]</small> |

**10% writes** — operations/s (reads · writes)

| system | 1 nodes | 5 nodes | 10 nodes | 20 nodes |
|---|---|---|---|---|
| PostgreSQL (3 Patroni + async replicas) | 23k (21k · 2.3k) <small>[23k–23k]</small> | 24k (21k · 2.4k) <small>[24k–24k]</small> | 40k (36k · 4.0k) <small>[38k–40k]</small> | 56k (51k · 5.6k) <small>[40k–59k]</small> |
| sqlite_bkrepl | 22k (19k · 2.2k) <small>[22k–23k]</small> | 22k (19k · 2.2k) <small>[21k–22k]</small> | 24k (22k · 2.4k) <small>[21k–26k]</small> | 21k (19k · 2.1k) <small>[18k–22k]</small> |
| rqlite (weak reads, the default) | 13k (12k · 1.3k) <small>[12k–14k]</small> | 8.9k (8.0k · 900) <small>[8.8k–9.0k]</small> | 11k (10k · 1.2k) <small>[11k–12k]</small> | 12k (11k · 1.2k) <small>[11k–16k]</small> |
| dqlite | 23k (20k · 2.3k) <small>[22k–23k]</small> | 3.3k (3.0k · 333) <small>[3.0k–3.4k]</small> | 2.8k (2.6k · 270) <small>[2.7k–2.9k]</small> | 2.0k (1.8k · 200) <small>[2.0k–2.0k]</small> |
| LiteFS (Consul lease, async replicas) | 5.6k (5.1k · 552) <small>[5.6k–5.7k]</small> | 8.1k (7.3k · 806) <small>[7.0k–8.2k]</small> | 6.2k (5.6k · 616) <small>[4.8k–6.2k]</small> | 4.1k (3.7k · 410) <small>[3.5k–4.3k]</small> |
| libSQL sqld (fixed primary, async replicas) | 3.4k (3.0k · 342) <small>[3.3k–3.4k]</small> | 8.1k (7.3k · 816) <small>[4.9k–8.2k]</small> | 7.6k (6.8k · 741) <small>[6.1k–7.7k]</small> | 5.6k (5.1k · 552) <small>[5.6k–6.1k]</small> |
| Bedrock (async commit) | 9.9k (8.9k · 994) <small>[9.8k–9.9k]</small> | 26k (24k · 2.6k) <small>[26k–26k]</small> | 25k (23k · 2.6k) <small>[24k–27k]</small> | 18k (16k · 1.8k) <small>[15k–18k]</small> |
| etcd (key-value, linearizable reads) | 6.7k (6.1k · 668) <small>[6.1k–6.8k]</small> | 1.4k (1.2k · 143) <small>[1.3k–1.4k]</small> | 2.6k (2.3k · 258) <small>[2.6k–2.6k]</small> | 4.1k (3.7k · 408) <small>[3.7k–4.1k]</small> |

**50% writes** — operations/s (reads · writes)

| system | 1 nodes | 5 nodes | 10 nodes | 20 nodes |
|---|---|---|---|---|
| PostgreSQL (3 Patroni + async replicas) | 21k (10k · 10k) <small>[21k–21k]</small> | 5.3k (2.7k · 2.7k) <small>[4.9k–5.3k]</small> | 9.8k (4.9k · 4.9k) <small>[9.5k–9.8k]</small> | 16k (8.1k · 8.2k) <small>[14k–16k]</small> |
| sqlite_bkrepl | 15k (7.2k · 7.3k) <small>[14k–15k]</small> | 5.3k (2.6k · 2.7k) <small>[4.9k–5.4k]</small> | 5.8k (2.9k · 2.9k) <small>[5.2k–6.3k]</small> | 4.8k (2.4k · 2.4k) <small>[4.0k–5.1k]</small> |
| rqlite (weak reads, the default) | 10k (5.1k · 5.1k) <small>[9.5k–11k]</small> | 3.2k (1.6k · 1.6k) <small>[2.9k–3.2k]</small> | 5.8k (2.9k · 2.9k) <small>[5.7k–6.0k]</small> | 6.5k (3.3k · 3.3k) <small>[5.8k–8.8k]</small> |
| dqlite | 13k (6.5k · 6.5k) <small>[13k–13k]</small> | 657 (325 · 332) <small>[588–689]</small> | 566 (286 · 280) <small>[551–589]</small> | 372 (182 · 190) <small>[363–380]</small> |
| LiteFS (Consul lease, async replicas) | 3.2k (1.6k · 1.6k) <small>[3.2k–3.2k]</small> | 2.3k (1.2k · 1.1k) <small>[2.1k–2.3k]</small> | 1.8k (876 · 890) <small>[1.4k–1.8k]</small> | 1.0k (520 · 515) <small>[832–1.1k]</small> |
| libSQL sqld (fixed primary, async replicas) | 3.3k (1.7k · 1.7k) <small>[3.3k–3.3k]</small> | 1.7k (827 · 825) <small>[1.6k–1.7k]</small> | 1.7k (832 · 824) <small>[1.6k–1.7k]</small> | 1.5k (759 · 721) <small>[1.4k–1.5k]</small> |
| Bedrock (async commit) | 9.0k (4.5k · 4.5k) <small>[8.9k–9.1k]</small> | 13k (6.4k · 6.3k) <small>[13k–13k]</small> | 9.2k (4.6k · 4.6k) <small>[8.7k–9.8k]</small> | 5.1k (2.5k · 2.6k) <small>[4.1k–5.1k]</small> |
| etcd (key-value, linearizable reads) | 6.8k (3.4k · 3.4k) <small>[6.3k–6.8k]</small> | 2.0k (1.0k · 1.0k) <small>[2.0k–2.0k]</small> | 3.9k (1.9k · 1.9k) <small>[3.9k–3.9k]</small> | 4.8k (2.4k · 2.4k) <small>[4.0k–4.8k]</small> |

**90% writes** — operations/s (reads · writes)

| system | 1 nodes | 5 nodes | 10 nodes | 20 nodes |
|---|---|---|---|---|
| PostgreSQL (3 Patroni + async replicas) | 20k (2.0k · 18k) <small>[19k–21k]</small> | 2.9k (287 · 2.6k) <small>[2.7k–2.9k]</small> | 5.5k (538 · 4.9k) <small>[5.0k–5.6k]</small> | 9.5k (950 · 8.6k) <small>[8.5k–9.7k]</small> |
| sqlite_bkrepl | 11k (1.1k · 10.0k) <small>[11k–11k]</small> | 3.0k (303 · 2.7k) <small>[2.9k–3.1k]</small> | 3.4k (339 · 3.1k) <small>[3.0k–3.6k]</small> | 2.3k (241 · 2.1k) <small>[2.3k–2.7k]</small> |
| rqlite (weak reads, the default) | 8.3k (825 · 7.4k) <small>[8.1k–9.5k]</small> | 2.1k (218 · 1.9k) <small>[1.9k–2.2k]</small> | 4.1k (411 · 3.7k) <small>[3.9k–4.2k]</small> | 4.5k (443 · 4.0k) <small>[3.8k–6.0k]</small> |
| dqlite | 9.5k (959 · 8.5k) <small>[9.4k–9.6k]</small> | 376 (37 · 338) <small>[344–380]</small> | 323 (33 · 290) <small>[311–330]</small> | 209 (21 · 188) <small>[185–212]</small> |
| LiteFS (Consul lease, async replicas) | 2.2k (231 · 2.0k) <small>[2.2k–2.2k]</small> | 1.3k (133 · 1.2k) <small>[1.3k–1.4k]</small> | 1.1k (107 · 947) <small>[801–1.1k]</small> | 629 (65 · 564) <small>[464–650]</small> |
| libSQL sqld (fixed primary, async replicas) | 3.3k (329 · 2.9k) <small>[3.2k–3.3k]</small> | 892 (91 · 801) <small>[889–927]</small> | 900 (94 · 806) <small>[892–910]</small> | 832 (87 · 746) <small>[830–856]</small> |
| Bedrock (async commit) | 8.3k (826 · 7.4k) <small>[8.2k–8.4k]</small> | 9.2k (925 · 8.2k) <small>[9.0k–9.2k]</small> | 5.3k (532 · 4.8k) <small>[5.3k–5.9k]</small> | 3.1k (301 · 2.8k) <small>[2.5k–3.1k]</small> |
| etcd (key-value, linearizable reads) | 6.9k (685 · 6.2k) <small>[6.4k–6.9k]</small> | 2.4k (244 · 2.2k) <small>[2.4k–2.5k]</small> | 4.5k (445 · 4.0k) <small>[4.4k–4.5k]</small> | 5.7k (562 · 5.2k) <small>[4.8k–5.8k]</small> |

**100% writes** — operations/s (reads · writes)

| system | 1 nodes | 5 nodes | 10 nodes | 20 nodes |
|---|---|---|---|---|
| PostgreSQL (3 Patroni + async replicas) | 20k (0 · 20k) <small>[19k–21k]</small> | 2.6k (0 · 2.6k) <small>[2.4k–2.6k]</small> | 4.8k (0 · 4.8k) <small>[4.4k–5.0k]</small> | 8.6k (0 · 8.6k) <small>[7.8k–8.8k]</small> |
| sqlite_bkrepl | 10k (0 · 10k) <small>[10k–10k]</small> | 2.7k (0 · 2.7k) <small>[2.6k–2.8k]</small> | 3.1k (0 · 3.1k) <small>[2.7k–3.3k]</small> | 2.4k (0 · 2.4k) <small>[2.3k–2.6k]</small> |
| rqlite (weak reads, the default) | 7.1k (0 · 7.1k) <small>[6.6k–7.5k]</small> | 2.0k (0 · 2.0k) <small>[1.8k–2.0k]</small> | 3.7k (0 · 3.7k) <small>[3.7k–3.8k]</small> | 4.0k (0 · 4.0k) <small>[3.7k–5.4k]</small> |
| dqlite | 8.8k (0 · 8.8k) <small>[8.8k–9.0k]</small> | 341 (0 · 341) <small>[305–341]</small> | 286 (0 · 286) <small>[282–289]</small> | 192 (0 · 192) <small>[153–194]</small> |
| LiteFS (Consul lease, async replicas) | 2.1k (0 · 2.1k) <small>[2.1k–2.1k]</small> | 1.3k (0 · 1.3k) <small>[1.1k–1.3k]</small> | 959 (0 · 959) <small>[706–979]</small> | 568 (0 · 568) <small>[395–580]</small> |
| libSQL sqld (fixed primary, async replicas) | 3.3k (0 · 3.3k) <small>[3.2k–3.3k]</small> | 799 (0 · 799) <small>[797–827]</small> | 801 (0 · 801) <small>[796–831]</small> | 749 (0 · 749) <small>[746–774]</small> |
| Bedrock (async commit) | 8.1k (0 · 8.1k) <small>[8.0k–8.2k]</small> | 8.6k (0 · 8.6k) <small>[8.3k–8.6k]</small> | 4.7k (0 · 4.7k) <small>[4.5k–5.3k]</small> | 2.8k (0 · 2.8k) <small>[2.2k–2.8k]</small> |
| etcd (key-value, linearizable reads) | 6.9k (0 · 6.9k) <small>[6.5k–7.0k]</small> | 2.5k (0 · 2.5k) <small>[2.5k–2.5k]</small> | 4.5k (0 · 4.5k) <small>[4.5k–4.5k]</small> | 5.8k (0 · 5.8k) <small>[4.8k–5.9k]</small> |


## Latency under load, 0% writes

| system | nodes | read p50 / p99 (ms) | write p50 / p99 (ms) | pooled read / write p50 (ms) | idle write from a follower (ms) | idle read (ms) | errors |
|---|---|---|---|---|---|---|---|
| PostgreSQL (3 Patroni + async replicas) | 1 | 0.04 / 0.05 | 0.00 / 0.00 | 0.04 / 0.00 | 0.11 | 0.07 | 0 |
| PostgreSQL (3 Patroni + async replicas) | 5 | 0.08 / 0.22 | 0.00 / 0.00 | 0.08 / 0.00 | 4.71 | 0.06 | 0 |
| PostgreSQL (3 Patroni + async replicas) | 10 | 0.09 / 0.34 | 0.00 / 0.00 | 0.09 / 0.00 | 4.64 | 0.06 | 0 |
| PostgreSQL (3 Patroni + async replicas) | 20 | 0.13 / 0.77 | 0.00 / 0.00 | 0.13 / 0.00 | 4.78 | 0.05 | 0 |
| sqlite_bkrepl | 1 | 0.04 / 0.05 | 0.00 / 0.00 | 0.04 / 0.00 | 0.27 | 0.08 | 0 |
| sqlite_bkrepl | 5 | 0.09 / 0.24 | 0.00 / 0.00 | 0.09 / 0.00 | 3.61 | 0.06 | 0 |
| sqlite_bkrepl | 10 | 0.08 / 0.39 | 0.00 / 0.00 | 0.08 / 0.00 | 3.79 | 0.05 | 0 |
| sqlite_bkrepl | 20 | 0.12 / 1.07 | 0.00 / 0.00 | 0.12 / 0.00 | 3.70 | 0.04 | 0 |
| rqlite (weak reads, the default) | 1 | 0.07 / 0.14 | 0.00 / 0.00 | 0.07 / 0.00 | 0.27 | 0.13 | 0 |
| rqlite (weak reads, the default) | 5 | 2.23 / 2.55 | 0.00 / 0.00 | 0.11 / 0.00 | 5.15 | 2.59 | 0 |
| rqlite (weak reads, the default) | 10 | 2.27 / 2.70 | 0.00 / 0.00 | 0.16 / 0.00 | 5.09 | 2.51 | 0 |
| rqlite (weak reads, the default) | 20 | 2.47 / 4.06 | 0.00 / 0.00 | 2.37 / 0.00 | 4.75 | 2.39 | 0 |
| dqlite | 1 | 0.04 / 0.04 | 0.00 / 0.00 | 0.04 / 0.00 | 0.08 | 0.02 | 0 |
| dqlite | 5 | 2.03 / 2.06 | 0.00 / 0.00 | 0.02 / 0.00 | 4.90 | 2.35 | 0 |
| dqlite | 10 | 2.04 / 2.07 | 0.00 / 0.00 | 0.02 / 0.00 | 5.53 | 2.68 | 0 |
| dqlite | 20 | 2.04 / 2.08 | 0.00 / 0.00 | 0.03 / 0.00 | 5.97 | 2.66 | 0 |
| LiteFS (Consul lease, async replicas) | 1 | 0.14 / 0.18 | 0.00 / 0.00 | 0.14 / 0.00 | 0.65 | 0.13 | 0 |
| LiteFS (Consul lease, async replicas) | 5 | 0.36 / 0.78 | 0.00 / 0.00 | 0.36 / 0.00 | 3.04 | 0.15 | 0 |
| LiteFS (Consul lease, async replicas) | 10 | 0.28 / 1.22 | 0.00 / 0.00 | 0.28 / 0.00 | 3.17 | 0.15 | 0 |
| LiteFS (Consul lease, async replicas) | 20 | 0.34 / 2.84 | 0.00 / 0.00 | 0.34 / 0.00 | 3.14 | 0.15 | 0 |
| libSQL sqld (fixed primary, async replicas) | 1 | 0.29 / 0.42 | 0.00 / 0.00 | 0.29 / 0.00 | 0.31 | 0.29 | 0 |
| libSQL sqld (fixed primary, async replicas) | 5 | 0.74 / 1.59 | 0.00 / 0.00 | 0.74 / 0.00 | 5.82 | 0.37 | 0 |
| libSQL sqld (fixed primary, async replicas) | 10 | 1.32 / 3.20 | 0.00 / 0.00 | 1.32 / 0.00 | 6.22 | 0.38 | 0 |
| libSQL sqld (fixed primary, async replicas) | 20 | 3.03 / 8.35 | 0.00 / 0.00 | 3.03 / 0.00 | 6.67 | 0.41 | 0 |
| Bedrock (async commit) | 1 | 0.10 / 0.12 | 0.00 / 0.00 | 0.10 / 0.00 | 0.13 | 0.10 | 0 |
| Bedrock (async commit) | 5 | 0.20 / 0.48 | 0.00 / 0.00 | 0.20 / 0.00 | 3.10 | 0.23 | 0 |
| Bedrock (async commit) | 10 | 0.34 / 0.99 | 0.00 / 0.00 | 0.34 / 0.00 | 3.04 | 0.21 | 0 |
| Bedrock (async commit) | 20 | 0.58 / 3.33 | 0.00 / 0.00 | 0.58 / 0.00 | 2.94 | 0.15 | 0 |
| etcd (key-value, linearizable reads) | 1 | 0.14 / 0.30 | 0.00 / 0.00 | 0.14 / 0.00 | 0.15 | 0.15 | 0 |
| etcd (key-value, linearizable reads) | 5 | 9.88 / 10.6 | 0.00 / 0.00 | 9.80 / 0.00 | 5.27 | 6.16 | 0 |
| etcd (key-value, linearizable reads) | 10 | 9.79 / 10.6 | 0.00 / 0.00 | 9.74 / 0.00 | 5.66 | 5.95 | 0 |
| etcd (key-value, linearizable reads) | 20 | 9.34 / 11.7 | 0.00 / 0.00 | 9.31 / 0.00 | 5.10 | 5.23 | 0 |



## Latency under load, 5% writes

| system | nodes | read p50 / p99 (ms) | write p50 / p99 (ms) | pooled read / write p50 (ms) | idle write from a follower (ms) | idle read (ms) | errors |
|---|---|---|---|---|---|---|---|
| PostgreSQL (3 Patroni + async replicas) | 1 | 0.04 / 0.05 | 0.05 / 0.06 | 0.04 / 0.05 | 0.11 | 0.07 | 0 |
| PostgreSQL (3 Patroni + async replicas) | 5 | 0.06 / 0.15 | 4.20 / 4.47 | 0.06 / 4.19 | 5.02 | 0.08 | 0 |
| PostgreSQL (3 Patroni + async replicas) | 10 | 0.09 / 0.32 | 4.34 / 5.11 | 0.09 / 4.33 | 4.64 | 0.06 | 0 |
| PostgreSQL (3 Patroni + async replicas) | 20 | 0.15 / 1.35 | 4.78 / 7.62 | 0.15 / 4.77 | 4.78 | 0.05 | 0 |
| sqlite_bkrepl | 1 | 0.04 / 0.05 | 0.10 / 0.12 | 0.04 / 0.10 | 0.27 | 0.08 | 0 |
| sqlite_bkrepl | 5 | 0.09 / 0.42 | 3.65 / 4.37 | 0.09 / 3.66 | 3.61 | 0.06 | 0 |
| sqlite_bkrepl | 10 | 0.12 / 2.48 | 5.91 / 10.6 | 0.11 / 5.82 | 3.79 | 0.05 | 0 |
| sqlite_bkrepl | 20 | 0.15 / 7.40 | 13.7 / 30.7 | 0.14 / 13.5 | 3.58 | 0.04 | 0 |
| rqlite (weak reads, the default) | 1 | 0.07 / 0.15 | 0.11 / 0.41 | 0.07 / 0.11 | 0.27 | 0.13 | 0 |
| rqlite (weak reads, the default) | 5 | 2.21 / 2.56 | 4.48 / 6.25 | 0.12 / 2.38 | 5.15 | 2.59 | 0 |
| rqlite (weak reads, the default) | 10 | 2.28 / 2.86 | 4.72 / 6.52 | 0.69 / 4.41 | 5.09 | 2.51 | 0 |
| rqlite (weak reads, the default) | 20 | 2.83 / 6.47 | 5.99 / 10.6 | 2.69 / 5.73 | 4.75 | 2.39 | 0 |
| dqlite | 1 | 0.04 / 0.04 | 0.10 / 0.12 | 0.04 / 0.10 | 0.08 | 0.02 | 0 |
| dqlite | 5 | 2.11 / 4.74 | 23.6 / 248 | 0.04 / 5.55 | 4.90 | 2.35 | 0 |
| dqlite | 10 | 2.12 / 5.43 | 45.4 / 350 | 0.06 / 15.7 | 5.38 | 2.42 | 0 |
| dqlite | 20 | 2.33 / 12.6 | 136 / 1053 | 2.10 / 47.2 | 6.14 | 2.44 | 0 |
| LiteFS (Consul lease, async replicas) | 1 | 0.14 / 0.23 | 0.41 / 0.57 | 0.14 / 0.41 | 0.69 | 0.14 | 0 |
| LiteFS (Consul lease, async replicas) | 5 | 0.34 / 2.03 | 4.11 / 60.2 | 0.34 / 4.09 | 3.04 | 0.15 | 0 |
| LiteFS (Consul lease, async replicas) | 10 | 0.37 / 3.52 | 8.21 / 351 | 0.37 / 8.24 | 3.17 | 0.15 | 0 |
| LiteFS (Consul lease, async replicas) | 20 | 0.40 / 56.5 | 61.2 / 721 | 0.39 / 61.3 | 3.14 | 0.15 | 0 |
| libSQL sqld (fixed primary, async replicas) | 1 | 0.29 / 0.41 | 0.31 / 0.44 | 0.29 / 0.31 | 0.33 | 0.29 | 0 |
| libSQL sqld (fixed primary, async replicas) | 5 | 0.77 / 1.73 | 5.75 / 8.18 | 0.77 / 5.72 | 5.82 | 0.37 | 0 |
| libSQL sqld (fixed primary, async replicas) | 10 | 1.52 / 4.38 | 7.32 / 13.6 | 1.52 / 7.31 | 6.29 | 0.41 | 0 |
| libSQL sqld (fixed primary, async replicas) | 20 | 4.35 / 12.6 | 12.1 / 23.1 | 4.35 / 12.2 | 6.67 | 0.41 | 0 |
| Bedrock (async commit) | 1 | 0.10 / 0.12 | 0.13 / 0.17 | 0.10 / 0.13 | 0.12 | 0.10 | 0 |
| Bedrock (async commit) | 5 | 0.20 / 0.57 | 2.46 / 3.02 | 0.20 / 2.44 | 3.28 | 0.23 | 0 |
| Bedrock (async commit) | 10 | 0.39 / 1.82 | 3.05 / 5.31 | 0.39 / 3.04 | 3.04 | 0.21 | 0 |
| Bedrock (async commit) | 20 | 0.76 / 7.92 | 5.68 / 20.9 | 0.76 / 5.67 | 2.94 | 0.15 | 0 |
| etcd (key-value, linearizable reads) | 1 | 0.15 / 0.31 | 0.15 / 0.33 | 0.15 / 0.15 | 0.15 | 0.15 | 0 |
| etcd (key-value, linearizable reads) | 5 | 9.79 / 10.6 | 4.98 / 5.49 | 9.62 / 4.91 | 6.15 | 6.24 | 0 |
| etcd (key-value, linearizable reads) | 10 | 9.65 / 10.6 | 4.87 / 5.56 | 9.55 / 4.83 | 5.58 | 6.04 | 0 |
| etcd (key-value, linearizable reads) | 20 | 10.2 / 13.4 | 5.57 / 7.52 | 10.1 / 5.54 | 5.10 | 5.23 | 0 |



## Latency under load, 10% writes

| system | nodes | read p50 / p99 (ms) | write p50 / p99 (ms) | pooled read / write p50 (ms) | idle write from a follower (ms) | idle read (ms) | errors |
|---|---|---|---|---|---|---|---|
| PostgreSQL (3 Patroni + async replicas) | 1 | 0.04 / 0.05 | 0.05 / 0.06 | 0.04 / 0.05 | 0.11 | 0.07 | 0 |
| PostgreSQL (3 Patroni + async replicas) | 5 | 0.05 / 0.14 | 4.20 / 4.64 | 0.05 / 4.19 | 5.02 | 0.08 | 0 |
| PostgreSQL (3 Patroni + async replicas) | 10 | 0.10 / 0.30 | 4.33 / 4.83 | 0.10 / 4.32 | 4.64 | 0.06 | 0 |
| PostgreSQL (3 Patroni + async replicas) | 20 | 0.16 / 1.36 | 4.79 / 7.53 | 0.16 / 4.77 | 4.78 | 0.05 | 0 |
| sqlite_bkrepl | 1 | 0.04 / 0.05 | 0.10 / 0.12 | 0.04 / 0.10 | 0.27 | 0.08 | 0 |
| sqlite_bkrepl | 5 | 0.08 / 0.49 | 3.70 / 4.51 | 0.08 / 3.71 | 3.96 | 0.08 | 0 |
| sqlite_bkrepl | 10 | 0.12 / 2.84 | 6.33 / 11.7 | 0.12 / 6.23 | 3.79 | 0.05 | 0 |
| sqlite_bkrepl | 20 | 0.16 / 7.87 | 14.9 / 33.8 | 0.15 / 14.7 | 3.58 | 0.04 | 0 |
| rqlite (weak reads, the default) | 1 | 0.07 / 0.16 | 0.10 / 0.41 | 0.07 / 0.10 | 0.27 | 0.13 | 0 |
| rqlite (weak reads, the default) | 5 | 2.18 / 2.48 | 4.52 / 6.27 | 0.11 / 2.94 | 5.15 | 2.59 | 0 |
| rqlite (weak reads, the default) | 10 | 2.29 / 2.90 | 4.98 / 6.53 | 2.23 / 4.66 | 5.09 | 2.51 | 0 |
| rqlite (weak reads, the default) | 20 | 3.01 / 7.44 | 6.60 / 12.4 | 2.88 / 6.41 | 4.75 | 2.39 | 0 |
| dqlite | 1 | 0.04 / 0.04 | 0.10 / 0.11 | 0.04 / 0.10 | 0.08 | 0.02 | 0 |
| dqlite | 5 | 2.12 / 4.83 | 25.2 / 286 | 0.04 / 7.84 | 4.90 | 2.35 | 0 |
| dqlite | 10 | 2.17 / 6.76 | 56.2 / 482 | 2.05 / 20.6 | 5.05 | 2.45 | 0 |
| dqlite | 20 | 2.38 / 13.0 | 181 / 1402 | 2.09 / 49.6 | 6.14 | 2.44 | 0 |
| LiteFS (Consul lease, async replicas) | 1 | 0.14 / 0.24 | 0.41 / 0.56 | 0.14 / 0.41 | 0.69 | 0.14 | 0 |
| LiteFS (Consul lease, async replicas) | 5 | 0.32 / 1.85 | 4.22 / 85.4 | 0.32 / 4.20 | 3.04 | 0.15 | 0 |
| LiteFS (Consul lease, async replicas) | 10 | 0.38 / 3.29 | 7.75 / 361 | 0.38 / 7.75 | 3.17 | 0.15 | 0 |
| LiteFS (Consul lease, async replicas) | 20 | 0.42 / 53.0 | 58.9 / 614 | 0.41 / 58.9 | 3.14 | 0.15 | 0 |
| libSQL sqld (fixed primary, async replicas) | 1 | 0.29 / 0.38 | 0.31 / 0.41 | 0.29 / 0.31 | 0.33 | 0.29 | 0 |
| libSQL sqld (fixed primary, async replicas) | 5 | 0.76 / 1.69 | 5.80 / 10.8 | 0.76 / 5.72 | 5.82 | 0.37 | 0 |
| libSQL sqld (fixed primary, async replicas) | 10 | 1.41 / 4.88 | 11.3 / 22.8 | 1.41 / 11.2 | 6.22 | 0.38 | 0 |
| libSQL sqld (fixed primary, async replicas) | 20 | 5.56 / 16.4 | 17.5 / 37.4 | 5.55 / 17.5 | 6.18 | 0.37 | 0 |
| Bedrock (async commit) | 1 | 0.10 / 0.13 | 0.12 / 0.16 | 0.10 / 0.12 | 0.12 | 0.10 | 0 |
| Bedrock (async commit) | 5 | 0.20 / 0.64 | 2.46 / 3.13 | 0.20 / 2.42 | 3.17 | 0.23 | 0 |
| Bedrock (async commit) | 10 | 0.40 / 2.12 | 3.17 / 5.88 | 0.41 / 3.13 | 2.83 | 0.17 | 0 |
| Bedrock (async commit) | 20 | 0.86 / 9.63 | 7.00 / 34.4 | 0.86 / 6.98 | 2.94 | 0.15 | 0 |
| etcd (key-value, linearizable reads) | 1 | 0.15 / 0.30 | 0.15 / 0.36 | 0.15 / 0.15 | 0.15 | 0.15 | 0 |
| etcd (key-value, linearizable reads) | 5 | 9.73 / 10.7 | 4.94 / 5.56 | 9.43 / 4.85 | 5.27 | 6.16 | 0 |
| etcd (key-value, linearizable reads) | 10 | 9.14 / 10.5 | 4.77 / 5.47 | 8.96 / 4.74 | 5.35 | 6.19 | 0 |
| etcd (key-value, linearizable reads) | 20 | 10.8 / 14.2 | 5.82 / 7.88 | 10.8 / 5.78 | 5.10 | 5.23 | 0 |



## Latency under load, 50% writes

| system | nodes | read p50 / p99 (ms) | write p50 / p99 (ms) | pooled read / write p50 (ms) | idle write from a follower (ms) | idle read (ms) | errors |
|---|---|---|---|---|---|---|---|
| PostgreSQL (3 Patroni + async replicas) | 1 | 0.04 / 0.05 | 0.05 / 0.06 | 0.04 / 0.05 | 0.11 | 0.07 | 0 |
| PostgreSQL (3 Patroni + async replicas) | 5 | 0.07 / 0.20 | 4.26 / 4.89 | 0.07 / 4.23 | 4.71 | 0.06 | 0 |
| PostgreSQL (3 Patroni + async replicas) | 10 | 0.10 / 0.27 | 4.28 / 5.08 | 0.09 / 4.27 | 5.14 | 0.07 | 0 |
| PostgreSQL (3 Patroni + async replicas) | 20 | 0.21 / 0.97 | 4.69 / 6.51 | 0.21 / 4.67 | 4.78 | 0.05 | 0 |
| sqlite_bkrepl | 1 | 0.04 / 0.05 | 0.09 / 0.12 | 0.04 / 0.09 | 0.28 | 0.07 | 0 |
| sqlite_bkrepl | 5 | 0.07 / 0.56 | 3.67 / 4.42 | 0.07 / 3.67 | 3.96 | 0.08 | 0 |
| sqlite_bkrepl | 10 | 0.13 / 2.89 | 6.38 / 11.9 | 0.12 / 6.33 | 3.79 | 0.05 | 0 |
| sqlite_bkrepl | 20 | 0.23 / 7.64 | 15.4 / 32.5 | 0.22 / 15.3 | 3.58 | 0.04 | 0 |
| rqlite (weak reads, the default) | 1 | 0.07 / 0.21 | 0.11 / 0.38 | 0.07 / 0.11 | 0.27 | 0.13 | 0 |
| rqlite (weak reads, the default) | 5 | 2.27 / 2.69 | 4.97 / 7.20 | 2.22 / 4.72 | 5.15 | 2.59 | 0 |
| rqlite (weak reads, the default) | 10 | 2.35 / 3.69 | 5.29 / 7.52 | 2.33 / 5.21 | 4.98 | 2.45 | 0 |
| rqlite (weak reads, the default) | 20 | 3.50 / 10.2 | 8.06 / 16.1 | 3.42 / 7.97 | 4.75 | 2.39 | 0 |
| dqlite | 1 | 0.04 / 0.05 | 0.10 / 0.12 | 0.04 / 0.10 | 0.15 | 0.04 | 0 |
| dqlite | 5 | 2.20 / 4.86 | 38.8 / 384 | 0.05 / 7.45 | 4.94 | 2.46 | 0 |
| dqlite | 10 | 2.19 / 6.81 | 71.7 / 661 | 2.06 / 21.3 | 5.05 | 2.45 | 0 |
| dqlite | 20 | 2.61 / 19.5 | 228 / 1708 | 2.15 / 59.1 | 5.97 | 2.66 | 0 |
| LiteFS (Consul lease, async replicas) | 1 | 0.18 / 0.26 | 0.44 / 0.59 | 0.18 / 0.44 | 0.69 | 0.14 | 0 |
| LiteFS (Consul lease, async replicas) | 5 | 0.35 / 1.45 | 3.68 / 108 | 0.35 / 3.53 | 3.25 | 0.15 | 0 |
| LiteFS (Consul lease, async replicas) | 10 | 0.50 / 4.26 | 6.17 / 340 | 0.50 / 6.13 | 3.16 | 0.15 | 0 |
| LiteFS (Consul lease, async replicas) | 20 | 0.63 / 47.3 | 50.7 / 499 | 0.62 / 50.7 | 3.14 | 0.15 | 0 |
| libSQL sqld (fixed primary, async replicas) | 1 | 0.29 / 0.41 | 0.30 / 0.42 | 0.29 / 0.30 | 0.31 | 0.29 | 0 |
| libSQL sqld (fixed primary, async replicas) | 5 | 0.74 / 1.68 | 12.4 / 15.6 | 0.74 / 12.2 | 5.95 | 0.38 | 0 |
| libSQL sqld (fixed primary, async replicas) | 10 | 0.49 / 1.37 | 24.1 / 36.1 | 0.50 / 24.0 | 6.22 | 0.38 | 0 |
| libSQL sqld (fixed primary, async replicas) | 20 | 1.37 / 6.36 | 52.9 / 94.3 | 1.38 / 52.9 | 6.18 | 0.37 | 0 |
| Bedrock (async commit) | 1 | 0.10 / 0.13 | 0.12 / 0.16 | 0.10 / 0.12 | 0.13 | 0.10 | 0 |
| Bedrock (async commit) | 5 | 0.22 / 0.96 | 2.52 / 3.57 | 0.22 / 0.46 | 3.17 | 0.23 | 0 |
| Bedrock (async commit) | 10 | 0.47 / 2.96 | 3.85 / 8.15 | 0.48 / 3.66 | 2.83 | 0.17 | 0 |
| Bedrock (async commit) | 20 | 0.66 / 7.95 | 12.0 / 49.0 | 0.66 / 11.8 | 2.98 | 0.15 | 0 |
| etcd (key-value, linearizable reads) | 1 | 0.15 / 0.33 | 0.14 / 0.31 | 0.15 / 0.14 | 0.15 | 0.15 | 0 |
| etcd (key-value, linearizable reads) | 5 | 5.06 / 10.6 | 4.79 / 5.53 | 4.97 / 4.65 | 5.27 | 6.16 | 0 |
| etcd (key-value, linearizable reads) | 10 | 4.95 / 9.74 | 4.73 / 5.72 | 4.89 / 4.70 | 5.35 | 6.19 | 0 |
| etcd (key-value, linearizable reads) | 20 | 8.95 / 17.8 | 6.69 / 9.99 | 8.74 / 6.65 | 5.14 | 5.24 | 0 |



## Latency under load, 90% writes

| system | nodes | read p50 / p99 (ms) | write p50 / p99 (ms) | pooled read / write p50 (ms) | idle write from a follower (ms) | idle read (ms) | errors |
|---|---|---|---|---|---|---|---|
| PostgreSQL (3 Patroni + async replicas) | 1 | 0.05 / 0.06 | 0.05 / 0.06 | 0.05 / 0.05 | 0.11 | 0.07 | 0 |
| PostgreSQL (3 Patroni + async replicas) | 5 | 0.15 / 0.33 | 4.42 / 4.97 | 0.14 / 4.37 | 4.71 | 0.06 | 0 |
| PostgreSQL (3 Patroni + async replicas) | 10 | 0.15 / 0.35 | 4.34 / 4.95 | 0.15 / 4.33 | 4.69 | 0.06 | 0 |
| PostgreSQL (3 Patroni + async replicas) | 20 | 0.26 / 0.98 | 4.67 / 6.57 | 0.26 / 4.66 | 4.78 | 0.05 | 0 |
| sqlite_bkrepl | 1 | 0.04 / 0.06 | 0.09 / 0.12 | 0.04 / 0.09 | 0.28 | 0.07 | 0 |
| sqlite_bkrepl | 5 | 0.08 / 0.58 | 3.66 / 4.45 | 0.08 / 3.66 | 3.96 | 0.08 | 0 |
| sqlite_bkrepl | 10 | 0.14 / 2.87 | 6.23 / 11.6 | 0.13 / 6.19 | 3.79 | 0.05 | 0 |
| sqlite_bkrepl | 20 | 0.33 / 10.9 | 16.5 / 68.4 | 0.33 / 16.4 | 3.70 | 0.04 | 0 |
| rqlite (weak reads, the default) | 1 | 0.08 / 0.21 | 0.11 / 0.38 | 0.08 / 0.11 | 0.23 | 0.12 | 0 |
| rqlite (weak reads, the default) | 5 | 2.31 / 2.81 | 5.54 / 7.23 | 2.29 / 5.10 | 5.15 | 2.59 | 0 |
| rqlite (weak reads, the default) | 10 | 2.37 / 4.08 | 5.34 / 7.61 | 2.36 / 5.29 | 4.98 | 2.45 | 0 |
| rqlite (weak reads, the default) | 20 | 3.77 / 10.9 | 8.96 / 17.8 | 3.74 / 8.89 | 4.75 | 2.39 | 0 |
| dqlite | 1 | 0.04 / 0.05 | 0.10 / 0.12 | 0.04 / 0.10 | 0.15 | 0.04 | 0 |
| dqlite | 5 | 2.45 / 22.9 | 42.8 / 399 | 0.06 / 3.11 | 4.94 | 2.46 | 0 |
| dqlite | 10 | 2.23 / 15.6 | 84.0 / 621 | 2.09 / 17.0 | 5.05 | 2.45 | 0 |
| dqlite | 20 | 2.82 / 22.3 | 215 / 1698 | 2.49 / 59.7 | 5.97 | 2.66 | 0 |
| LiteFS (Consul lease, async replicas) | 1 | 0.22 / 0.28 | 0.48 / 0.61 | 0.22 / 0.48 | 0.64 | 0.14 | 0 |
| LiteFS (Consul lease, async replicas) | 5 | 0.45 / 1.72 | 3.26 / 107 | 0.45 / 3.20 | 3.04 | 0.15 | 0 |
| LiteFS (Consul lease, async replicas) | 10 | 0.63 / 4.26 | 6.11 / 247 | 0.62 / 6.13 | 3.16 | 0.15 | 0 |
| LiteFS (Consul lease, async replicas) | 20 | 0.84 / 44.1 | 47.3 / 494 | 0.83 / 47.3 | 3.14 | 0.15 | 0 |
| libSQL sqld (fixed primary, async replicas) | 1 | 0.29 / 0.43 | 0.30 / 0.42 | 0.29 / 0.30 | 0.31 | 0.29 | 0 |
| libSQL sqld (fixed primary, async replicas) | 5 | 0.49 / 0.89 | 13.6 / 15.8 | 0.49 / 13.5 | 5.82 | 0.37 | 0 |
| libSQL sqld (fixed primary, async replicas) | 10 | 0.48 / 1.64 | 25.1 / 37.1 | 0.48 / 25.0 | 6.22 | 0.38 | 0 |
| libSQL sqld (fixed primary, async replicas) | 20 | 1.19 / 6.31 | 53.2 / 91.7 | 1.18 / 53.2 | 6.18 | 0.37 | 0 |
| Bedrock (async commit) | 1 | 0.10 / 0.13 | 0.12 / 0.16 | 0.10 / 0.12 | 0.13 | 0.10 | 0 |
| Bedrock (async commit) | 5 | 0.25 / 1.17 | 2.58 / 3.84 | 0.24 / 0.41 | 3.17 | 0.23 | 0 |
| Bedrock (async commit) | 10 | 0.49 / 3.11 | 4.33 / 9.47 | 0.51 / 4.04 | 2.83 | 0.17 | 0 |
| Bedrock (async commit) | 20 | 0.65 / 7.70 | 13.0 / 47.1 | 0.65 / 12.8 | 2.98 | 0.15 | 0 |
| etcd (key-value, linearizable reads) | 1 | 0.15 / 0.35 | 0.14 / 0.29 | 0.15 / 0.14 | 0.15 | 0.15 | 0 |
| etcd (key-value, linearizable reads) | 5 | 4.74 / 9.98 | 4.70 / 5.51 | 4.63 / 4.58 | 6.15 | 6.24 | 0 |
| etcd (key-value, linearizable reads) | 10 | 4.79 / 9.17 | 4.74 / 5.70 | 4.76 / 4.71 | 5.66 | 5.95 | 0 |
| etcd (key-value, linearizable reads) | 20 | 7.42 / 15.3 | 6.89 / 10.7 | 7.37 / 6.85 | 5.10 | 5.23 | 0 |



## Latency under load, 100% writes

| system | nodes | read p50 / p99 (ms) | write p50 / p99 (ms) | pooled read / write p50 (ms) | idle write from a follower (ms) | idle read (ms) | errors |
|---|---|---|---|---|---|---|---|
| PostgreSQL (3 Patroni + async replicas) | 1 | 0.00 / 0.00 | 0.05 / 0.06 | — | 0.11 | 0.07 | 0 |
| PostgreSQL (3 Patroni + async replicas) | 5 | 0.00 / 0.00 | 4.47 / 5.00 | — | 4.71 | 0.06 | 0 |
| PostgreSQL (3 Patroni + async replicas) | 10 | 0.00 / 0.00 | 4.41 / 6.64 | — | 4.69 | 0.06 | 0 |
| PostgreSQL (3 Patroni + async replicas) | 20 | 0.00 / 0.00 | 4.67 / 6.73 | — | 4.78 | 0.05 | 0 |
| sqlite_bkrepl | 1 | 0.00 / 0.00 | 0.09 / 0.11 | — | 0.27 | 0.08 | 0 |
| sqlite_bkrepl | 5 | 0.00 / 0.00 | 3.66 / 4.41 | — | 3.96 | 0.08 | 0 |
| sqlite_bkrepl | 10 | 0.00 / 0.00 | 6.15 / 11.3 | — | 3.79 | 0.05 | 0 |
| sqlite_bkrepl | 20 | 0.00 / 0.00 | 15.6 / 33.8 | — | 3.70 | 0.04 | 0 |
| rqlite (weak reads, the default) | 1 | 0.00 / 0.00 | 0.12 / 0.53 | — | 0.27 | 0.13 | 0 |
| rqlite (weak reads, the default) | 5 | 0.00 / 0.00 | 5.57 / 7.25 | — | 5.15 | 2.59 | 0 |
| rqlite (weak reads, the default) | 10 | 0.00 / 0.00 | 5.48 / 8.35 | — | 4.98 | 2.45 | 0 |
| rqlite (weak reads, the default) | 20 | 0.00 / 0.00 | 9.42 / 19.8 | — | 4.75 | 2.39 | 0 |
| dqlite | 1 | 0.00 / 0.00 | 0.10 / 0.12 | — | 0.15 | 0.04 | 0 |
| dqlite | 5 | 0.00 / 0.00 | 44.6 / 393 | — | 4.94 | 2.46 | 0 |
| dqlite | 10 | 0.00 / 0.00 | 95.4 / 1017 | — | 5.53 | 2.68 | 0 |
| dqlite | 20 | 0.00 / 0.00 | 234 / 1780 | — | 5.97 | 2.66 | 0 |
| LiteFS (Consul lease, async replicas) | 1 | 0.00 / 0.00 | 0.48 / 0.62 | — | 0.69 | 0.14 | 0 |
| LiteFS (Consul lease, async replicas) | 5 | 0.00 / 0.00 | 3.15 / 86.7 | — | 3.04 | 0.15 | 0 |
| LiteFS (Consul lease, async replicas) | 10 | 0.00 / 0.00 | 6.16 / 243 | — | 3.16 | 0.15 | 0 |
| LiteFS (Consul lease, async replicas) | 20 | 0.00 / 0.00 | 47.7 / 495 | — | 3.14 | 0.15 | 0 |
| libSQL sqld (fixed primary, async replicas) | 1 | 0.00 / 0.00 | 0.30 / 0.42 | — | 0.31 | 0.29 | 0 |
| libSQL sqld (fixed primary, async replicas) | 5 | 0.00 / 0.00 | 13.7 / 16.2 | — | 5.82 | 0.37 | 0 |
| libSQL sqld (fixed primary, async replicas) | 10 | 0.00 / 0.00 | 25.3 / 35.7 | — | 6.29 | 0.41 | 0 |
| libSQL sqld (fixed primary, async replicas) | 20 | 0.00 / 0.00 | 53.1 / 91.3 | — | 6.67 | 0.41 | 0 |
| Bedrock (async commit) | 1 | 0.00 / 0.00 | 0.12 / 0.15 | — | 0.13 | 0.10 | 0 |
| Bedrock (async commit) | 5 | 0.00 / 0.00 | 2.60 / 3.87 | — | 3.17 | 0.23 | 0 |
| Bedrock (async commit) | 10 | 0.00 / 0.00 | 4.41 / 10.2 | — | 3.04 | 0.21 | 0 |
| Bedrock (async commit) | 20 | 0.00 / 0.00 | 13.1 / 47.1 | — | 2.94 | 0.15 | 0 |
| etcd (key-value, linearizable reads) | 1 | 0.00 / 0.00 | 0.14 / 0.25 | — | 0.15 | 0.15 | 0 |
| etcd (key-value, linearizable reads) | 5 | 0.00 / 0.00 | 4.71 / 5.52 | — | 5.27 | 6.16 | 0 |
| etcd (key-value, linearizable reads) | 10 | 0.00 / 0.00 | 4.75 / 5.71 | — | 5.66 | 5.95 | 0 |
| etcd (key-value, linearizable reads) | 20 | 0.00 / 0.00 | 6.87 / 10.9 | — | 5.14 | 5.24 | 0 |



## Replication bandwidth

| system | nodes | node↔node bytes per write | per read | all cross-host bytes per write | peak replication traffic |
|---|---|---|---|---|---|
| PostgreSQL (3 Patroni + async replicas) | 1 | 0 B | 0 B | 0 B | 0.0 MB/s |
| PostgreSQL (3 Patroni + async replicas) | 5 | 2.1 KB | 19 B | 2.3 KB | 5.8 MB/s |
| PostgreSQL (3 Patroni + async replicas) | 10 | 4.3 KB | 47 B | 4.5 KB | 22.4 MB/s |
| PostgreSQL (3 Patroni + async replicas) | 20 | 6.4 KB | 33 B | 6.6 KB | 57.1 MB/s |
| sqlite_bkrepl | 1 | 0 B | 0 B | 0 B | 0.0 MB/s |
| sqlite_bkrepl | 5 | 2.3 KB | 15 B | 2.3 KB | 6.3 MB/s |
| sqlite_bkrepl | 10 | 4.2 KB | 57 B | 4.2 KB | 12.9 MB/s |
| sqlite_bkrepl | 20 | 8.3 KB | 70 B | 8.3 KB | 20.8 MB/s |
| rqlite (weak reads, the default) | 1 | 0 B | 0 B | 0 B | 0.0 MB/s |
| rqlite (weak reads, the default) | 5 | 1.5 KB | 144 B | 1.5 KB | 3.0 MB/s |
| rqlite (weak reads, the default) | 10 | 2.5 KB | 275 B | 2.5 KB | 9.2 MB/s |
| rqlite (weak reads, the default) | 20 | 4.2 KB | 465 B | 4.2 KB | 17.3 MB/s |
| dqlite | 1 | 0 B | 0 B | 0 B | 0.0 MB/s |
| dqlite | 5 | 21 KB | 5 B | 22 KB | 6.9 MB/s |
| dqlite | 10 | 52 KB | 0 B | 57 KB | 15.6 MB/s |
| dqlite | 20 | 185 KB | 0 B | 195 KB | 35.8 MB/s |
| LiteFS (Consul lease, async replicas) | 1 | 0 B | 0 B | 3 B | 0.0 MB/s |
| LiteFS (Consul lease, async replicas) | 5 | 17 KB | 0 B | 17 KB | 20.9 MB/s |
| LiteFS (Consul lease, async replicas) | 10 | 37 KB | 3 B | 38 KB | 35.7 MB/s |
| LiteFS (Consul lease, async replicas) | 20 | 78 KB | 0 B | 79 KB | 44.7 MB/s |
| libSQL sqld (fixed primary, async replicas) | 1 | 0 B | 0 B | 0 B | 0.0 MB/s |
| libSQL sqld (fixed primary, async replicas) | 5 | 18 KB | 6 B | 18 KB | 14.5 MB/s |
| libSQL sqld (fixed primary, async replicas) | 10 | 39 KB | 0 B | 39 KB | 32.3 MB/s |
| libSQL sqld (fixed primary, async replicas) | 20 | 83 KB | 0 B | 83 KB | 61.8 MB/s |
| Bedrock (async commit) | 1 | 0 B | 0 B | 0 B | 0.0 MB/s |
| Bedrock (async commit) | 5 | 1.9 KB | 11 B | 1.9 KB | 16.6 MB/s |
| Bedrock (async commit) | 10 | 4.4 KB | 0 B | 4.4 KB | 20.9 MB/s |
| Bedrock (async commit) | 20 | 8.9 KB | 0 B | 8.9 KB | 25.3 MB/s |
| etcd (key-value, linearizable reads) | 1 | 0 B | 0 B | 0 B | 0.0 MB/s |
| etcd (key-value, linearizable reads) | 5 | 1.7 KB | 1.3 KB | 1.7 KB | 4.1 MB/s |
| etcd (key-value, linearizable reads) | 10 | 4.2 KB | 2.8 KB | 4.2 KB | 17.5 MB/s |
| etcd (key-value, linearizable reads) | 20 | 4.4 KB | 6.0 KB | 4.4 KB | 28.1 MB/s |



## Fault tests

| scenario | check | PostgreSQL (3 Patroni + async replicas) | sqlite_bkrepl | rqlite (weak reads, the default) | dqlite | LiteFS (Consul lease, async replicas) | libSQL sqld (fixed primary, async replicas) | Bedrock (async commit) | etcd (key-value, linearizable reads) |
|---|---|---|---|---|---|---|---|---|---|
| concurrent-writes | writes acknowledged | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| concurrent-writes | replicas identical | ✅ | ✅ | ✅ | ⓘ | ✅ | ✅ | ✅ | ✅ |
| concurrent-writes | no acknowledged write lost | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| concurrent-writes | no phantom rows | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| concurrent-writes | counter within acknowledged bounds | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| stale-reads-healthy | read after acknowledged write (other nodes) | ⓘ | ✅ | ⓘ | ✅ | ⓘ | ⓘ | ⓘ | ⓘ |
| leader-kill | new leader elected | ✅ | ✅ | ✅ | ✅ | ✅ | ❌ | ✅ | ✅ |
| leader-kill | replicas identical | ✅ | ✅ | ✅ | ⓘ | ✅ | ✅ | ❌ | ✅ |
| leader-kill | no acknowledged write lost | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ❌ | ✅ |
| leader-kill | no phantom rows | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| leader-kill | counter within acknowledged bounds | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ❌ | ✅ |
| partition-leader-minority | majority side elects a leader | ✅ | ✅ | ✅ | ✅ | ❌ | ❌ | ✅ | ✅ |
| partition-leader-minority | minority-side reads after the majority moved on | ⓘ | ✅ | ⓘ | ✅ | ⓘ | ⓘ | ⓘ | ✅ |
| partition-leader-minority | minority side acknowledges no writes | ✅ | ✅ | ✅ | ✅ | ❌ | ❌ | ❌ | ✅ |
| partition-leader-minority | replicas identical | ✅ | ✅ | ✅ | ⓘ | ✅ | ✅ | ✅ | ✅ |
| partition-leader-minority | no acknowledged write lost | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| partition-leader-minority | no phantom rows | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| partition-leader-minority | counter within acknowledged bounds | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| isolated-server | isolated node's reads | ⓘ | ✅ | ✅ | ✅ | ⓘ | ⓘ | ⓘ | ✅ |
| isolated-server | isolated node acknowledges no writes | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| isolated-server | rest of cluster keeps writing | ❌ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| isolated-server | replicas identical | ✅ | ✅ | ✅ | ⓘ | ✅ | ✅ | ❌ | ✅ |
| isolated-server | no acknowledged write lost | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| isolated-server | no phantom rows | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| isolated-server | counter within acknowledged bounds | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| isolated-client | cut-off client gets no acknowledgements | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| isolated-client | client recovers after heal | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ❌ | ✅ |
| isolated-client | replicas identical | ✅ | ✅ | ✅ | ⓘ | ✅ | ✅ | ❌ | ✅ |
| isolated-client | no acknowledged write lost | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| isolated-client | no phantom rows | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| isolated-client | counter within acknowledged bounds | ✅ | ✅ | ❌ | ✅ | ✅ | ✅ | ✅ | ✅ |



## Fault test details

**PostgreSQL (3 Patroni + async replicas)** (3 nodes; reads: local hot standby (async apply; may be stale); writes on the Patroni primary)

- `PASS` concurrent-writes / writes acknowledged: acked=1130 attempted=1130 errors=map[]
- `PASS` concurrent-writes / replicas identical: map[0:679b722d6c90 1:679b722d6c90 2:679b722d6c90]
- `PASS` concurrent-writes / no acknowledged write lost: acked=1130 lost=0 [] (attempted=1130, rows=1130)
- `PASS` concurrent-writes / no phantom rows: phantoms=0
- `PASS` concurrent-writes / counter within acknowledged bounds: counter=1130 expected in [1130, 1130]
- `INFO` stale-reads-healthy / read after acknowledged write (other nodes): reads=200 stale=0 max-lag=0s errors=0 (claim: none)
- `PASS` leader-kill / new leader elected: n2 -> n0; longest write outage 20.195s
- `PASS` leader-kill / replicas identical: map[0:f91fa1225028 1:f91fa1225028 2:f91fa1225028]
- `PASS` leader-kill / no acknowledged write lost: acked=23120 lost=0 [] (attempted=25805, rows=24252)
- `PASS` leader-kill / no phantom rows: phantoms=0
- `PASS` leader-kill / counter within acknowledged bounds: counter=24250 expected in [24249, 24250]
- `PASS` partition-leader-minority / majority side elects a leader: n1 after 25.906s
- `INFO` partition-leader-minority / minority-side reads after the majority moved on: served=203 (of which >300ms after cut: 190) refused=0
- `PASS` partition-leader-minority / minority side acknowledges no writes: acks from minority-side clients during the partition: 0
- `PASS` partition-leader-minority / replicas identical: map[0:e219eb5ac811 1:e219eb5ac811 2:e219eb5ac811]
- `PASS` partition-leader-minority / no acknowledged write lost: acked=45872 lost=0 [] (attempted=48143, rows=70125)
- `PASS` partition-leader-minority / no phantom rows: phantoms=0
- `PASS` partition-leader-minority / counter within acknowledged bounds: counter=70122 expected in [70120, 70122]
- `INFO` isolated-server / isolated node's reads: served=137 (started >300ms after isolation: 125; last served read started 3.975s after) refused=0; cut took 39ms to install
- `PASS` isolated-server / isolated node acknowledges no writes: acks: 0
- `FAIL` isolated-server / rest of cluster keeps writing: longest write outage 4s
- `PASS` isolated-server / replicas identical: map[0:df0a7e04ffc3 1:df0a7e04ffc3 2:df0a7e04ffc3]
- `PASS` isolated-server / no acknowledged write lost: acked=744 lost=0 [] (attempted=744, rows=70869)
- `PASS` isolated-server / no phantom rows: phantoms=0
- `PASS` isolated-server / counter within acknowledged bounds: counter=70866 expected in [70866, 70866]
- `PASS` isolated-client / cut-off client gets no acknowledgements: acks while isolated: 0
- `PASS` isolated-client / client recovers after heal: acks after heal: 368; acked=1221 attempted=1221 errors=map[]
- `PASS` isolated-client / replicas identical: map[0:bc0ea3005865 1:bc0ea3005865 2:bc0ea3005865]
- `PASS` isolated-client / no acknowledged write lost: acked=1221 lost=0 [] (attempted=1221, rows=72090)
- `PASS` isolated-client / no phantom rows: phantoms=0
- `PASS` isolated-client / counter within acknowledged bounds: counter=72087 expected in [72087, 72087]

**sqlite_bkrepl** (5 nodes; reads: local read under leader lease (bounded staleness ≤ 2 heartbeats))

- `PASS` concurrent-writes / writes acknowledged: acked=2349 attempted=2349 errors=map[]
- `PASS` concurrent-writes / replicas identical: map[0:2261b7afe069 1:2261b7afe069 2:2261b7afe069 3:2261b7afe069 4:2261b7afe069]
- `PASS` concurrent-writes / no acknowledged write lost: acked=2349 lost=0 [] (attempted=2349, rows=2349)
- `PASS` concurrent-writes / no phantom rows: phantoms=0
- `PASS` concurrent-writes / counter within acknowledged bounds: counter=2349 expected in [2349, 2349]
- `PASS` stale-reads-healthy / read after acknowledged write (other nodes): reads=400 stale=400 max-lag=3ms errors=0 (claim: bounded)
- `PASS` leader-kill / new leader elected: n0 -> n2; longest write outage 604ms
- `PASS` leader-kill / replicas identical: map[0:93eaa1872c4a 1:93eaa1872c4a 2:93eaa1872c4a 3:93eaa1872c4a 4:93eaa1872c4a]
- `PASS` leader-kill / no acknowledged write lost: acked=1847 lost=0 [] (attempted=1848, rows=4197)
- `PASS` leader-kill / no phantom rows: phantoms=0
- `PASS` leader-kill / counter within acknowledged bounds: counter=4196 expected in [4196, 4196]
- `PASS` partition-leader-minority / majority side elects a leader: n2 -> n4 after 526ms
- `PASS` partition-leader-minority / minority-side reads after the majority moved on: served=8 (of which >300ms after cut: 0) refused=5
- `PASS` partition-leader-minority / minority side acknowledges no writes: acks from minority-side clients during the partition: 0
- `PASS` partition-leader-minority / replicas identical: map[0:6b68f1e36bb6 1:6b68f1e36bb6 2:6b68f1e36bb6 3:6b68f1e36bb6 4:6b68f1e36bb6]
- `PASS` partition-leader-minority / no acknowledged write lost: acked=5324 lost=0 [] (attempted=5326, rows=9521)
- `PASS` partition-leader-minority / no phantom rows: phantoms=0
- `PASS` partition-leader-minority / counter within acknowledged bounds: counter=9520 expected in [9520, 9520]
- `PASS` isolated-server / isolated node's reads: served=5 (started >300ms after isolation: 0; last served read started 82ms after) refused=4; cut took 28ms to install
- `PASS` isolated-server / isolated node acknowledges no writes: acks: 0
- `PASS` isolated-server / rest of cluster keeps writing: longest write outage 8ms
- `PASS` isolated-server / replicas identical: map[0:3c90bef46bef 1:3c90bef46bef 2:3c90bef46bef 3:3c90bef46bef 4:3c90bef46bef]
- `PASS` isolated-server / no acknowledged write lost: acked=4232 lost=0 [] (attempted=4233, rows=13754)
- `PASS` isolated-server / no phantom rows: phantoms=0
- `PASS` isolated-server / counter within acknowledged bounds: counter=13752 expected in [13752, 13752]
- `PASS` isolated-client / cut-off client gets no acknowledgements: acks while isolated: 0
- `PASS` isolated-client / client recovers after heal: acks after heal: 332; acked=1507 attempted=1507 errors=map[]
- `PASS` isolated-client / replicas identical: map[0:1b74d9426bd1 1:1b74d9426bd1 2:1b74d9426bd1 3:1b74d9426bd1 4:1b74d9426bd1]
- `PASS` isolated-client / no acknowledged write lost: acked=1507 lost=0 [] (attempted=1507, rows=15261)
- `PASS` isolated-client / no phantom rows: phantoms=0
- `PASS` isolated-client / counter within acknowledged bounds: counter=15259 expected in [15259, 15259]

**rqlite (weak reads, the default)** (5 nodes; reads: read on the leader after a local leadership check (default))

- `PASS` concurrent-writes / writes acknowledged: acked=1445 attempted=1445 errors=map[]
- `PASS` concurrent-writes / replicas identical: map[0:7f24a8319dc9 1:7f24a8319dc9 2:7f24a8319dc9 3:7f24a8319dc9 4:7f24a8319dc9]
- `PASS` concurrent-writes / no acknowledged write lost: acked=1445 lost=0 [] (attempted=1445, rows=1445)
- `PASS` concurrent-writes / no phantom rows: phantoms=0
- `PASS` concurrent-writes / counter within acknowledged bounds: counter=1445 expected in [1445, 1445]
- `INFO` stale-reads-healthy / read after acknowledged write (other nodes): reads=400 stale=0 max-lag=0s errors=0 (claim: weak)
- `PASS` leader-kill / new leader elected: n0 -> n2; longest write outage 2.334s
- `PASS` leader-kill / replicas identical: map[0:4240b95869bb 1:4240b95869bb 2:4240b95869bb 3:4240b95869bb 4:4240b95869bb]
- `PASS` leader-kill / no acknowledged write lost: acked=1293 lost=0 [] (attempted=1906, rows=2739)
- `PASS` leader-kill / no phantom rows: phantoms=0
- `PASS` leader-kill / counter within acknowledged bounds: counter=2738 expected in [2737, 2738]
- `PASS` partition-leader-minority / majority side elects a leader: n4 after 1.393s
- `INFO` partition-leader-minority / minority-side reads after the majority moved on: served=20 (of which >300ms after cut: 8) refused=188
- `PASS` partition-leader-minority / minority side acknowledges no writes: acks from minority-side clients during the partition: 0
- `PASS` partition-leader-minority / replicas identical: map[0:26cec11fa989 1:26cec11fa989 2:26cec11fa989 3:26cec11fa989 4:26cec11fa989]
- `PASS` partition-leader-minority / no acknowledged write lost: acked=1625 lost=0 [] (attempted=2137, rows=4364)
- `PASS` partition-leader-minority / no phantom rows: phantoms=0
- `PASS` partition-leader-minority / counter within acknowledged bounds: counter=4360 expected in [4360, 4363]
- `PASS` isolated-server / isolated node's reads: served=0 (started >300ms after isolation: 0; last served read started 0s after) refused=1; cut took 38ms to install
- `PASS` isolated-server / isolated node acknowledges no writes: acks: 0
- `PASS` isolated-server / rest of cluster keeps writing: longest write outage 8ms
- `PASS` isolated-server / replicas identical: map[0:0914a66a5998 1:0914a66a5998 2:0914a66a5998 3:0914a66a5998 4:0914a66a5998]
- `PASS` isolated-server / no acknowledged write lost: acked=5239 lost=0 [] (attempted=5247, rows=9603)
- `PASS` isolated-server / no phantom rows: phantoms=0
- `PASS` isolated-server / counter within acknowledged bounds: counter=9598 expected in [9598, 9599]
- `PASS` isolated-client / cut-off client gets no acknowledgements: acks while isolated: 0
- `PASS` isolated-client / client recovers after heal: acks after heal: 242; acked=1049 attempted=1049 errors=map[]
- `PASS` isolated-client / replicas identical: map[0:00319ef42b33 1:00319ef42b33 2:00319ef42b33 3:00319ef42b33 4:00319ef42b33]
- `PASS` isolated-client / no acknowledged write lost: acked=1049 lost=0 [] (attempted=1049, rows=10652)
- `PASS` isolated-client / no phantom rows: phantoms=0
- `FAIL` isolated-client / counter within acknowledged bounds: counter=10648 expected in [10647, 10647]

**dqlite** (5 nodes; reads: all queries on the leader)

- `PASS` concurrent-writes / writes acknowledged: acked=466 attempted=466 errors=map[]
- `INFO` concurrent-writes / replicas identical: replica copies not readable individually; checked through the leader only
- `PASS` concurrent-writes / no acknowledged write lost: acked=466 lost=0 [] (attempted=466, rows=466)
- `PASS` concurrent-writes / no phantom rows: phantoms=0
- `PASS` concurrent-writes / counter within acknowledged bounds: counter=466 expected in [466, 466]
- `PASS` stale-reads-healthy / read after acknowledged write (other nodes): reads=400 stale=0 max-lag=0s errors=0 (claim: linearizable)
- `PASS` leader-kill / new leader elected: n0 -> n2; longest write outage 5.629s
- `INFO` leader-kill / replicas identical: replica copies not readable individually; checked through the leader only
- `PASS` leader-kill / no acknowledged write lost: acked=414 lost=0 [] (attempted=415, rows=880)
- `PASS` leader-kill / no phantom rows: phantoms=0
- `PASS` leader-kill / counter within acknowledged bounds: counter=876 expected in [876, 880]
- `PASS` partition-leader-minority / majority side elects a leader: n4 after 9.153s
- `PASS` partition-leader-minority / minority-side reads after the majority moved on: served=0 (of which >300ms after cut: 0) refused=1
- `PASS` partition-leader-minority / minority side acknowledges no writes: acks from minority-side clients during the partition: 0
- `INFO` partition-leader-minority / replicas identical: replica copies not readable individually; checked through the leader only
- `PASS` partition-leader-minority / no acknowledged write lost: acked=352 lost=0 [] (attempted=353, rows=1232)
- `PASS` partition-leader-minority / no phantom rows: phantoms=0
- `PASS` partition-leader-minority / counter within acknowledged bounds: counter=1224 expected in [1224, 1228]
- `PASS` isolated-server / isolated node's reads: served=0 (started >300ms after isolation: 0; last served read started 0s after) refused=1; cut took 52ms to install
- `PASS` isolated-server / isolated node acknowledges no writes: acks: 0
- `PASS` isolated-server / rest of cluster keeps writing: longest write outage 35ms
- `INFO` isolated-server / replicas identical: replica copies not readable individually; checked through the leader only
- `PASS` isolated-server / no acknowledged write lost: acked=1171 lost=0 [] (attempted=1171, rows=2403)
- `PASS` isolated-server / no phantom rows: phantoms=0
- `PASS` isolated-server / counter within acknowledged bounds: counter=2395 expected in [2395, 2395]
- `PASS` isolated-client / cut-off client gets no acknowledgements: acks while isolated: 0
- `PASS` isolated-client / client recovers after heal: acks after heal: 186; acked=678 attempted=678 errors=map[]
- `INFO` isolated-client / replicas identical: replica copies not readable individually; checked through the leader only
- `PASS` isolated-client / no acknowledged write lost: acked=678 lost=0 [] (attempted=678, rows=3081)
- `PASS` isolated-client / no phantom rows: phantoms=0
- `PASS` isolated-client / counter within acknowledged bounds: counter=3073 expected in [3073, 3073]

**LiteFS (Consul lease, async replicas)** (5 nodes; reads: local read on the client's replica (async replication; may be stale); writes on the lease-holding primary)

- `PASS` concurrent-writes / writes acknowledged: acked=1690 attempted=1690 errors=map[]
- `PASS` concurrent-writes / replicas identical: map[0:45d888999c0a 1:45d888999c0a 2:45d888999c0a 3:45d888999c0a 4:45d888999c0a]
- `PASS` concurrent-writes / no acknowledged write lost: acked=1690 lost=0 [] (attempted=1690, rows=1690)
- `PASS` concurrent-writes / no phantom rows: phantoms=0
- `PASS` concurrent-writes / counter within acknowledged bounds: counter=1690 expected in [1690, 1690]
- `INFO` stale-reads-healthy / read after acknowledged write (other nodes): reads=400 stale=368 max-lag=4ms errors=0 (claim: )
- `PASS` leader-kill / new leader elected: n0 -> n3; longest write outage 16.484s
- `PASS` leader-kill / replicas identical: map[0:81684dc582ad 1:81684dc582ad 2:81684dc582ad 3:81684dc582ad 4:81684dc582ad]
- `PASS` leader-kill / no acknowledged write lost: acked=1751 lost=0 [] (attempted=5376, rows=3441)
- `PASS` leader-kill / no phantom rows: phantoms=0
- `PASS` leader-kill / counter within acknowledged bounds: counter=3438 expected in [3438, 3441]
- `FAIL` partition-leader-minority / majority side elects a leader: n3 -> n-1 after 1m0.004s
- `INFO` partition-leader-minority / minority-side reads after the majority moved on: served=238 (of which >300ms after cut: 223) refused=0
- `FAIL` partition-leader-minority / minority side acknowledges no writes: acks from minority-side clients during the partition: 3556
- `PASS` partition-leader-minority / replicas identical: map[0:211d79b6ad16 1:211d79b6ad16 2:211d79b6ad16 3:211d79b6ad16 4:211d79b6ad16]
- `PASS` partition-leader-minority / no acknowledged write lost: acked=17613 lost=0 [] (attempted=26600, rows=21056)
- `PASS` partition-leader-minority / no phantom rows: phantoms=0
- `PASS` partition-leader-minority / counter within acknowledged bounds: counter=21049 expected in [21048, 21051]
- `INFO` isolated-server / isolated node's reads: served=194 (started >300ms after isolation: 179; last served read started 3.996s after) refused=0; cut took 33ms to install
- `PASS` isolated-server / isolated node acknowledges no writes: acks: 0
- `PASS` isolated-server / rest of cluster keeps writing: longest write outage 10ms
- `PASS` isolated-server / replicas identical: map[0:2b2e8f2a86b9 1:2b2e8f2a86b9 2:2b2e8f2a86b9 3:2b2e8f2a86b9 4:2b2e8f2a86b9]
- `PASS` isolated-server / no acknowledged write lost: acked=3825 lost=0 [] (attempted=3825, rows=24881)
- `PASS` isolated-server / no phantom rows: phantoms=0
- `PASS` isolated-server / counter within acknowledged bounds: counter=24874 expected in [24874, 24874]
- `PASS` isolated-client / cut-off client gets no acknowledgements: acks while isolated: 0
- `PASS` isolated-client / client recovers after heal: acks after heal: 658; acked=2171 attempted=2171 errors=map[]
- `PASS` isolated-client / replicas identical: map[0:8d37193e8d1d 1:8d37193e8d1d 2:8d37193e8d1d 3:8d37193e8d1d 4:8d37193e8d1d]
- `PASS` isolated-client / no acknowledged write lost: acked=2171 lost=0 [] (attempted=2171, rows=27052)
- `PASS` isolated-client / no phantom rows: phantoms=0
- `PASS` isolated-client / counter within acknowledged bounds: counter=27045 expected in [27045, 27045]

**libSQL sqld (fixed primary, async replicas)** (5 nodes; reads: local read on the client's replica (async replication; may be stale); writes forwarded to the fixed primary)

- `PASS` concurrent-writes / writes acknowledged: acked=1212 attempted=1212 errors=map[]
- `PASS` concurrent-writes / replicas identical: map[0:80a1924ae954 1:80a1924ae954 2:80a1924ae954 3:80a1924ae954 4:80a1924ae954]
- `PASS` concurrent-writes / no acknowledged write lost: acked=1212 lost=0 [] (attempted=1212, rows=1212)
- `PASS` concurrent-writes / no phantom rows: phantoms=0
- `PASS` concurrent-writes / counter within acknowledged bounds: counter=1212 expected in [1212, 1212]
- `INFO` stale-reads-healthy / read after acknowledged write (other nodes): reads=400 stale=400 max-lag=5ms errors=0 (claim: )
- `FAIL` leader-kill / new leader elected: n0 -> n-1; longest write outage 1m10.187s
- `PASS` leader-kill / replicas identical: map[0:442b1e4e1b3d 1:442b1e4e1b3d 2:442b1e4e1b3d 3:442b1e4e1b3d 4:442b1e4e1b3d]
- `PASS` leader-kill / no acknowledged write lost: acked=403 lost=0 [] (attempted=2950, rows=1615)
- `PASS` leader-kill / no phantom rows: phantoms=0
- `PASS` leader-kill / counter within acknowledged bounds: counter=1614 expected in [1614, 1615]
- `FAIL` partition-leader-minority / majority side elects a leader: n0 after 1m0.016s
- `INFO` partition-leader-minority / minority-side reads after the majority moved on: served=241 (of which >300ms after cut: 226) refused=0
- `FAIL` partition-leader-minority / minority side acknowledges no writes: acks from minority-side clients during the partition: 6182
- `PASS` partition-leader-minority / replicas identical: map[0:d8e7a1375c13 1:d8e7a1375c13 2:d8e7a1375c13 3:d8e7a1375c13 4:d8e7a1375c13]
- `PASS` partition-leader-minority / no acknowledged write lost: acked=89444 lost=0 [] (attempted=89465, rows=91059)
- `PASS` partition-leader-minority / no phantom rows: phantoms=0
- `PASS` partition-leader-minority / counter within acknowledged bounds: counter=91058 expected in [91058, 91058]
- `INFO` isolated-server / isolated node's reads: served=181 (started >300ms after isolation: 167; last served read started 3.995s after) refused=0; cut took 45ms to install
- `PASS` isolated-server / isolated node acknowledges no writes: acks: 0
- `PASS` isolated-server / rest of cluster keeps writing: longest write outage 7ms
- `PASS` isolated-server / replicas identical: map[0:f08e42d4d78a 1:f08e42d4d78a 2:f08e42d4d78a 3:f08e42d4d78a 4:f08e42d4d78a]
- `PASS` isolated-server / no acknowledged write lost: acked=3193 lost=0 [] (attempted=3193, rows=94252)
- `PASS` isolated-server / no phantom rows: phantoms=0
- `PASS` isolated-server / counter within acknowledged bounds: counter=94251 expected in [94251, 94251]
- `PASS` isolated-client / cut-off client gets no acknowledgements: acks while isolated: 0
- `PASS` isolated-client / client recovers after heal: acks after heal: 206; acked=801 attempted=801 errors=map[]
- `PASS` isolated-client / replicas identical: map[0:d9b2e58a3fa3 1:d9b2e58a3fa3 2:d9b2e58a3fa3 3:d9b2e58a3fa3 4:d9b2e58a3fa3]
- `PASS` isolated-client / no acknowledged write lost: acked=801 lost=0 [] (attempted=801, rows=95053)
- `PASS` isolated-client / no phantom rows: phantoms=0
- `PASS` isolated-client / counter within acknowledged bounds: counter=95052 expected in [95052, 95052]

**Bedrock (async commit)** (5 nodes; reads: local read on the client's node (async replication; may be stale); writes escalated to the leader)

- `PASS` concurrent-writes / writes acknowledged: acked=8882 attempted=8886 errors=map[402 Bad query:4]
- `PASS` concurrent-writes / replicas identical: map[0:4cb3830fa1d0 1:4cb3830fa1d0 2:4cb3830fa1d0 3:4cb3830fa1d0 4:4cb3830fa1d0]
- `PASS` concurrent-writes / no acknowledged write lost: acked=8882 lost=0 [] (attempted=8886, rows=8882)
- `PASS` concurrent-writes / no phantom rows: phantoms=0
- `PASS` concurrent-writes / counter within acknowledged bounds: counter=8882 expected in [8882, 8882]
- `INFO` stale-reads-healthy / read after acknowledged write (other nodes): reads=400 stale=400 max-lag=45ms errors=0 (claim: )
- `PASS` leader-kill / new leader elected: n0 -> n1; longest write outage 56ms
- `FAIL` leader-kill / replicas identical: map[0:ERR 1:0368324ba259 2:0368324ba259 3:0368324ba259 4:0368324ba259]
- `FAIL` leader-kill / no acknowledged write lost: acked=9840 lost=3 [leaderkill2-w0-2373 leaderkill2-w0-2375 leaderkill2-w0-2374] (attempted=9943, rows=19019)
- `PASS` leader-kill / no phantom rows: phantoms=0
- `FAIL` leader-kill / counter within acknowledged bounds: counter=19016 expected in [19018, 19022]
- `PASS` partition-leader-minority / majority side elects a leader: n2 after 30.389s
- `INFO` partition-leader-minority / minority-side reads after the majority moved on: served=245 (of which >300ms after cut: 230) refused=0
- `FAIL` partition-leader-minority / minority side acknowledges no writes: acks from minority-side clients during the partition: 15274
- `PASS` partition-leader-minority / replicas identical: map[0:db1f4d51e5bc 1:db1f4d51e5bc 2:db1f4d51e5bc 3:db1f4d51e5bc 4:db1f4d51e5bc]
- `PASS` partition-leader-minority / no acknowledged write lost: acked=119602 lost=0 [] (attempted=119609, rows=128484)
- `PASS` partition-leader-minority / no phantom rows: phantoms=0
- `PASS` partition-leader-minority / counter within acknowledged bounds: counter=128479 expected in [128479, 128484]
- `INFO` isolated-server / isolated node's reads: served=195 (started >300ms after isolation: 180; last served read started 3.984s after) refused=0; cut took 42ms to install
- `PASS` isolated-server / isolated node acknowledges no writes: acks: 0
- `PASS` isolated-server / rest of cluster keeps writing: longest write outage 2ms
- `FAIL` isolated-server / replicas identical: map[0:337fae14b924 1:ERR 2:337fae14b924 3:337fae14b924 4:337fae14b924]
- `PASS` isolated-server / no acknowledged write lost: acked=18901 lost=0 [] (attempted=18901, rows=147385)
- `PASS` isolated-server / no phantom rows: phantoms=0
- `PASS` isolated-server / counter within acknowledged bounds: counter=147380 expected in [147380, 147380]
- `PASS` isolated-client / cut-off client gets no acknowledgements: acks while isolated: 0
- `FAIL` isolated-client / client recovers after heal: acks after heal: 0; acked=0 attempted=542 errors=map[dial tcp 127.0.2.1:0->127.0.1.2:8888: connect: connection re:208 dial tcp 127.0.3.2:0->127.0.1.2:8888: connect: connection re:334]
- `FAIL` isolated-client / replicas identical: map[0:337fae14b924 1:ERR 2:337fae14b924 3:337fae14b924 4:337fae14b924]
- `PASS` isolated-client / no acknowledged write lost: acked=0 lost=0 [] (attempted=542, rows=147385)
- `PASS` isolated-client / no phantom rows: phantoms=0
- `PASS` isolated-client / counter within acknowledged bounds: counter=147380 expected in [147380, 147380]

**etcd (key-value, linearizable reads)** (5 nodes; reads: linearizable read on the client's node (ReadIndex round to the leader))

- `PASS` concurrent-writes / writes acknowledged: acked=506 attempted=506 errors=map[]
- `PASS` concurrent-writes / replicas identical: map[0:01a8cd66d437ab84 1:01a8cd66d437ab84 2:01a8cd66d437ab84 3:01a8cd66d437ab84 4:01a8cd66d437ab84]
- `PASS` concurrent-writes / no acknowledged write lost: acked=506 lost=0 [] (attempted=506, rows=506)
- `PASS` concurrent-writes / no phantom rows: phantoms=0
- `PASS` concurrent-writes / counter within acknowledged bounds: counter=506 expected in [506, 506]
- `INFO` stale-reads-healthy / read after acknowledged write (other nodes): reads=400 stale=0 max-lag=0s errors=0 (claim: )
- `PASS` leader-kill / new leader elected: n3 -> n1; longest write outage 4.011s
- `PASS` leader-kill / replicas identical: map[0:fc16114ed8196fc7 1:fc16114ed8196fc7 2:fc16114ed8196fc7 3:fc16114ed8196fc7 4:fc16114ed8196fc7]
- `PASS` leader-kill / no acknowledged write lost: acked=453 lost=0 [] (attempted=599, rows=959)
- `PASS` leader-kill / no phantom rows: phantoms=0
- `PASS` leader-kill / counter within acknowledged bounds: counter=957 expected in [957, 959]
- `PASS` partition-leader-minority / majority side elects a leader: n3 after 1.924s
- `PASS` partition-leader-minority / minority-side reads after the majority moved on: served=0 (of which >300ms after cut: 0) refused=1
- `PASS` partition-leader-minority / minority side acknowledges no writes: acks from minority-side clients during the partition: 0
- `PASS` partition-leader-minority / replicas identical: map[0:ee07f98436ec4285 1:ee07f98436ec4285 2:ee07f98436ec4285 3:ee07f98436ec4285 4:ee07f98436ec4285]
- `PASS` partition-leader-minority / no acknowledged write lost: acked=1872 lost=0 [] (attempted=1874, rows=2832)
- `PASS` partition-leader-minority / no phantom rows: phantoms=0
- `PASS` partition-leader-minority / counter within acknowledged bounds: counter=2824 expected in [2824, 2829]
- `PASS` isolated-server / isolated node's reads: served=0 (started >300ms after isolation: 0; last served read started 0s after) refused=1; cut took 44ms to install
- `PASS` isolated-server / isolated node acknowledges no writes: acks: 0
- `PASS` isolated-server / rest of cluster keeps writing: longest write outage 13ms
- `PASS` isolated-server / replicas identical: map[0:e3df3c89ef5b0d63 1:e3df3c89ef5b0d63 2:e3df3c89ef5b0d63 3:e3df3c89ef5b0d63 4:e3df3c89ef5b0d63]
- `PASS` isolated-server / no acknowledged write lost: acked=2004 lost=0 [] (attempted=2004, rows=4836)
- `PASS` isolated-server / no phantom rows: phantoms=0
- `PASS` isolated-server / counter within acknowledged bounds: counter=4827 expected in [4827, 4828]
- `PASS` isolated-client / cut-off client gets no acknowledgements: acks while isolated: 0
- `PASS` isolated-client / client recovers after heal: acks after heal: 131; acked=522 attempted=522 errors=map[]
- `PASS` isolated-client / replicas identical: map[0:56b876d25516ac5a 1:56b876d25516ac5a 2:56b876d25516ac5a 3:56b876d25516ac5a 4:56b876d25516ac5a]
- `PASS` isolated-client / no acknowledged write lost: acked=522 lost=0 [] (attempted=522, rows=5358)
- `PASS` isolated-client / no phantom rows: phantoms=0
- `PASS` isolated-client / counter within acknowledged bounds: counter=5349 expected in [5349, 5349]

