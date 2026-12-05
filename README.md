# dqbench: SQLite-over-Raft prototype vs dqlite

- `proto/` – prototype replica (Go): own Raft, local reads within ~2 heartbeats, two commit paths
  (`raft`: ~2 RTT via leader; `-bcast`: receiver broadcasts the write, leader orders it by reference,
  followers ack the order straight to the receiver, ~1.5 RTT), optional speculative execution (`-spec`),
  receiver-chosen random seed + timestamp, CURRENT_* rewrite, per-write checksums.
- `sqlite/` – minimal cgo binding to system libsqlite3.
- `godqlite/` – trimmed copy of canonical/go-dqlite v1.21.0 (Apache-2.0, see godqlite/LICENSE) with
  its pkg/errors, Rican7/retry and yaml dependencies replaced by small local stand-ins.
- `main.go` – delay proxy, node launchers; `test.go` – fault tests; `bench.go` – benchmark.

Build (Ubuntu 24.04): `apt install libdqlite-dev libraft-dev libsqlite3-dev`, then `go build -o dqbench .`
Run: `./dqbench test` (all 4 variants) and `./dqbench bench -delays 500us,5ms,20ms`.
Results: RESULTS.md.

## Update (read lease, stickiness, TLA+)
- Early execution removed. Reads use a leader lease (appends carry a lease flag; followers read
  within 2 heartbeats of a lease-carrying append). Leader stickiness: followers ignore votes for
  300 ms after leader contact; the leader ignores them while a majority was in contact within 300 ms.
- `tla/BcastRaft.tla` (commit path) and `tla/LeaseRead.tla` (read lease) with TLC configs:
  `MCBcastRaftSafe2.cfg` / `MCBcastRaftBug2.cfg`, `MCLease10_safe.cfg`, `MCLease_leaderL.cfg`,
  `MCLeaseS_nosticky.cfg`, `MCLease10_timing3.cfg`. Run with
  `java -cp tla2tools.jar tlc2.TLC -deadlock -config <cfg> MCBcastRaft.tla|MCLease.tla`.
