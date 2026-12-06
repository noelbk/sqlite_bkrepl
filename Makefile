# Everything runs in Docker containers; the host needs only docker and make.
#
#   make run       tests, TLA+ model checks, benchmark matrix (3 runs), fault tests, report
#   make help      list targets
#
# The benchmark containers run --privileged: the harness uses tc/netem for network delay,
# iptables for partitions and mounts a tmpfs for node data.

IMAGE       ?= sqlite-bkrepl-base
PYTHON      ?= python:3.12-slim
JAVA        ?= eclipse-temurin:21-jre
TLA_VERSION ?= v1.7.4
TLA_JAR     := tla/tools/tla2tools.jar
RUNS        ?= matrix matrix-b matrix-c
MATRIX_ARGS ?=
FAULT_ARGS  ?=

DOCKER := docker run --rm -v $(CURDIR):/src -w /src
BENCH  := $(DOCKER) --privileged $(IMAGE) sh -c
BUILD  := go build -o /tmp/dqbench .

# TLA+ configurations: SAFE ones must pass, BUG ones must find the violation they document.
#   MCBcastRaftBug2:    receivers count acks from any leader, not the entry's own (Raft fig. 8)
#   MCLease10_timing3:  election timeout shorter than 2 leases + delay
#   MCLease_leaderL:    leader votes as soon as its lease lapses
#   MCLeaseS_nosticky:  followers vote while they still hear a leader
TLA_SAFE := MCBcastRaft.tla:MCBcastRaftSafe2.cfg \
            MCLease.tla:MCLease10_safe.cfg
TLA_BUG  := MCBcastRaft.tla:MCBcastRaftBug2.cfg \
            MCLease.tla:MCLease10_timing3.cfg \
            MCLease.tla:MCLease_leaderL.cfg \
            MCLease.tla:MCLeaseS_nosticky.cfg

.PHONY: run help image test tla matrix faults report clean

run: test tla matrix faults report ## everything: tests, model checks, benchmarks, report

help: ## list targets
	@grep -hE '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | sed 's/:.*## /\t/' | expand -t 12

image: ## build the base image (Go, libdqlite, rqlite, PostgreSQL 16 + Patroni + etcd)
	docker build --target base -t $(IMAGE) .

test: image ## go vet and unit/cluster tests (race detector)
	$(DOCKER) $(IMAGE) sh -c 'go vet . ./proto ./sqlite && go test -race ./proto ./sqlite'

$(TLA_JAR):
	mkdir -p $(dir $@)
	$(DOCKER) $(JAVA) sh -c 'curl -fsSL -o $@ https://github.com/tlaplus/tlaplus/releases/download/$(TLA_VERSION)/tla2tools.jar'

tla: $(TLA_JAR) ## TLC model checks (safe configs pass, bug configs must fail)
	@set -e; for pair in $(TLA_SAFE); do spec=$${pair%%:*}; cfg=$${pair##*:}; \
	  echo "== $$cfg (expect: no violation)"; \
	  $(DOCKER) -w /src/tla $(JAVA) java -XX:+UseParallelGC -cp tools/tla2tools.jar tlc2.TLC \
	    -deadlock -workers auto -metadir /tmp/tlc -config $$cfg $$spec > tla/$$cfg.out 2>&1 \
	    || { tail -40 tla/$$cfg.out; echo "FAIL: $$cfg"; exit 1; }; \
	  grep -E "states generated|No error" tla/$$cfg.out | tail -2; done
	@set -e; for pair in $(TLA_BUG); do spec=$${pair%%:*}; cfg=$${pair##*:}; \
	  echo "== $$cfg (expect: invariant violated)"; \
	  if $(DOCKER) -w /src/tla $(JAVA) java -XX:+UseParallelGC -cp tools/tla2tools.jar tlc2.TLC \
	    -deadlock -workers auto -metadir /tmp/tlc -config $$cfg $$spec > tla/$$cfg.out 2>&1; \
	  then echo "FAIL: $$cfg found no violation"; exit 1; fi; \
	  grep -m1 -E "Invariant .* is violated" tla/$$cfg.out; done

matrix: image ## throughput/latency/bandwidth matrix, 3 runs (MATRIX_ARGS=... to narrow)
	$(BENCH) '$(BUILD) && for o in $(RUNS); do echo "== $$o"; \
	  /tmp/dqbench matrix $(MATRIX_ARGS) -out results/$$o.json > results/$$o.log 2>&1 \
	  || { tail -20 results/$$o.log; exit 1; }; done'

faults: image ## partition, isolation, crash and stale-read tests
	$(BENCH) '$(BUILD) && /tmp/dqbench faults $(FAULT_ARGS) -out results/faults.json > results/faults.log 2>&1; \
	  s=$$?; grep -A10 SUMMARY results/faults.log; exit $$s'

report: ## tables and charts from results/ into article/
	$(DOCKER) $(PYTHON) sh -c 'python3 tools/report.py article results article && python3 tools/charts.py results article'

clean: ## remove TLC output and the downloaded TLA+ tools (keeps results/)
	rm -rf tla/*.out tla/states tla/tools/tla2tools.jar
