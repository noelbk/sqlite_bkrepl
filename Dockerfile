# Benchmark/fault-test image: the prototype, dqlite (libdqlite), rqlite, PostgreSQL 16 with
# Patroni + etcd, etcd 3.6, LiteFS (+ Consul for its lease), libSQL's sqld and Bedrock, all on one
# Ubuntu 24.04 host. Binaries come from each project's official image where there is one;
# rqlite and Bedrock are built from pinned sources. Run privileged (tc/iptables):
#   docker build -t dqbench . && docker run --rm --privileged -v $PWD/results:/src/results dqbench matrix
FROM golang:1.24.13 AS tools
ENV GOTOOLCHAIN=auto CGO_ENABLED=1
RUN git clone -q --depth 1 --branch v8.36.4 https://github.com/rqlite/rqlite /rq && \
    cd /rq && go build -o /go/bin/rqlited ./cmd/rqlited

FROM golang:1.24.13 AS toolchain

# Expensify publishes no Bedrock image. Upstream builds with clang; -Werror is dropped because
# newer compilers warn where upstream's doesn't.
FROM ubuntu:24.04 AS bedrock
ARG BEDROCK_COMMIT=07ec01d1cb9ffd8967c2a8b244ede45f1aabdd47
RUN apt-get update && apt-get install -y --no-install-recommends build-essential clang ca-certificates git \
      libpcre2-dev zlib1g-dev libzstd-dev libssl-dev pkg-config python-is-python3 python3-jinja2 python3-jsonschema && \
    rm -rf /var/lib/apt/lists/*
RUN git clone -q https://github.com/Expensify/Bedrock /bedrock && cd /bedrock && git checkout -q $BEDROCK_COMMIT && \
    git submodule update -q --init --recursive 2>/dev/null; sed -i "s/ -Werror / /" Makefile && \
    make -j8 CC=clang CXX=clang++ bedrock > /tmp/build.log 2>&1 || { tail -40 /tmp/build.log; false; }

FROM gcr.io/etcd-development/etcd:v3.6.6 AS etcd
FROM hashicorp/consul:1.21.5 AS consul
FROM flyio/litefs:0.5.11 AS litefs
FROM ghcr.io/tursodatabase/libsql-server:v0.24.33 AS sqld

FROM ubuntu:24.04 AS base
RUN apt-get update && apt-get install -y --no-install-recommends build-essential ca-certificates git \
      libdqlite-dev libraft-dev libsqlite3-dev postgresql-16 patroni etcd-server iproute2 iptables conntrack procps \
      fuse3 libpcre2-8-0 libzstd1 libssl3 && \
    rm -rf /var/lib/apt/lists/*
# one OS user per node (uid 2000+i): per-node traffic marking, SNAT and partitions match on it
RUN for i in $(seq 0 99); do groupadd -g $((2000+i)) n$i && useradd -u $((2000+i)) -g $((2000+i)) -M -s /usr/sbin/nologin n$i; done
COPY --from=toolchain /usr/local/go /usr/local/go
COPY --from=tools /go/bin/rqlited /usr/local/bin/
# etcd-bench: the standalone etcd under test (Ubuntu's etcd-server 3.4 stays as Patroni's store)
COPY --from=etcd /usr/local/bin/etcd /usr/local/bin/etcd-bench
COPY --from=consul /bin/consul /usr/local/bin/
COPY --from=litefs /usr/local/bin/litefs /usr/local/bin/
COPY --from=sqld /bin/sqld /usr/local/bin/
COPY --from=bedrock /bedrock/bedrock /usr/local/bin/
RUN echo user_allow_other >> /etc/fuse.conf
ENV PATH="/usr/local/go/bin:${PATH}"
WORKDIR /src
# Go modules live in the image, so builds in `docker run --rm` containers don't download them
COPY go.mod go.sum ./
RUN go mod download

FROM base
COPY . .
RUN go vet . ./proto ./sqlite && go test ./proto ./sqlite && go build -o /usr/local/bin/dqbench .
ENTRYPOINT ["dqbench"]
CMD ["matrix"]
