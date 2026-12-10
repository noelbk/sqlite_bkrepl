# Everything runs in Docker containers; the host needs only docker and make.
#
#   make run       tests, TLA+ model checks, benchmark matrix (3 runs), fault tests, report
#   make help      list targets
#
# The benchmark containers run --privileged: the harness uses tc/netem for network delay,
# iptables for partitions and mounts a tmpfs for node data.
#
# Nothing is installed on the host. A run leaves only files in this directory and Docker
# images: `make clean` removes the run's scratch output (TLC output, logs), `make distclean`
# also removes the downloaded TLA+ tools and the Docker images listed in DOCKER_IMAGES.

IMAGE       ?= sqlite-bkrepl-base
PYTHON      ?= python:3.12-slim
JAVA        ?= eclipse-temurin:21-jre
TLA_VERSION ?= v1.7.4
TLA_JAR     := tla/tools/tla2tools.jar
RUNS        ?= matrix matrix-b matrix-c
MATRIX_ARGS ?= -fsync 100us
FAULT_ARGS  ?=

# Images a run builds or pulls (the Dockerfile's build stages and the images it copies binaries from).
DOCKER_IMAGES := $(IMAGE) $(PYTHON) $(JAVA) golang:1.24.13 ubuntu:24.04 \
                 gcr.io/etcd-development/etcd:v3.6.6 hashicorp/consul:1.21.5 flyio/litefs:0.5.11 \
                 ghcr.io/tursodatabase/libsql-server:v0.24.33

DOCKER := docker run --rm -e PYTHONDONTWRITEBYTECODE=1 -v $(CURDIR):/src -w /src
BENCH  := $(DOCKER) --privileged $(IMAGE) sh -c
# The harness binary lives only inside the (--rm) container.
BIN    := /tmp/dqbench-bin
BUILD  := go build -o $(BIN) .

# TLA+ configurations: SAFE ones must pass, BUG ones must find the violation they document.
#   MCBcastRaftDurableSmall: async log writes, 1 crash, 2 terms (exhaustive in ~20 min)
#   MCBcastRaftBug2:     receivers count acks from any leader, not the entry's own (Raft fig. 8)
#   MCBcastRaftAckEarly: followers ack entries before they are on disk
#   MCBcastRaftAckOldTerm(Small): followers ack after moving to a newer term
#   MCLease10_timing3:   election timeout shorter than 2 leases + delay
#   MCLease_leaderL:     leader votes as soon as its lease lapses
#   MCLeaseS_nosticky:   followers vote while they still hear a leader
# TLA_LONG (make tla-long) are larger safe configurations that take many hours.
TLA_SAFE := MCBcastRaft.tla:MCBcastRaftDurableSmall.cfg \
            MCLease.tla:MCLease10_safe.cfg
TLA_BUG  := MCBcastRaft.tla:MCBcastRaftBug2.cfg \
            MCBcastRaft.tla:MCBcastRaftAckEarly.cfg \
            MCBcastRaft.tla:MCBcastRaftAckOldTermSmall.cfg \
            MCBcastRaft.tla:MCBcastRaftAckOldTerm.cfg \
            MCLease.tla:MCLease10_timing3.cfg \
            MCLease.tla:MCLease_leaderL.cfg \
            MCLease.tla:MCLeaseS_nosticky.cfg
TLA_LONG := MCBcastRaft.tla:MCBcastRaftDurable.cfg \
            MCBcastRaft.tla:MCBcastRaftSafe2.cfg

.PHONY: run help image test proto tla tla-long matrix faults report clean distclean

run: test tla matrix faults report ## everything: tests, model checks, benchmarks, report

help: ## list targets
	@grep -hE '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | sed 's/:.*## /\t/' | expand -t 12

image: ## build the base image (Go, libdqlite, rqlite, PostgreSQL 16 + Patroni + etcd)
	docker build --target base -t $(IMAGE) .

test: image ## go vet and unit/cluster tests (race detector)
	$(DOCKER) $(IMAGE) sh -c 'go vet . ./proto ./sqlite && go test -race ./proto ./sqlite'

proto: ## regenerate proto/wire from msg.proto (protoc + protoc-gen-go + vtprotobuf, pinned in go.mod)
	$(DOCKER) golang:1.24.13 sh -c 'apt-get update -qq && apt-get install -y -qq protobuf-compiler >/dev/null && \
	  go build -o /tmp/bin/ google.golang.org/protobuf/cmd/protoc-gen-go github.com/planetscale/vtprotobuf/cmd/protoc-gen-go-vtproto && \
	  PATH=/tmp/bin:$$PATH protoc -I proto/wire --go_out=. --go_opt=module=dqbench \
	    --go-vtproto_out=. --go-vtproto_opt=module=dqbench,features=marshal+unmarshal+size proto/wire/msg.proto'

$(TLA_JAR):
	mkdir -p $(dir $@)
	$(DOCKER) $(JAVA) sh -c 'curl -fsSL -o $@ https://github.com/tlaplus/tlaplus/releases/download/$(TLA_VERSION)/tla2tools.jar'

TLC = $(DOCKER) -w /src/tla $(JAVA) java -XX:+UseParallelGC -cp tools/tla2tools.jar tlc2.TLC \
	-deadlock -workers auto -metadir /tmp/tlc
define tla_safe
	@set -e; for pair in $(1); do spec=$${pair%%:*}; cfg=$${pair##*:}; \
	  echo "== $$cfg (expect: no violation)"; \
	  $(TLC) -config $$cfg $$spec > tla/$$cfg.out 2>&1 \
	    || { tail -40 tla/$$cfg.out; echo "FAIL: $$cfg"; exit 1; }; \
	  grep -E "states generated|No error" tla/$$cfg.out | tail -2; done
endef

tla: $(TLA_JAR) ## TLC model checks, ~30 min (safe configs pass, bug configs must fail)
	$(call tla_safe,$(TLA_SAFE))
	@set -e; for pair in $(TLA_BUG); do spec=$${pair%%:*}; cfg=$${pair##*:}; \
	  echo "== $$cfg (expect: invariant violated)"; \
	  if $(TLC) -config $$cfg $$spec > tla/$$cfg.out 2>&1; \
	  then echo "FAIL: $$cfg found no violation"; exit 1; fi; \
	  grep -m1 -E "Invariant .* is violated" tla/$$cfg.out; done

tla-long: $(TLA_JAR) ## larger safe TLC configurations (many hours)
	$(call tla_safe,$(TLA_LONG))

matrix: image ## throughput/latency/bandwidth matrix, 3 runs (MATRIX_ARGS=... to narrow)
	$(BENCH) '$(BUILD) && for o in $(RUNS); do echo "== $$o"; \
	  $(BIN) matrix $(MATRIX_ARGS) -out results/$$o.json > results/$$o.log 2>&1 \
	  || { tail -20 results/$$o.log; exit 1; }; done'

faults: image ## partition, isolation, crash and stale-read tests
	$(BENCH) '$(BUILD) && $(BIN) faults $(FAULT_ARGS) -out results/faults.json > results/faults.log 2>&1; \
	  s=$$?; grep -A10 SUMMARY results/faults.log; exit $$s'

report: ## tables and charts from results/ into article/
	$(DOCKER) $(PYTHON) sh -c 'python3 tools/report.py results article && python3 tools/charts.py results article'

clean: ## remove scratch output of a run: TLC output and traces, logs (keeps results/*.json and article/)
	rm -rf tla/states tools/__pycache__
	rm -f tla/*.out tla/*_TTrace_* results/*.log

distclean: clean ## also remove the downloaded TLA+ tools and this project's Docker images
	rm -rf tla/tools
	-docker image rm $(DOCKER_IMAGES) 2>/dev/null
	@echo "Docker's build cache is shared with other projects; reclaim it with 'docker builder prune' if you want."
