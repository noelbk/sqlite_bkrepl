## Throughput

**0% writes** — operations/s (reads · writes)

| system | 1 nodes | 5 nodes | 10 nodes | 20 nodes |
|---|---|---|---|---|
| PostgreSQL (3 Patroni + async replicas) | 22k (22k · 0) <small>[22k–23k]</small> | 76k (76k · 0) <small>[76k–77k]</small> | 109k (109k · 0) <small>[108k–110k]</small> | 192k (192k · 0) <small>[180k–203k]</small> |
| sqlite_bkrepl | 26k (26k · 0) <small>[25k–26k]</small> | 67k (67k · 0) <small>[67k–67k]</small> | 92k (92k · 0) <small>[87k–94k]</small> | 165k (165k · 0) <small>[146k–169k]</small> |
| rqlite (weak reads, the default) | 15k (15k · 0) <small>[14k–15k]</small> | 19k (19k · 0) <small>[19k–19k]</small> | 21k (21k · 0) <small>[21k–21k]</small> | 26k (26k · 0) <small>[24k–26k]</small> |
| dqlite | 28k (28k · 0) <small>[28k–28k]</small> | 37k (37k · 0) <small>[36k–37k]</small> | 45k (45k · 0) <small>[45k–46k]</small> | 61k (61k · 0) <small>[61k–61k]</small> |
| LiteFS (Consul lease, async replicas) | 6.9k (6.9k · 0) <small>[6.9k–6.9k]</small> | 17k (17k · 0) <small>[17k–17k]</small> | 34k (34k · 0) <small>[33k–34k]</small> | 64k (64k · 0) <small>[62k–64k]</small> |
| libSQL sqld (fixed primary, async replicas) | 3.4k (3.4k · 0) <small>[3.3k–3.4k]</small> | 10k (10k · 0) <small>[10k–10k]</small> | 12k (12k · 0) <small>[12k–13k]</small> | 12k (12k · 0) <small>[10k–12k]</small> |
| Bedrock (async commit) | 9.9k (9.9k · 0) <small>[9.8k–10.0k]</small> | 34k (34k · 0) <small>[34k–34k]</small> | 45k (45k · 0) <small>[44k–45k]</small> | 51k (51k · 0) <small>[48k–52k]</small> |
| etcd (key-value, linearizable reads) | 6.7k (6.7k · 0) <small>[6.6k–6.8k]</small> | 4.1k (4.1k · 0) <small>[4.1k–4.1k]</small> | 6.0k (6.0k · 0) <small>[6.0k–6.3k]</small> | 6.2k (6.2k · 0) <small>[6.0k–6.7k]</small> |

**5% writes** — operations/s (reads · writes)

| system | 1 nodes | 5 nodes | 10 nodes | 20 nodes |
|---|---|---|---|---|
| PostgreSQL (3 Patroni + async replicas) | 19k (18k · 974) <small>[19k–19k]</small> | 36k (35k · 1.8k) <small>[36k–37k]</small> | 54k (51k · 2.7k) <small>[53k–55k]</small> | 64k (61k · 3.2k) <small>[60k–73k]</small> |
| sqlite_bkrepl | 20k (19k · 992) <small>[20k–20k]</small> | 28k (27k · 1.4k) <small>[28k–29k]</small> | 32k (30k · 1.6k) <small>[28k–33k]</small> | 32k (31k · 1.6k) <small>[29k–33k]</small> |
| rqlite (weak reads, the default) | 11k (11k · 574) <small>[11k–12k]</small> | 12k (11k · 582) <small>[11k–12k]</small> | 14k (14k · 708) <small>[14k–14k]</small> | 16k (15k · 830) <small>[14k–17k]</small> |
| dqlite | 21k (20k · 1.1k) <small>[21k–21k]</small> | 13k (12k · 652) <small>[13k–13k]</small> | 12k (11k · 572) <small>[11k–12k]</small> | 6.8k (6.5k · 343) <small>[6.6k–6.9k]</small> |
| LiteFS (Consul lease, async replicas) | 5.2k (4.9k · 257) <small>[5.1k–5.2k]</small> | 8.0k (7.6k · 398) <small>[7.9k–8.0k]</small> | 7.8k (7.4k · 392) <small>[7.8k–7.9k]</small> | 5.5k (5.3k · 270) <small>[5.5k–5.7k]</small> |
| libSQL sqld (fixed primary, async replicas) | 3.2k (3.0k · 160) <small>[3.2k–3.3k]</small> | 7.6k (7.2k · 378) <small>[7.5k–7.8k]</small> | 8.5k (8.1k · 424) <small>[8.4k–8.6k]</small> | 6.9k (6.5k · 345) <small>[6.2k–7.3k]</small> |
| Bedrock (async commit) | 9.9k (9.4k · 494) <small>[9.8k–10.0k]</small> | 27k (25k · 1.3k) <small>[26k–27k]</small> | 31k (29k · 1.6k) <small>[31k–32k]</small> | 26k (25k · 1.3k) <small>[26k–29k]</small> |
| etcd (key-value, linearizable reads) | 6.4k (6.1k · 316) <small>[6.2k–6.4k]</small> | 3.9k (3.7k · 198) <small>[3.9k–4.0k]</small> | 5.6k (5.3k · 284) <small>[5.5k–5.8k]</small> | 5.2k (5.0k · 262) <small>[5.1k–5.6k]</small> |

**10% writes** — operations/s (reads · writes)

| system | 1 nodes | 5 nodes | 10 nodes | 20 nodes |
|---|---|---|---|---|
| PostgreSQL (3 Patroni + async replicas) | 17k (15k · 1.7k) <small>[17k–17k]</small> | 24k (21k · 2.4k) <small>[23k–24k]</small> | 36k (32k · 3.5k) <small>[35k–36k]</small> | 43k (39k · 4.3k) <small>[42k–49k]</small> |
| sqlite_bkrepl | 16k (15k · 1.6k) <small>[16k–16k]</small> | 20k (18k · 2.0k) <small>[20k–21k]</small> | 21k (19k · 2.1k) <small>[19k–24k]</small> | 20k (18k · 2.0k) <small>[19k–22k]</small> |
| rqlite (weak reads, the default) | 9.5k (8.5k · 985) <small>[9.5k–9.6k]</small> | 8.8k (7.9k · 877) <small>[8.8k–8.8k]</small> | 11k (10k · 1.1k) <small>[11k–11k]</small> | 12k (11k · 1.2k) <small>[12k–13k]</small> |
| dqlite | 17k (15k · 1.7k) <small>[17k–17k]</small> | 7.4k (6.6k · 732) <small>[7.2k–7.5k]</small> | 5.7k (5.1k · 569) <small>[5.5k–5.7k]</small> | 3.3k (2.9k · 336) <small>[3.2k–3.5k]</small> |
| LiteFS (Consul lease, async replicas) | 4.1k (3.7k · 415) <small>[4.1k–4.1k]</small> | 5.1k (4.6k · 511) <small>[5.1k–5.2k]</small> | 4.5k (4.0k · 439) <small>[4.3k–4.5k]</small> | 2.9k (2.6k · 295) <small>[2.9k–2.9k]</small> |
| libSQL sqld (fixed primary, async replicas) | 3.0k (2.8k · 298) <small>[3.0k–3.1k]</small> | 6.2k (5.6k · 629) <small>[6.2k–6.2k]</small> | 6.2k (5.6k · 614) <small>[6.0k–6.3k]</small> | 4.5k (4.1k · 450) <small>[3.8k–5.1k]</small> |
| Bedrock (async commit) | 9.8k (8.8k · 984) <small>[9.8k–9.8k]</small> | 22k (20k · 2.2k) <small>[22k–23k]</small> | 23k (21k · 2.3k) <small>[23k–24k]</small> | 19k (17k · 1.9k) <small>[19k–19k]</small> |
| etcd (key-value, linearizable reads) | 6.1k (5.5k · 602) <small>[6.0k–6.1k]</small> | 3.8k (3.5k · 374) <small>[3.8k–3.8k]</small> | 5.3k (4.8k · 519) <small>[5.3k–5.5k]</small> | 4.8k (4.3k · 481) <small>[4.7k–5.1k]</small> |

**50% writes** — operations/s (reads · writes)

| system | 1 nodes | 5 nodes | 10 nodes | 20 nodes |
|---|---|---|---|---|
| PostgreSQL (3 Patroni + async replicas) | 8.2k (4.1k · 4.1k) <small>[8.2k–8.3k]</small> | 6.4k (3.2k · 3.2k) <small>[6.4k–6.4k]</small> | 10k (5.1k · 5.1k) <small>[10k–10k]</small> | 15k (7.3k · 7.3k) <small>[14k–16k]</small> |
| sqlite_bkrepl | 6.9k (3.4k · 3.5k) <small>[6.9k–6.9k]</small> | 6.0k (3.0k · 3.0k) <small>[5.8k–6.1k]</small> | 6.8k (3.4k · 3.4k) <small>[6.5k–7.8k]</small> | 5.9k (3.0k · 3.0k) <small>[5.6k–6.3k]</small> |
| rqlite (weak reads, the default) | 4.2k (2.1k · 2.1k) <small>[4.1k–4.2k]</small> | 3.5k (1.8k · 1.7k) <small>[3.5k–3.5k]</small> | 4.8k (2.4k · 2.4k) <small>[4.8k–4.9k]</small> | 5.9k (2.9k · 3.0k) <small>[5.4k–6.1k]</small> |
| dqlite | 6.6k (3.3k · 3.3k) <small>[6.6k–6.7k]</small> | 1.6k (806 · 812) <small>[1.6k–1.6k]</small> | 1.1k (563 · 578) <small>[1.1k–1.2k]</small> | 630 (313 · 317) <small>[621–680]</small> |
| LiteFS (Consul lease, async replicas) | 1.6k (813 · 817) <small>[1.6k–1.6k]</small> | 1.3k (659 · 648) <small>[1.3k–1.3k]</small> | 1.0k (520 · 496) <small>[1.0k–1.0k]</small> | 701 (351 · 350) <small>[669–720]</small> |
| libSQL sqld (fixed primary, async replicas) | 2.2k (1.1k · 1.1k) <small>[2.2k–2.3k]</small> | 1.4k (701 · 700) <small>[1.4k–1.4k]</small> | 1.3k (668 · 661) <small>[1.3k–1.3k]</small> | 724 (364 · 360) <small>[2–1.2k]</small> |
| Bedrock (async commit) | 8.9k (4.4k · 4.5k) <small>[8.8k–8.9k]</small> | 11k (5.6k · 5.7k) <small>[11k–11k]</small> | 9.9k (4.9k · 5.0k) <small>[9.3k–9.9k]</small> | 5.7k (2.9k · 2.9k) <small>[5.6k–6.0k]</small> |
| etcd (key-value, linearizable reads) | 4.3k (2.2k · 2.2k) <small>[4.3k–4.3k]</small> | 3.2k (1.6k · 1.6k) <small>[3.2k–3.2k]</small> | 4.3k (2.1k · 2.1k) <small>[4.3k–4.4k]</small> | 4.2k (2.1k · 2.1k) <small>[4.0k–4.5k]</small> |

**90% writes** — operations/s (reads · writes)

| system | 1 nodes | 5 nodes | 10 nodes | 20 nodes |
|---|---|---|---|---|
| PostgreSQL (3 Patroni + async replicas) | 5.5k (553 · 4.9k) <small>[5.4k–5.5k]</small> | 3.7k (380 · 3.3k) <small>[3.7k–3.7k]</small> | 5.9k (602 · 5.3k) <small>[5.8k–5.9k]</small> | 9.0k (912 · 8.1k) <small>[8.9k–9.6k]</small> |
| sqlite_bkrepl | 4.4k (439 · 3.9k) <small>[4.4k–4.4k]</small> | 3.5k (344 · 3.1k) <small>[3.3k–3.5k]</small> | 4.1k (418 · 3.7k) <small>[4.1k–4.6k]</small> | 3.4k (339 · 3.1k) <small>[3.3k–3.6k]</small> |
| rqlite (weak reads, the default) | 2.7k (263 · 2.4k) <small>[2.7k–2.7k]</small> | 2.2k (223 · 2.0k) <small>[2.2k–2.2k]</small> | 3.2k (318 · 2.9k) <small>[3.1k–3.2k]</small> | 3.9k (385 · 3.5k) <small>[3.6k–4.0k]</small> |
| dqlite | 4.1k (400 · 3.7k) <small>[4.1k–4.1k]</small> | 935 (92 · 842) <small>[930–948]</small> | 655 (64 · 590) <small>[641–664]</small> | 345 (37 · 308) <small>[330–387]</small> |
| LiteFS (Consul lease, async replicas) | 1.0k (107 · 931) <small>[1.0k–1.0k]</small> | 699 (68 · 631) <small>[693–711]</small> | 527 (53 · 474) <small>[524–552]</small> | 387 (36 · 351) <small>[385–407]</small> |
| libSQL sqld (fixed primary, async replicas) | 1.8k (180 · 1.6k) <small>[1.8k–1.8k]</small> | 772 (74 · 698) <small>[772–775]</small> | 746 (73 · 673) <small>[745–748]</small> | 473 (46 · 427) <small>[0–664]</small> |
| Bedrock (async commit) | 8.1k (816 · 7.3k) <small>[8.1k–8.1k]</small> | 8.0k (793 · 7.2k) <small>[8.0k–8.1k]</small> | 6.2k (617 · 5.6k) <small>[5.6k–6.2k]</small> | 3.4k (341 · 3.1k) <small>[3.3k–3.5k]</small> |
| etcd (key-value, linearizable reads) | 3.4k (342 · 3.0k) <small>[3.4k–3.4k]</small> | 2.9k (279 · 2.6k) <small>[2.8k–2.9k]</small> | 3.9k (394 · 3.5k) <small>[3.9k–4.1k]</small> | 4.4k (449 · 4.0k) <small>[4.4k–4.6k]</small> |

**100% writes** — operations/s (reads · writes)

| system | 1 nodes | 5 nodes | 10 nodes | 20 nodes |
|---|---|---|---|---|
| PostgreSQL (3 Patroni + async replicas) | 5.1k (0 · 5.1k) <small>[5.0k–5.1k]</small> | 3.4k (0 · 3.4k) <small>[3.4k–3.4k]</small> | 5.3k (0 · 5.3k) <small>[5.3k–5.4k]</small> | 8.3k (0 · 8.3k) <small>[8.2k–8.8k]</small> |
| sqlite_bkrepl | 4.0k (0 · 4.0k) <small>[4.0k–4.0k]</small> | 3.1k (0 · 3.1k) <small>[2.9k–3.1k]</small> | 3.8k (0 · 3.8k) <small>[3.6k–4.1k]</small> | 3.1k (0 · 3.1k) <small>[2.9k–3.4k]</small> |
| rqlite (weak reads, the default) | 2.5k (0 · 2.5k) <small>[2.5k–2.5k]</small> | 2.0k (0 · 2.0k) <small>[2.0k–2.0k]</small> | 2.9k (0 · 2.9k) <small>[2.8k–3.0k]</small> | 3.4k (0 · 3.4k) <small>[3.3k–3.6k]</small> |
| dqlite | 3.8k (0 · 3.8k) <small>[3.8k–3.8k]</small> | 851 (0 · 851) <small>[851–852]</small> | 592 (0 · 592) <small>[579–600]</small> | 297 (0 · 297) <small>[288–330]</small> |
| LiteFS (Consul lease, async replicas) | 949 (0 · 949) <small>[949–949]</small> | 608 (0 · 608) <small>[603–614]</small> | 491 (0 · 491) <small>[484–497]</small> | 355 (0 · 355) <small>[347–363]</small> |
| libSQL sqld (fixed primary, async replicas) | 1.7k (0 · 1.7k) <small>[1.7k–1.7k]</small> | 698 (0 · 698) <small>[698–698]</small> | 669 (0 · 669) <small>[663–670]</small> | 591 (0 · 591) <small>[0–612]</small> |
| Bedrock (async commit) | 8.0k (0 · 8.0k) <small>[8.0k–8.1k]</small> | 7.4k (0 · 7.4k) <small>[7.3k–7.5k]</small> | 5.5k (0 · 5.5k) <small>[5.0k–5.7k]</small> | 3.0k (0 · 3.0k) <small>[3.0k–3.1k]</small> |
| etcd (key-value, linearizable reads) | 3.2k (0 · 3.2k) <small>[3.2k–3.2k]</small> | 2.8k (0 · 2.8k) <small>[2.7k–2.8k]</small> | 3.9k (0 · 3.9k) <small>[3.8k–4.0k]</small> | 4.5k (0 · 4.5k) <small>[4.4k–4.8k]</small> |


## Latency under load, 0% writes

| system | nodes | read p50 / p99 (ms) | write p50 / p99 (ms) | pooled read / write p50 (ms) | idle write from a follower (ms) | idle read (ms) | errors |
|---|---|---|---|---|---|---|---|
| PostgreSQL (3 Patroni + async replicas) | 1 | 0.04 / 0.05 | 0.00 / 0.00 | 0.04 / 0.00 | 0.29 | 0.06 | 0 |
| PostgreSQL (3 Patroni + async replicas) | 5 | 0.06 / 0.13 | 0.00 / 0.00 | 0.06 / 0.00 | 1.84 | 0.04 | 0 |
| PostgreSQL (3 Patroni + async replicas) | 10 | 0.09 / 0.21 | 0.00 / 0.00 | 0.09 / 0.00 | 1.78 | 0.04 | 0 |
| PostgreSQL (3 Patroni + async replicas) | 20 | 0.09 / 0.33 | 0.00 / 0.00 | 0.09 / 0.00 | 1.70 | 0.01 | 0 |
| sqlite_bkrepl | 1 | 0.04 / 0.05 | 0.00 / 0.00 | 0.04 / 0.00 | 0.41 | 0.06 | 0 |
| sqlite_bkrepl | 5 | 0.07 / 0.16 | 0.00 / 0.00 | 0.07 / 0.00 | 1.46 | 0.04 | 0 |
| sqlite_bkrepl | 10 | 0.10 / 0.27 | 0.00 / 0.00 | 0.10 / 0.00 | 1.53 | 0.04 | 0 |
| sqlite_bkrepl | 20 | 0.09 / 0.56 | 0.00 / 0.00 | 0.09 / 0.00 | 1.61 | 0.04 | 0 |
| rqlite (weak reads, the default) | 1 | 0.07 / 0.11 | 0.00 / 0.00 | 0.07 / 0.00 | 0.61 | 0.10 | 0 |
| rqlite (weak reads, the default) | 5 | 0.65 / 0.81 | 0.00 / 0.00 | 0.08 / 0.00 | 2.24 | 0.74 | 0 |
| rqlite (weak reads, the default) | 10 | 0.72 / 1.02 | 0.00 / 0.00 | 0.67 / 0.00 | 2.18 | 0.74 | 0 |
| rqlite (weak reads, the default) | 20 | 0.84 / 1.72 | 0.00 / 0.00 | 0.81 / 0.00 | 2.23 | 0.75 | 0 |
| dqlite | 1 | 0.04 / 0.04 | 0.00 / 0.00 | 0.04 / 0.00 | 0.30 | 0.04 | 0 |
| dqlite | 5 | 0.54 / 0.58 | 0.00 / 0.00 | 0.04 / 0.00 | 1.65 | 0.78 | 0 |
| dqlite | 10 | 0.54 / 0.58 | 0.00 / 0.00 | 0.04 / 0.00 | 1.62 | 0.78 | 0 |
| dqlite | 20 | 0.55 / 0.60 | 0.00 / 0.00 | 0.53 / 0.00 | 1.73 | 0.77 | 0 |
| LiteFS (Consul lease, async replicas) | 1 | 0.14 / 0.18 | 0.00 / 0.00 | 0.14 / 0.00 | 1.17 | 0.15 | 0 |
| LiteFS (Consul lease, async replicas) | 5 | 0.28 / 0.50 | 0.00 / 0.00 | 0.28 / 0.00 | 2.08 | 0.15 | 0 |
| LiteFS (Consul lease, async replicas) | 10 | 0.28 / 0.73 | 0.00 / 0.00 | 0.28 / 0.00 | 2.49 | 0.16 | 0 |
| LiteFS (Consul lease, async replicas) | 20 | 0.23 / 1.34 | 0.00 / 0.00 | 0.23 / 0.00 | 3.01 | 0.16 | 0 |
| libSQL sqld (fixed primary, async replicas) | 1 | 0.29 / 0.39 | 0.00 / 0.00 | 0.29 / 0.00 | 0.61 | 0.30 | 0 |
| libSQL sqld (fixed primary, async replicas) | 5 | 0.47 / 0.81 | 0.00 / 0.00 | 0.47 / 0.00 | 2.40 | 0.31 | 0 |
| libSQL sqld (fixed primary, async replicas) | 10 | 0.76 / 1.62 | 0.00 / 0.00 | 0.76 / 0.00 | 2.59 | 0.31 | 0 |
| libSQL sqld (fixed primary, async replicas) | 20 | 1.66 / 4.05 | 0.00 / 0.00 | 1.66 / 0.00 | 2.82 | 0.32 | 0 |
| Bedrock (async commit) | 1 | 0.10 / 0.13 | 0.00 / 0.00 | 0.10 / 0.00 | 0.13 | 0.10 | 0 |
| Bedrock (async commit) | 5 | 0.14 / 0.27 | 0.00 / 0.00 | 0.14 / 0.00 | 1.28 | 0.18 | 0 |
| Bedrock (async commit) | 10 | 0.21 / 0.49 | 0.00 / 0.00 | 0.21 / 0.00 | 1.20 | 0.16 | 0 |
| Bedrock (async commit) | 20 | 0.35 / 1.00 | 0.00 / 0.00 | 0.35 / 0.00 | 1.08 | 0.12 | 0 |
| etcd (key-value, linearizable reads) | 1 | 0.15 / 0.30 | 0.00 / 0.00 | 0.15 / 0.00 | 0.31 | 0.16 | 0 |
| etcd (key-value, linearizable reads) | 5 | 1.38 / 1.63 | 0.00 / 0.00 | 1.36 / 0.00 | 1.67 | 1.66 | 0 |
| etcd (key-value, linearizable reads) | 10 | 1.70 / 2.49 | 0.00 / 0.00 | 1.69 / 0.00 | 1.76 | 1.60 | 0 |
| etcd (key-value, linearizable reads) | 20 | 3.15 / 5.85 | 0.00 / 0.00 | 3.12 / 0.00 | 1.89 | 1.57 | 0 |



## Latency under load, 5% writes

| system | nodes | read p50 / p99 (ms) | write p50 / p99 (ms) | pooled read / write p50 (ms) | idle write from a follower (ms) | idle read (ms) | errors |
|---|---|---|---|---|---|---|---|
| PostgreSQL (3 Patroni + async replicas) | 1 | 0.04 / 0.05 | 0.20 / 0.22 | 0.04 / 0.20 | 0.29 | 0.06 | 0 |
| PostgreSQL (3 Patroni + async replicas) | 5 | 0.06 / 0.15 | 1.60 / 1.90 | 0.06 / 1.59 | 1.84 | 0.04 | 0 |
| PostgreSQL (3 Patroni + async replicas) | 10 | 0.09 / 0.28 | 1.80 / 2.32 | 0.09 / 1.80 | 1.78 | 0.04 | 0 |
| PostgreSQL (3 Patroni + async replicas) | 20 | 0.14 / 1.06 | 2.26 / 4.23 | 0.14 / 2.26 | 1.72 | 0.04 | 0 |
| sqlite_bkrepl | 1 | 0.04 / 0.05 | 0.25 / 0.30 | 0.04 / 0.25 | 0.41 | 0.06 | 0 |
| sqlite_bkrepl | 5 | 0.06 / 1.48 | 1.47 / 1.93 | 0.06 / 1.45 | 1.45 | 0.04 | 0 |
| sqlite_bkrepl | 10 | 0.11 / 2.60 | 1.91 / 2.86 | 0.11 / 1.89 | 1.50 | 0.04 | 0 |
| sqlite_bkrepl | 20 | 0.19 / 3.93 | 3.15 / 7.30 | 0.19 / 3.14 | 1.54 | 0.04 | 0 |
| rqlite (weak reads, the default) | 1 | 0.07 / 0.12 | 0.40 / 0.68 | 0.07 / 0.40 | 0.61 | 0.10 | 0 |
| rqlite (weak reads, the default) | 5 | 0.66 / 0.90 | 2.11 / 2.82 | 0.13 / 1.78 | 2.29 | 0.73 | 0 |
| rqlite (weak reads, the default) | 10 | 0.77 / 1.28 | 2.55 / 3.77 | 0.73 / 2.45 | 2.20 | 0.74 | 0 |
| rqlite (weak reads, the default) | 20 | 1.01 / 3.50 | 3.47 / 7.36 | 0.98 / 3.42 | 2.23 | 0.75 | 0 |
| dqlite | 1 | 0.04 / 0.05 | 0.26 / 0.29 | 0.04 / 0.26 | 0.30 | 0.04 | 0 |
| dqlite | 5 | 0.57 / 1.51 | 2.62 / 15.6 | 0.04 / 1.53 | 1.65 | 0.78 | 0 |
| dqlite | 10 | 0.60 / 2.32 | 6.24 / 55.8 | 0.56 / 4.49 | 1.62 | 0.78 | 0 |
| dqlite | 20 | 0.79 / 6.58 | 23.9 / 205 | 0.72 / 19.6 | 1.72 | 0.77 | 0 |
| LiteFS (Consul lease, async replicas) | 1 | 0.14 / 0.24 | 1.01 / 1.15 | 0.14 / 1.01 | 1.20 | 0.15 | 0 |
| LiteFS (Consul lease, async replicas) | 5 | 0.30 / 2.44 | 2.79 / 21.8 | 0.29 / 2.77 | 2.09 | 0.16 | 0 |
| LiteFS (Consul lease, async replicas) | 10 | 0.35 / 3.85 | 5.41 / 126 | 0.35 / 5.41 | 2.49 | 0.16 | 0 |
| LiteFS (Consul lease, async replicas) | 20 | 0.37 / 6.95 | 15.8 / 962 | 0.36 / 15.6 | 2.92 | 0.16 | 0 |
| libSQL sqld (fixed primary, async replicas) | 1 | 0.29 / 0.38 | 0.60 / 0.72 | 0.29 / 0.60 | 0.61 | 0.30 | 0 |
| libSQL sqld (fixed primary, async replicas) | 5 | 0.53 / 1.04 | 2.68 / 4.94 | 0.53 / 2.66 | 2.40 | 0.31 | 0 |
| libSQL sqld (fixed primary, async replicas) | 10 | 0.92 / 2.57 | 3.87 / 9.03 | 0.92 / 3.86 | 2.59 | 0.31 | 0 |
| libSQL sqld (fixed primary, async replicas) | 20 | 2.23 / 8.53 | 7.60 / 17.4 | 2.22 / 7.61 | 2.82 | 0.32 | 0 |
| Bedrock (async commit) | 1 | 0.10 / 0.12 | 0.13 / 0.16 | 0.10 / 0.13 | 0.13 | 0.10 | 0 |
| Bedrock (async commit) | 5 | 0.14 / 0.34 | 0.85 / 1.19 | 0.14 / 0.84 | 1.23 | 0.19 | 0 |
| Bedrock (async commit) | 10 | 0.24 / 1.02 | 1.10 / 2.37 | 0.24 / 1.09 | 1.20 | 0.16 | 0 |
| Bedrock (async commit) | 20 | 0.47 / 3.30 | 2.08 / 7.02 | 0.47 / 2.08 | 1.05 | 0.13 | 0 |
| etcd (key-value, linearizable reads) | 1 | 0.15 / 0.33 | 0.31 / 0.55 | 0.15 / 0.31 | 0.31 | 0.16 | 0 |
| etcd (key-value, linearizable reads) | 5 | 1.40 / 1.78 | 1.66 / 1.99 | 1.38 / 1.63 | 1.67 | 1.66 | 0 |
| etcd (key-value, linearizable reads) | 10 | 1.80 / 2.72 | 2.10 / 2.93 | 1.78 / 2.08 | 1.76 | 1.60 | 0 |
| etcd (key-value, linearizable reads) | 20 | 3.70 / 7.32 | 3.57 / 6.46 | 3.67 / 3.56 | 1.89 | 1.57 | 0 |



## Latency under load, 10% writes

| system | nodes | read p50 / p99 (ms) | write p50 / p99 (ms) | pooled read / write p50 (ms) | idle write from a follower (ms) | idle read (ms) | errors |
|---|---|---|---|---|---|---|---|
| PostgreSQL (3 Patroni + async replicas) | 1 | 0.04 / 0.05 | 0.20 / 0.22 | 0.04 / 0.20 | 0.29 | 0.06 | 0 |
| PostgreSQL (3 Patroni + async replicas) | 5 | 0.06 / 0.16 | 1.60 / 1.91 | 0.06 / 1.59 | 1.84 | 0.04 | 0 |
| PostgreSQL (3 Patroni + async replicas) | 10 | 0.10 / 0.30 | 1.85 / 2.36 | 0.10 / 1.84 | 1.78 | 0.04 | 0 |
| PostgreSQL (3 Patroni + async replicas) | 20 | 0.16 / 1.25 | 2.36 / 4.66 | 0.16 / 2.35 | 1.72 | 0.04 | 0 |
| sqlite_bkrepl | 1 | 0.04 / 0.05 | 0.24 / 0.30 | 0.04 / 0.24 | 0.41 | 0.06 | 0 |
| sqlite_bkrepl | 5 | 0.06 / 1.37 | 1.49 / 2.00 | 0.06 / 1.48 | 1.47 | 0.04 | 0 |
| sqlite_bkrepl | 10 | 0.13 / 2.81 | 2.10 / 3.63 | 0.13 / 2.09 | 1.50 | 0.04 | 0 |
| sqlite_bkrepl | 20 | 0.23 / 5.23 | 3.81 / 10.3 | 0.23 / 3.81 | 1.54 | 0.04 | 0 |
| rqlite (weak reads, the default) | 1 | 0.07 / 0.11 | 0.40 / 0.69 | 0.07 / 0.40 | 0.61 | 0.10 | 0 |
| rqlite (weak reads, the default) | 5 | 0.67 / 0.94 | 2.17 / 3.07 | 0.63 / 2.02 | 2.31 | 0.74 | 0 |
| rqlite (weak reads, the default) | 10 | 0.80 / 1.43 | 2.79 / 4.47 | 0.77 / 2.70 | 2.20 | 0.74 | 0 |
| rqlite (weak reads, the default) | 20 | 1.14 / 4.45 | 4.05 / 8.68 | 1.10 / 4.01 | 2.23 | 0.75 | 0 |
| dqlite | 1 | 0.04 / 0.05 | 0.25 / 0.28 | 0.04 / 0.25 | 0.29 | 0.04 | 0 |
| dqlite | 5 | 0.59 / 1.57 | 3.55 / 30.6 | 0.05 / 1.92 | 1.63 | 0.77 | 0 |
| dqlite | 10 | 0.61 / 2.58 | 9.57 / 78.7 | 0.58 / 6.80 | 1.58 | 0.77 | 0 |
| dqlite | 20 | 0.80 / 7.00 | 33.8 / 302 | 0.71 / 26.2 | 1.73 | 0.77 | 0 |
| LiteFS (Consul lease, async replicas) | 1 | 0.15 / 0.24 | 1.00 / 1.13 | 0.15 / 1.00 | 1.16 | 0.15 | 0 |
| LiteFS (Consul lease, async replicas) | 5 | 0.29 / 2.44 | 3.08 / 39.3 | 0.29 / 3.08 | 2.08 | 0.15 | 0 |
| LiteFS (Consul lease, async replicas) | 10 | 0.36 / 3.18 | 5.23 / 194 | 0.36 / 5.24 | 2.49 | 0.16 | 0 |
| LiteFS (Consul lease, async replicas) | 20 | 0.39 / 10.3 | 17.3 / 975 | 0.38 / 17.2 | 3.01 | 0.16 | 0 |
| libSQL sqld (fixed primary, async replicas) | 1 | 0.29 / 0.39 | 0.60 / 0.70 | 0.29 / 0.60 | 0.61 | 0.30 | 0 |
| libSQL sqld (fixed primary, async replicas) | 5 | 0.56 / 1.11 | 2.77 / 6.45 | 0.55 / 2.75 | 2.35 | 0.30 | 0 |
| libSQL sqld (fixed primary, async replicas) | 10 | 0.90 / 3.03 | 6.74 / 14.4 | 0.90 / 6.71 | 2.57 | 0.31 | 0 |
| libSQL sqld (fixed primary, async replicas) | 20 | 2.60 / 11.5 | 13.5 / 32.2 | 2.59 / 13.5 | 2.80 | 0.32 | 0 |
| Bedrock (async commit) | 1 | 0.10 / 0.12 | 0.13 / 0.17 | 0.10 / 0.13 | 0.13 | 0.10 | 0 |
| Bedrock (async commit) | 5 | 0.15 / 0.41 | 0.86 / 1.29 | 0.15 / 0.85 | 1.33 | 0.20 | 0 |
| Bedrock (async commit) | 10 | 0.28 / 1.41 | 1.19 / 2.90 | 0.28 / 1.19 | 1.20 | 0.16 | 0 |
| Bedrock (async commit) | 20 | 0.53 / 4.72 | 2.64 / 10.3 | 0.53 / 2.63 | 1.08 | 0.12 | 0 |
| etcd (key-value, linearizable reads) | 1 | 0.15 / 0.32 | 0.31 / 0.47 | 0.15 / 0.31 | 0.31 | 0.16 | 0 |
| etcd (key-value, linearizable reads) | 5 | 1.41 / 1.89 | 1.67 / 2.19 | 1.39 / 1.64 | 1.66 | 1.65 | 0 |
| etcd (key-value, linearizable reads) | 10 | 1.88 / 2.91 | 2.13 / 3.10 | 1.85 / 2.11 | 1.76 | 1.60 | 0 |
| etcd (key-value, linearizable reads) | 20 | 4.05 / 7.92 | 3.77 / 6.32 | 4.02 / 3.75 | 1.89 | 1.57 | 0 |



## Latency under load, 50% writes

| system | nodes | read p50 / p99 (ms) | write p50 / p99 (ms) | pooled read / write p50 (ms) | idle write from a follower (ms) | idle read (ms) | errors |
|---|---|---|---|---|---|---|---|
| PostgreSQL (3 Patroni + async replicas) | 1 | 0.05 / 0.06 | 0.20 / 0.22 | 0.05 / 0.20 | 0.29 | 0.06 | 0 |
| PostgreSQL (3 Patroni + async replicas) | 5 | 0.07 / 0.16 | 1.58 / 1.89 | 0.07 / 1.57 | 1.84 | 0.04 | 0 |
| PostgreSQL (3 Patroni + async replicas) | 10 | 0.11 / 0.33 | 1.88 / 2.38 | 0.11 / 1.87 | 1.78 | 0.04 | 0 |
| PostgreSQL (3 Patroni + async replicas) | 20 | 0.21 / 1.21 | 2.38 / 4.14 | 0.21 / 2.37 | 1.72 | 0.04 | 0 |
| sqlite_bkrepl | 1 | 0.04 / 0.05 | 0.24 / 0.30 | 0.04 / 0.24 | 0.41 | 0.06 | 0 |
| sqlite_bkrepl | 5 | 0.07 / 0.27 | 1.57 / 2.15 | 0.07 / 1.56 | 1.47 | 0.04 | 0 |
| sqlite_bkrepl | 10 | 0.15 / 3.52 | 2.49 / 4.58 | 0.15 / 2.48 | 1.50 | 0.04 | 0 |
| sqlite_bkrepl | 20 | 0.31 / 8.97 | 5.24 / 13.9 | 0.31 / 5.23 | 1.54 | 0.04 | 0 |
| rqlite (weak reads, the default) | 1 | 0.07 / 0.11 | 0.40 / 0.62 | 0.07 / 0.40 | 0.61 | 0.10 | 0 |
| rqlite (weak reads, the default) | 5 | 0.69 / 0.97 | 2.41 / 3.44 | 0.68 / 2.36 | 2.29 | 0.73 | 0 |
| rqlite (weak reads, the default) | 10 | 0.84 / 1.72 | 3.28 / 5.39 | 0.84 / 3.25 | 2.18 | 0.74 | 0 |
| rqlite (weak reads, the default) | 20 | 1.21 / 5.69 | 4.85 / 10.4 | 1.19 / 4.83 | 2.23 | 0.75 | 0 |
| dqlite | 1 | 0.04 / 0.05 | 0.25 / 0.29 | 0.04 / 0.25 | 0.30 | 0.04 | 0 |
| dqlite | 5 | 0.62 / 1.67 | 9.15 / 143 | 0.04 / 1.15 | 1.62 | 0.78 | 0 |
| dqlite | 10 | 0.65 / 2.84 | 18.2 / 182 | 0.09 / 3.54 | 1.58 | 0.77 | 0 |
| dqlite | 20 | 1.16 / 9.42 | 51.1 / 435 | 0.76 / 27.8 | 1.72 | 0.77 | 0 |
| LiteFS (Consul lease, async replicas) | 1 | 0.20 / 0.28 | 1.03 / 1.17 | 0.20 / 1.03 | 1.16 | 0.15 | 0 |
| LiteFS (Consul lease, async replicas) | 5 | 0.51 / 1.85 | 3.19 / 82.3 | 0.47 / 3.18 | 2.10 | 0.16 | 0 |
| LiteFS (Consul lease, async replicas) | 10 | 0.56 / 2.19 | 5.57 / 241 | 0.56 / 5.58 | 2.34 | 0.16 | 0 |
| LiteFS (Consul lease, async replicas) | 20 | 0.62 / 12.7 | 17.9 / 774 | 0.62 / 17.9 | 3.01 | 0.16 | 0 |
| libSQL sqld (fixed primary, async replicas) | 1 | 0.30 / 0.41 | 0.60 / 0.72 | 0.30 / 0.60 | 0.63 | 0.30 | 0 |
| libSQL sqld (fixed primary, async replicas) | 5 | 0.40 / 0.67 | 6.88 / 8.78 | 0.40 / 6.83 | 2.40 | 0.31 | 0 |
| libSQL sqld (fixed primary, async replicas) | 10 | 0.59 / 1.10 | 14.6 / 18.0 | 0.59 / 14.6 | 2.55 | 0.31 | 0 |
| libSQL sqld (fixed primary, async replicas) | 20 | 1.07 / 2.88 | 31.8 / 50.6 | 1.07 / 31.8 | 2.82 | 0.32 | 0 |
| Bedrock (async commit) | 1 | 0.10 / 0.13 | 0.12 / 0.16 | 0.10 / 0.12 | 0.13 | 0.10 | 0 |
| Bedrock (async commit) | 5 | 0.18 / 0.66 | 0.91 / 1.56 | 0.18 / 0.85 | 1.33 | 0.20 | 0 |
| Bedrock (async commit) | 10 | 0.34 / 2.06 | 1.49 / 3.88 | 0.34 / 1.44 | 1.20 | 0.16 | 0 |
| Bedrock (async commit) | 20 | 0.60 / 7.01 | 4.71 / 20.0 | 0.60 / 4.64 | 1.08 | 0.12 | 0 |
| etcd (key-value, linearizable reads) | 1 | 0.15 / 0.35 | 0.31 / 0.51 | 0.15 / 0.31 | 0.31 | 0.16 | 0 |
| etcd (key-value, linearizable reads) | 5 | 1.56 / 2.20 | 1.77 / 2.38 | 1.52 / 1.74 | 1.66 | 1.65 | 0 |
| etcd (key-value, linearizable reads) | 10 | 2.31 / 3.72 | 2.44 / 3.72 | 2.29 / 2.41 | 1.75 | 1.60 | 0 |
| etcd (key-value, linearizable reads) | 20 | 4.79 / 9.26 | 4.47 / 8.12 | 4.77 / 4.45 | 1.89 | 1.57 | 0 |



## Latency under load, 90% writes

| system | nodes | read p50 / p99 (ms) | write p50 / p99 (ms) | pooled read / write p50 (ms) | idle write from a follower (ms) | idle read (ms) | errors |
|---|---|---|---|---|---|---|---|
| PostgreSQL (3 Patroni + async replicas) | 1 | 0.05 / 0.06 | 0.20 / 0.22 | 0.05 / 0.20 | 0.20 | 0.04 | 0 |
| PostgreSQL (3 Patroni + async replicas) | 5 | 0.09 / 0.19 | 1.58 / 1.88 | 0.08 / 1.57 | 1.84 | 0.04 | 0 |
| PostgreSQL (3 Patroni + async replicas) | 10 | 0.16 / 0.37 | 1.91 / 2.45 | 0.16 / 1.90 | 1.78 | 0.04 | 0 |
| PostgreSQL (3 Patroni + async replicas) | 20 | 0.29 / 1.33 | 2.37 / 3.94 | 0.29 / 2.36 | 1.72 | 0.04 | 0 |
| sqlite_bkrepl | 1 | 0.04 / 0.06 | 0.24 / 0.32 | 0.04 / 0.24 | 0.41 | 0.06 | 0 |
| sqlite_bkrepl | 5 | 0.08 / 0.24 | 1.58 / 2.21 | 0.08 / 1.58 | 1.47 | 0.04 | 0 |
| sqlite_bkrepl | 10 | 0.16 / 3.51 | 2.56 / 4.70 | 0.16 / 2.55 | 1.43 | 0.04 | 0 |
| sqlite_bkrepl | 20 | 0.47 / 11.9 | 5.68 / 15.9 | 0.47 / 5.67 | 1.54 | 0.04 | 0 |
| rqlite (weak reads, the default) | 1 | 0.08 / 0.10 | 0.40 / 0.50 | 0.08 / 0.40 | 0.61 | 0.10 | 0 |
| rqlite (weak reads, the default) | 5 | 0.71 / 1.02 | 2.48 / 3.54 | 0.70 / 2.46 | 2.24 | 0.74 | 0 |
| rqlite (weak reads, the default) | 10 | 0.88 / 1.95 | 3.35 / 5.37 | 0.87 / 3.33 | 2.18 | 0.74 | 0 |
| rqlite (weak reads, the default) | 20 | 1.28 / 6.12 | 5.13 / 11.6 | 1.28 / 5.11 | 2.20 | 0.75 | 0 |
| dqlite | 1 | 0.04 / 0.05 | 0.25 / 0.28 | 0.04 / 0.25 | 0.30 | 0.04 | 0 |
| dqlite | 5 | 0.66 / 1.77 | 12.1 / 208 | 0.05 / 1.12 | 1.65 | 0.78 | 0 |
| dqlite | 10 | 0.75 / 2.89 | 22.7 / 169 | 0.13 / 2.80 | 1.61 | 0.76 | 0 |
| dqlite | 20 | 1.71 / 7.60 | 54.1 / 488 | 1.22 / 27.0 | 1.72 | 0.77 | 0 |
| LiteFS (Consul lease, async replicas) | 1 | 0.23 / 0.28 | 1.05 / 1.18 | 0.23 / 1.05 | 1.17 | 0.15 | 0 |
| LiteFS (Consul lease, async replicas) | 5 | 1.00 / 1.67 | 3.43 / 85.2 | 0.98 / 3.41 | 2.09 | 0.16 | 0 |
| LiteFS (Consul lease, async replicas) | 10 | 1.13 / 2.88 | 5.51 / 244 | 1.12 / 5.34 | 2.49 | 0.16 | 0 |
| LiteFS (Consul lease, async replicas) | 20 | 1.18 / 16.4 | 18.6 / 867 | 1.18 / 18.5 | 3.01 | 0.16 | 0 |
| libSQL sqld (fixed primary, async replicas) | 1 | 0.30 / 0.42 | 0.59 / 0.70 | 0.30 / 0.59 | 0.63 | 0.30 | 0 |
| libSQL sqld (fixed primary, async replicas) | 5 | 0.42 / 0.63 | 7.13 / 8.88 | 0.42 / 7.12 | 2.40 | 0.32 | 0 |
| libSQL sqld (fixed primary, async replicas) | 10 | 0.58 / 0.99 | 14.8 / 16.9 | 0.58 / 14.8 | 2.57 | 0.31 | 0 |
| libSQL sqld (fixed primary, async replicas) | 20 | 0.83 / 1.92 | 31.8 / 53.6 | 0.84 / 31.8 | 2.82 | 0.32 | 0 |
| Bedrock (async commit) | 1 | 0.10 / 0.13 | 0.12 / 0.16 | 0.10 / 0.12 | 0.13 | 0.10 | 0 |
| Bedrock (async commit) | 5 | 0.21 / 0.90 | 0.96 / 1.85 | 0.21 / 0.82 | 1.23 | 0.19 | 0 |
| Bedrock (async commit) | 10 | 0.39 / 2.31 | 1.70 / 4.50 | 0.39 / 1.61 | 1.26 | 0.17 | 0 |
| Bedrock (async commit) | 20 | 0.60 / 6.54 | 5.25 / 22.4 | 0.60 / 5.16 | 1.08 | 0.12 | 0 |
| etcd (key-value, linearizable reads) | 1 | 0.15 / 0.29 | 0.31 / 0.47 | 0.15 / 0.31 | 0.32 | 0.15 | 0 |
| etcd (key-value, linearizable reads) | 5 | 1.75 / 2.47 | 1.91 / 2.59 | 1.71 / 1.87 | 1.66 | 1.65 | 0 |
| etcd (key-value, linearizable reads) | 10 | 2.52 / 3.96 | 2.60 / 3.94 | 2.49 / 2.57 | 1.76 | 1.60 | 0 |
| etcd (key-value, linearizable reads) | 20 | 4.47 / 8.57 | 4.37 / 8.24 | 4.44 / 4.35 | 1.89 | 1.57 | 0 |



## Latency under load, 100% writes

| system | nodes | read p50 / p99 (ms) | write p50 / p99 (ms) | pooled read / write p50 (ms) | idle write from a follower (ms) | idle read (ms) | errors |
|---|---|---|---|---|---|---|---|
| PostgreSQL (3 Patroni + async replicas) | 1 | 0.00 / 0.00 | 0.20 / 0.22 | — | 0.29 | 0.06 | 0 |
| PostgreSQL (3 Patroni + async replicas) | 5 | 0.00 / 0.00 | 1.57 / 1.86 | — | 1.84 | 0.04 | 0 |
| PostgreSQL (3 Patroni + async replicas) | 10 | 0.00 / 0.00 | 1.92 / 2.44 | — | 1.70 | 0.04 | 0 |
| PostgreSQL (3 Patroni + async replicas) | 20 | 0.00 / 0.00 | 2.36 / 3.82 | — | 1.72 | 0.04 | 0 |
| sqlite_bkrepl | 1 | 0.00 / 0.00 | 0.24 / 0.31 | — | 0.41 | 0.06 | 0 |
| sqlite_bkrepl | 5 | 0.00 / 0.00 | 1.61 / 2.27 | — | 1.46 | 0.04 | 0 |
| sqlite_bkrepl | 10 | 0.00 / 0.00 | 2.53 / 4.60 | — | 1.43 | 0.04 | 0 |
| sqlite_bkrepl | 20 | 0.00 / 0.00 | 5.75 / 17.0 | — | 1.54 | 0.04 | 0 |
| rqlite (weak reads, the default) | 1 | 0.00 / 0.00 | 0.40 / 0.54 | — | 0.61 | 0.10 | 0 |
| rqlite (weak reads, the default) | 5 | 0.00 / 0.00 | 2.51 / 3.59 | — | 2.29 | 0.73 | 0 |
| rqlite (weak reads, the default) | 10 | 0.00 / 0.00 | 3.37 / 5.58 | — | 2.18 | 0.74 | 0 |
| rqlite (weak reads, the default) | 20 | 0.00 / 0.00 | 5.52 / 12.2 | — | 2.23 | 0.75 | 0 |
| dqlite | 1 | 0.00 / 0.00 | 0.25 / 0.29 | — | 0.30 | 0.04 | 0 |
| dqlite | 5 | 0.00 / 0.00 | 14.0 / 183 | — | 1.63 | 0.77 | 0 |
| dqlite | 10 | 0.00 / 0.00 | 23.2 / 173 | — | 1.61 | 0.76 | 0 |
| dqlite | 20 | 0.00 / 0.00 | 59.9 / 511 | — | 1.72 | 0.77 | 0 |
| LiteFS (Consul lease, async replicas) | 1 | 0.00 / 0.00 | 1.05 / 1.18 | — | 1.17 | 0.15 | 0 |
| LiteFS (Consul lease, async replicas) | 5 | 0.00 / 0.00 | 3.52 / 84.5 | — | 2.08 | 0.15 | 0 |
| LiteFS (Consul lease, async replicas) | 10 | 0.00 / 0.00 | 5.99 / 238 | — | 2.33 | 0.16 | 0 |
| LiteFS (Consul lease, async replicas) | 20 | 0.00 / 0.00 | 18.7 / 699 | — | 3.01 | 0.16 | 0 |
| libSQL sqld (fixed primary, async replicas) | 1 | 0.00 / 0.00 | 0.59 / 0.72 | — | 0.63 | 0.30 | 0 |
| libSQL sqld (fixed primary, async replicas) | 5 | 0.00 / 0.00 | 7.17 / 8.89 | — | 2.35 | 0.30 | 0 |
| libSQL sqld (fixed primary, async replicas) | 10 | 0.00 / 0.00 | 14.9 / 17.1 | — | 2.57 | 0.31 | 0 |
| libSQL sqld (fixed primary, async replicas) | 20 | 0.00 / 0.00 | 33.4 / 54.6 | — | 2.80 | 0.32 | 0 |
| Bedrock (async commit) | 1 | 0.00 / 0.00 | 0.12 / 0.15 | — | 0.13 | 0.10 | 0 |
| Bedrock (async commit) | 5 | 0.00 / 0.00 | 0.98 / 1.86 | — | 1.33 | 0.20 | 0 |
| Bedrock (async commit) | 10 | 0.00 / 0.00 | 1.76 / 4.71 | — | 1.26 | 0.17 | 0 |
| Bedrock (async commit) | 20 | 0.00 / 0.00 | 5.56 / 23.2 | — | 1.05 | 0.13 | 0 |
| etcd (key-value, linearizable reads) | 1 | 0.00 / 0.00 | 0.31 / 0.46 | — | 0.32 | 0.15 | 0 |
| etcd (key-value, linearizable reads) | 5 | 0.00 / 0.00 | 1.94 / 2.64 | — | 1.66 | 1.65 | 0 |
| etcd (key-value, linearizable reads) | 10 | 0.00 / 0.00 | 2.64 / 4.08 | — | 1.75 | 1.60 | 0 |
| etcd (key-value, linearizable reads) | 20 | 0.00 / 0.00 | 4.26 / 8.10 | — | 1.89 | 1.57 | 0 |



## Network overhead

| system | nodes | network bytes per read | per write | of which node↔node, per write | peak node↔node traffic |
|---|---|---|---|---|---|
| PostgreSQL (3 Patroni + async replicas) | 1 | 0 B | 1 B | 0 B | 0.0 MB/s |
| PostgreSQL (3 Patroni + async replicas) | 5 | 0 B | 2.7 KB | 2.5 KB | 8.9 MB/s |
| PostgreSQL (3 Patroni + async replicas) | 10 | 32 B | 4.4 KB | 4.2 KB | 22.6 MB/s |
| PostgreSQL (3 Patroni + async replicas) | 20 | 79 B | 6.1 KB | 5.9 KB | 49.7 MB/s |
| sqlite_bkrepl | 1 | 0 B | 0 B | 0 B | 0.0 MB/s |
| sqlite_bkrepl | 5 | 3 B | 2.1 KB | 2.1 KB | 6.7 MB/s |
| sqlite_bkrepl | 10 | 38 B | 3.9 KB | 3.9 KB | 14.9 MB/s |
| sqlite_bkrepl | 20 | 73 B | 6.7 KB | 6.7 KB | 20.7 MB/s |
| rqlite (weak reads, the default) | 1 | 0 B | 0 B | 0 B | 0.0 MB/s |
| rqlite (weak reads, the default) | 5 | 182 B | 2.1 KB | 2.1 KB | 4.2 MB/s |
| rqlite (weak reads, the default) | 10 | 358 B | 3.3 KB | 3.3 KB | 9.5 MB/s |
| rqlite (weak reads, the default) | 20 | 528 B | 5.0 KB | 5.0 KB | 17.5 MB/s |
| dqlite | 1 | 0 B | 0 B | 0 B | 0.0 MB/s |
| dqlite | 5 | 79 B | 20 KB | 19 KB | 15.9 MB/s |
| dqlite | 10 | 125 B | 47 KB | 44 KB | 26.1 MB/s |
| dqlite | 20 | 0 B | 122 KB | 116 KB | 38.9 MB/s |
| LiteFS (Consul lease, async replicas) | 1 | 1 B | 6 B | 0 B | 0.0 MB/s |
| LiteFS (Consul lease, async replicas) | 5 | 0 B | 17 KB | 16 KB | 10.6 MB/s |
| LiteFS (Consul lease, async replicas) | 10 | 0 B | 38 KB | 37 KB | 18.6 MB/s |
| LiteFS (Consul lease, async replicas) | 20 | 0 B | 79 KB | 79 KB | 28.1 MB/s |
| libSQL sqld (fixed primary, async replicas) | 1 | 0 B | 0 B | 0 B | 0.0 MB/s |
| libSQL sqld (fixed primary, async replicas) | 5 | 1 B | 18 KB | 18 KB | 12.3 MB/s |
| libSQL sqld (fixed primary, async replicas) | 10 | 0 B | 39 KB | 39 KB | 26.4 MB/s |
| libSQL sqld (fixed primary, async replicas) | 20 | 0 B | 82 KB | 82 KB | 48.8 MB/s |
| Bedrock (async commit) | 1 | 0 B | 0 B | 0 B | 0.0 MB/s |
| Bedrock (async commit) | 5 | 7 B | 2.0 KB | 2.0 KB | 15.1 MB/s |
| Bedrock (async commit) | 10 | 0 B | 4.4 KB | 4.4 KB | 24.6 MB/s |
| Bedrock (async commit) | 20 | 0 B | 9.0 KB | 9.0 KB | 27.4 MB/s |
| etcd (key-value, linearizable reads) | 1 | 0 B | 0 B | 0 B | 0.0 MB/s |
| etcd (key-value, linearizable reads) | 5 | 1.5 KB | 2.2 KB | 2.2 KB | 6.7 MB/s |
| etcd (key-value, linearizable reads) | 10 | 2.9 KB | 3.4 KB | 3.4 KB | 16.6 MB/s |
| etcd (key-value, linearizable reads) | 20 | 4.9 KB | 4.4 KB | 4.4 KB | 25.6 MB/s |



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

- `PASS` concurrent-writes / writes acknowledged: acked=2407 attempted=2407 errors=map[]
- `PASS` concurrent-writes / replicas identical: map[0:3c1c1b2dcaaf 1:3c1c1b2dcaaf 2:3c1c1b2dcaaf 3:3c1c1b2dcaaf 4:3c1c1b2dcaaf]
- `PASS` concurrent-writes / no acknowledged write lost: acked=2407 lost=0 [] (attempted=2407, rows=2407)
- `PASS` concurrent-writes / no phantom rows: phantoms=0
- `PASS` concurrent-writes / counter within acknowledged bounds: counter=2407 expected in [2407, 2407]
- `PASS` stale-reads-healthy / read after acknowledged write (other nodes): reads=400 stale=400 max-lag=4ms errors=0 (claim: bounded)
- `PASS` leader-kill / new leader elected: n1 -> n4; longest write outage 603ms
- `PASS` leader-kill / replicas identical: map[0:f9545a40ecc3 1:f9545a40ecc3 2:f9545a40ecc3 3:f9545a40ecc3 4:f9545a40ecc3]
- `PASS` leader-kill / no acknowledged write lost: acked=1970 lost=0 [] (attempted=1970, rows=4377)
- `PASS` leader-kill / no phantom rows: phantoms=0
- `PASS` leader-kill / counter within acknowledged bounds: counter=4376 expected in [4376, 4377]
- `PASS` partition-leader-minority / majority side elects a leader: n4 -> n3 after 332ms
- `PASS` partition-leader-minority / minority-side reads after the majority moved on: served=7 (of which >300ms after cut: 0) refused=5
- `PASS` partition-leader-minority / minority side acknowledges no writes: acks from minority-side clients during the partition: 0
- `PASS` partition-leader-minority / replicas identical: map[0:ca6639481e51 1:ca6639481e51 2:ca6639481e51 3:ca6639481e51 4:ca6639481e51]
- `PASS` partition-leader-minority / no acknowledged write lost: acked=5724 lost=0 [] (attempted=5725, rows=10101)
- `PASS` partition-leader-minority / no phantom rows: phantoms=0
- `PASS` partition-leader-minority / counter within acknowledged bounds: counter=10099 expected in [10099, 10100]
- `PASS` isolated-server / isolated node's reads: served=5 (started >300ms after isolation: 0; last served read started 83ms after) refused=4; cut took 33ms to install
- `PASS` isolated-server / isolated node acknowledges no writes: acks: 0
- `PASS` isolated-server / rest of cluster keeps writing: longest write outage 5ms
- `PASS` isolated-server / replicas identical: map[0:a54ea6b1ca6f 1:a54ea6b1ca6f 2:a54ea6b1ca6f 3:a54ea6b1ca6f 4:a54ea6b1ca6f]
- `PASS` isolated-server / no acknowledged write lost: acked=4450 lost=0 [] (attempted=4450, rows=14551)
- `PASS` isolated-server / no phantom rows: phantoms=0
- `PASS` isolated-server / counter within acknowledged bounds: counter=14549 expected in [14548, 14549]
- `PASS` isolated-client / cut-off client gets no acknowledgements: acks while isolated: 0
- `PASS` isolated-client / client recovers after heal: acks after heal: 333; acked=1506 attempted=1506 errors=map[]
- `PASS` isolated-client / replicas identical: map[0:f1eb558ee601 1:f1eb558ee601 2:f1eb558ee601 3:f1eb558ee601 4:f1eb558ee601]
- `PASS` isolated-client / no acknowledged write lost: acked=1506 lost=0 [] (attempted=1506, rows=16057)
- `PASS` isolated-client / no phantom rows: phantoms=0
- `PASS` isolated-client / counter within acknowledged bounds: counter=16055 expected in [16055, 16055]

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

