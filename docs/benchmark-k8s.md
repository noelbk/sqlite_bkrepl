# Design: running the benchmarks on Kubernetes

Status: proposal. Nothing here is implemented yet.

## Goal

Measure every system under conditions close to a real deployment, while keeping today's
single-host run:

- `make benchmark-local` runs the benchmark matrix and fault tests on one host, inside one
  privileged Docker container. This is what `make matrix faults` does today.
- `make benchmark-k8s` runs the same workload and fault tests on a Kubernetes cluster:
  - one database node per VM, with 2 vCPUs and one local NVMe SSD of its own;
  - one client per node, running on the same VM, like an application next to its database;
  - real network between the nodes, optionally spread over several zones.

Both produce the same JSON (`MatrixResult`, `FaultReport`), so `tools/report.py` and
`tools/charts.py` work on either. The results go to separate directories (`results/` and
`results-k8s/<cluster>/`), and the report can show them side by side.

`benchmark-k8s` works on any Kubernetes cluster that the user's `kubectl` is logged in to and
that meets the requirements below. Creating such a cluster is a separate, optional step, with
a ready-made recipe for GKE.

## What changes, in one picture

```
benchmark-local (today)                    benchmark-k8s
------------------------------------       ------------------------------------------------
one container, one Linux network ns        one agent pod per VM (StatefulSet "dqnode")
node i = uid 2000+i, 127.0.1.(i+1)         node i = pod dqnode-i, its own pod IP
processes started with exec.Command        processes started by the agent in that pod
delay: netem on lo                         delay: real network (+ optional netem per pod)
partitions: iptables on the shared host    partitions: iptables in each pod's own network ns
data: tmpfs                                data: local SSD (emptyDir or hostPath)
clients: goroutines in the harness,        clients: one goroutine in each agent, sharing
  2 per node                                 the VM's 2 vCPUs with the database; the
                                             coordinator collects their latency samples
```

The harness code changes in one place: everything that touches the host (starting and
killing processes, addresses, files, iptables, tc, byte and CPU counters) moves behind a
`Platform` interface with two implementations. The systems' launchers (`systems.go`,
`sys_*.go`) and the workload and fault logic (`matrix.go`, `faults.go`) call the interface
and don't know where they run.

## The Platform interface

Today these helpers are free functions in `netsim.go` and `systems.go`. They become methods:

```go
type Platform interface {
	NodeAddr(i int) string                      // replaces nodeIP: 127.0.1.(i+1) locally, pod IP in k8s
	Spawn(i int, name string, args []string, env []string) error // replaces procs.spawn
	Kill(i int)                                 // SIGKILL node i's process group (replaces procs.kill)
	Exec(i int, name string, args ...string) ([]byte, error)     // runAs, pg_basebackup, fusermount
	ReadFile(i int, path string) ([]byte, error) // ReplicaDigest and other local reads of node data
	DataDir(i int, name string) string          // replaces freshDir and nodeDir

	Partition(groups ...[]host)                 // as today
	Isolate(h host, n int)
	HealAll()
	NetBytes() (repl, total int64)              // node->node bytes and all cross-host bytes
	CPU() (busy, total int64)                   // replaces cpuTicks; summed over the db VMs in k8s

	Dialer(from host) func(ctx context.Context, network, addr string) (net.Conn, error)
	RunClients(spec ClientSpec) ([]ClientResult, error) // the measured part of loadCell
}
```

- **`localPlatform`** wraps the code that exists today. It must produce the same numbers as
  now. Rerunning the local matrix and comparing it with the current `results/` is the
  regression test for the refactor.
- **`k8sPlatform`** sends each call to the agent on node i over a small HTTP/JSON API, except
  `NodeAddr`, which it looks up once. `RunClients` fans out to every agent and merges what
  they return.

Each `System` also gains a `Ports() []int` method listing its database ports, for example
7200 and 7300 for the prototype and 5432 and 8008 for PostgreSQL. In k8s, partitions and byte
counters match only these ports, so the harness can never cut its own control connection to
an agent.

## The agent

The agent is `dqbench agent`, a new subcommand in the same binary and image. It runs as PID 1
in each `dqnode-i` pod and serves:

| endpoint | does |
|---|---|
| `POST /spawn` | starts a database process (name, args, env, log file), in its own process group |
| `POST /kill` | sends SIGKILL to the process group: a `kill -9` crash, as today |
| `POST /exec` | runs a command and returns its output (`pg_basebackup`, `fusermount3`, `pkill`) |
| `GET /file` | reads a file under the data directory |
| `POST /net` | installs or removes iptables DROP rules for given peers and ports; optional netem delay to given peers |
| `GET /counters` | byte counters per peer (iptables, matched on `Ports()`) and `/proc/stat` CPU ticks |
| `POST /clients` | runs a workload cell's clients on this node and returns raw latency samples and counts |
| `GET /healthz` | readiness; the coordinator also uses it to spot a restarted pod |

The agent holds no state between cells beyond the processes it started. `POST /reset`
kills them all and empties the data directory between systems. That matches what
`freshDir` does locally.

**Each node is a 2-vCPU VM with one local disk and one client.** This is a typical small
production node. The client models the application on that host: one closed-loop client per
node, running in the agent (`-clients-per-node 1`). Several findings depend on the client
being on the same host: local reads in sqlite_bkrepl, LiteFS, Bedrock and PostgreSQL avoid a
network round trip.

Nothing is pinned. The database, the client, the agent and Kubernetes' own daemons share the
2 vCPUs, as an application and its database would. A closed-loop client with one request
in flight uses little CPU, and the cell records CPU busy per VM, so saturation is visible. On
a 2-vCPU node, Kubernetes reserves part of a core for itself, so the pod can't get two whole
cores. It requests what the node offers instead (about 1.8 CPU, Burstable QoS).

**Latency is measured where the request is made,** so the clocks of different VMs never need
to agree. The coordinator merges the samples exactly as `wpct` does today. Time-ordering
checks in the fault tests (did a read start after a write was acknowledged?) run in the
coordinator, which dials nodes through the `Dialer`. All the timestamps they compare come
from one clock.

## Cluster layout

```
namespace dqbench
├── StatefulSet dqnode      N replicas (N = largest cluster size, default 20)
│     pod anti-affinity: one per Kubernetes node (required; "preferred" in pack mode)
│     nodeSelector: dqbench/role=db (optional)
│     CPU request ≈ the node's allocatable (about 1.8 of 2 vCPUs); no CPU limit
│     securityContext: privileged (iptables, tc, and FUSE for LiteFS)
│     volume /data: emptyDir by default, or a hostPath given at deploy time
├── Service dqnode          headless; stable names dqnode-i.dqnode.dqbench.svc
└── Job dqbench-coordinator 1 pod, nodeSelector dqbench/role=coordinator (optional)
      runs `dqbench matrix -platform k8s` and then `dqbench faults -platform k8s`
      writes results to /results; the Makefile copies them out with kubectl cp
```

- **Smaller cluster sizes** use the first n agents (`dqnode-0` … `dqnode-(n-1)`), and the rest
  stay idle. Cluster size is a harness parameter, as it is today.
- **Pod networking is the default, not `hostNetwork`.** Each pod's iptables and netem rules
  live in its own network namespace, so they can't disturb the VM, the kubelet or other
  pods, and the design works on any network plugin. The cost is the network plugin's extra
  hop, typically 10–50 µs, which is small next to a 0.5–1 ms cross-zone round trip.
  `-host-network` is available for people who want to remove that hop. It then requires the
  nodes to have no other workloads, and rules are scoped by `Ports()`.
- **The coordinator** runs no database and needs no Kubernetes API access, so there is no
  RBAC. It finds the agents through DNS on the headless Service.

### Local disk

The goal is one local NVMe SSD per database VM. How you get one depends on the provider, so
`benchmark-k8s` takes a parameter rather than hard-coding one:

- `K8S_DATA=emptydir` (default): `/data` is an `emptyDir`. It lives on the local SSD when the
  node pool is set up for that (on GKE, `--ephemeral-storage-local-ssd`), and on the boot
  disk otherwise. The harness records which, from `/proc/mounts` and the device name, in
  every result, so results from network disks can't be mistaken for local-SSD results.
- `K8S_DATA=hostpath:/mnt/disks/ssd0`: a host directory, for clusters where local SSDs are
  mounted at a known path.

### Network

- **Real delay:** spread the database nodes over three zones in one region. That gives
  0.5–1 ms round trips with real jitter, and no netem.
- **Emulated delay:** `K8S_DELAY=1ms` adds netem on each pod's interface, filtered to
  traffic towards other `dqnode` pods. This gives numbers comparable with the local run.
- **Partitions:** the fault tests' partition and isolation scenarios become DROP rules in
  each pod, matched on peer pod IP and `Ports()`. For "isolated client" scenarios, the
  coordinator's pod IP plays the client host.

### Preemption and restarts

Spot VMs can disappear mid-run, and a pod can be rescheduled. The coordinator watches every
agent's `/healthz` and its boot ID during each cell. If one changes:

- in the matrix, the cell is discarded and rerun, up to 3 times;
- in the fault tests, the scenario is marked `INVALID (node lost)` rather than PASS or FAIL;
- the event is recorded in the result JSON.

A deliberate `kill -9` stops the database process only; the agent stays up. The two cases
therefore can't be confused.

## Make targets

```
make benchmark-local                   # today's matrix + faults, unchanged (matrix/faults stay as aliases)
make benchmark-k8s                     # image -> push -> deploy -> run -> collect -> delete
    K8S_IMAGE=REGISTRY/sqlite-bkrepl   # required: a registry the cluster can pull from
    K8S_NODES=20                       # StatefulSet size = largest cluster size
    K8S_DATA=emptydir                  # or hostpath:/path
    K8S_DELAY=                         # empty = real network; e.g. 1ms to emulate
    K8S_PACK=0                         # 1 = allow several agents per Kubernetes node (smoke tests only)
    MATRIX_ARGS=... FAULT_ARGS=...     # as today
make benchmark-k8s-clean               # delete the namespace (after an interrupted run)
make gke-cluster / gke-delete          # optional: create or delete a suitable GKE cluster
```

`benchmark-k8s` steps:

1. `docker buildx build --platform linux/amd64` (or `K8S_PLATFORM=linux/arm64`) and push to
   `K8S_IMAGE`. Most cloud VMs are amd64, while a Mac is arm64, so the image is
   cross-built. Bedrock's source build under emulation is slow (tens of minutes), so the
   Dockerfile should build that stage natively with a cross compiler, or cache it.
2. `kubectl apply` the namespace, StatefulSet, Service and coordinator Job from `deploy/k8s/`
   (plain YAML with kustomize overlays, so there's no Helm dependency). Wait for all agents
   to be ready.
3. Follow the coordinator's log. When it finishes, `kubectl cp` its `/results` into
   `results-k8s/<context>-<date>/`.
4. Delete the namespace, including after a failure (a `trap` in the recipe).

These targets need `kubectl` on the host, logged in to the target cluster, along with
whatever credential plugin that cluster uses (for GKE, `gke-gcloud-auth-plugin`). This is
the one exception to "the host needs only Docker and make". That login is what decides
which cluster you use. Before deploying anything, the Makefile prints
`kubectl config current-context` and the node count, so it's obvious which cluster will run
the benchmark.

## Portability

`benchmark-k8s` works on any cluster where:

| requirement | why |
|---|---|
| `kubectl` can create a namespace, StatefulSet, Service and Job | deploy |
| privileged pods are allowed (namespace label `pod-security.kubernetes.io/enforce=privileged`) | iptables and netem in the pod; `/dev/fuse` and `SYS_ADMIN` for LiteFS |
| at least `K8S_NODES` + 1 schedulable Linux nodes (fewer with `K8S_PACK=1`) | one database node per VM, plus the coordinator |
| the image's architecture matches the nodes' | `K8S_PLATFORM` |
| the cluster can pull from `K8S_IMAGE` | push to a registry it trusts; for kind, `kind load docker-image` instead |
| the `ip_tables`/`nf_tables` and `sch_netem` kernel modules | partitions and emulated delay |

That includes GKE Standard, EKS (EC2 nodes), AKS, k3s, and kind or minikube for smoke tests
with `K8S_PACK=1`.

It excludes GKE Autopilot and EKS Fargate, which don't allow privileged pods. OpenShift needs
the service account added to the `privileged` SCC.

The image ships `iptables-nft`. Because each pod has its own network namespace, the rules
never mix with the host's backend. This is one more reason pod networking is the default.

Only cluster creation is provider-specific, so it lives apart from the benchmark, in
`deploy/gke/`. A cluster built by hand with the same properties works just as well.

## Recommended GKE cluster (`make gke-cluster`)

- Zonal or regional GKE Standard. Not Autopilot.
- Node pool `db`:
  - `K8S_NODES` × `n2-standard-2` (2 vCPU, 8 GB) with one 375 GB local NVMe SSD. The
    newer C3 and C3D families have no 2-vCPU machine with local SSD; their smallest is
    4 vCPU. `n2d-standard-2` (AMD) also works.
  - `--ephemeral-storage-local-ssd count=1`, so `emptyDir` lands on the SSD;
  - `--spot` optional;
  - label `dqbench/role=db`;
  - spread over `--node-locations` with three zones, or a single zone.
- Node pool `coord`: 1 × `n2-standard-4`, on-demand, label `dqbench/role=coordinator`. It
  runs only the coordinator and the fault tests' probes.
- Cells stay at 2 s warm-up and 10 s measured. A full run takes roughly 3–4 hours, mostly
  starting and stopping clusters.
- Rough cost, from list prices remembered rather than checked:
  - each database VM is about $0.14/hr on-demand ($0.10 for the VM, $0.04 for the SSD), and
    a few cents per hour on spot;
  - for 20 database VMs and the coordinator: about $3/hr on-demand, or $1/hr on spot;
  - per full run: about $2–5 on spot, $10–12 on-demand, plus under $2 of traffic between
    zones.

  Use spot while developing and on-demand for published numbers.
- `make gke-delete` deletes the cluster. Leaving one running costs $1–3/hr.

## Plan

1. **Platform interface, local only.**
   - Move today's helpers behind `localPlatform`.
   - Add `Ports()` to each system.
   - Rerun the local matrix and fault tests and compare them with `results/`. Nothing should
     change beyond run-to-run noise.
   - About 1–2 days.
2. **Agent and `k8sPlatform`.**
   - Write the agent and the remote platform.
   - Run the fault tests on kind with `K8S_PACK=1`.
   - About 2–3 days.
3. **Clients in the agents.**
   - Split `loadCell` into the part that runs clients (`RunClients`) and the part that
     merges results.
   - Run one client per node, in the agent (`-clients-per-node 1`).
   - About 1–2 days.
4. **Manifests, Makefile, multi-arch image.** About 1 day.
5. **GKE recipe and first real runs.**
   - Check preemption handling.
   - Compare the 1 ms emulated delay with the local run before trusting the cross-zone
     numbers.
   - About 1–2 days.

## Open questions

- **Clients on separate VMs:** should there be an option for this, to model applications on
  their own servers? It's easy to add later with `RunClients` running in the coordinator.
- **Crash depth:** is `kill -9` enough, or should a fault scenario also delete the VM or pod?
  That is closer to a real machine failure, but slower: a new VM takes about a minute.
- **PostgreSQL's async replicas:** they are cloned with `pg_basebackup` from the primary over
  the network. At 20 nodes on network-attached disk this takes minutes, and less on local
  SSD. Is that acceptable in the matrix's setup time?
