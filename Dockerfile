# Benchmark/fault-test image: the prototype, dqlite (libdqlite), rqlite and PostgreSQL 16 with
# Patroni + etcd on one Ubuntu 24.04 host. Run privileged (tc/iptables):
#   docker build -t dqbench . && docker run --rm --privileged -v $PWD/results:/src/results dqbench matrix
FROM golang:1.24.13 AS tools
ENV GOTOOLCHAIN=auto CGO_ENABLED=1
RUN git clone -q --depth 1 --branch v8.36.4 https://github.com/rqlite/rqlite /rq && \
    cd /rq && go build -o /go/bin/rqlited ./cmd/rqlited

FROM golang:1.24.13 AS toolchain

FROM ubuntu:24.04 AS base
RUN apt-get update && apt-get install -y --no-install-recommends build-essential ca-certificates git \
      libdqlite-dev libraft-dev libsqlite3-dev postgresql-16 patroni etcd-server iproute2 iptables conntrack procps && \
    rm -rf /var/lib/apt/lists/*
# one OS user per node (uid 2000+i): per-node traffic marking, SNAT and partitions match on it
RUN for i in $(seq 0 99); do groupadd -g $((2000+i)) n$i && useradd -u $((2000+i)) -g $((2000+i)) -M -s /usr/sbin/nologin n$i; done
COPY --from=toolchain /usr/local/go /usr/local/go
COPY --from=tools /go/bin/rqlited /usr/local/bin/
ENV PATH="/usr/local/go/bin:${PATH}"
WORKDIR /src

FROM base
COPY . .
RUN go vet . ./proto ./sqlite && go test ./proto ./sqlite && go build -o /usr/local/bin/dqbench .
ENTRYPOINT ["dqbench"]
CMD ["matrix"]
