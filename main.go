// dqbench: prototype nodes, a dqlite node wrapper, a delay proxy, and the test/benchmark
// harness, all in one binary.
//
//	dqbench proto  -i 0 -n 5 -dir D [-bcast]   prototype replica on 127.0.1.(i+1)
//	dqbench dqnode -i 0 -n 5 -dir D            dqlite replica (libdqlite) on 127.0.1.(i+1)
//	dqbench test   [-delay 1ms]                prototype-specific fault tests
//	dqbench matrix [-systems ...] [-sizes 5,10,20] [-writes 0.05,0.1,0.5,0.9]   throughput matrix
//	dqbench faults [-systems ...]              failure-mode tests for every system
//	dqbench sqlserve -db F -addr A             SQLite over HTTP (the application on a LiteFS node)
//
// All commands except proto/dqnode must run as root in a privileged Linux container: they
// set up per-node addresses, link delay and partitions with tc/iptables (see netsim.go).
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"dqbench/godqlite"
	"dqbench/godqlite/bindings"
	"dqbench/proto"
)

func main() {
	log.SetFlags(log.Lmicroseconds)
	if len(os.Args) < 2 {
		fmt.Println("usage: dqbench proxy|proto|dqnode|test|bench ...")
		os.Exit(2)
	}
	cmd, args := os.Args[1], os.Args[2:]
	if cmd != "dqnode" {
		// go-dqlite's init() puts SQLite into single-thread mode (no internal mutexes) for the
		// whole process. Only libdqlite wants that; the prototype (writer + reader pool) and
		// the harness use SQLite from several threads, so switch back to multi-thread mode
		// before the first connection initialises the library.
		if err := bindings.ConfigMultiThread(); err != nil {
			log.Fatalf("sqlite multi-thread mode: %v", err)
		}
	}
	switch cmd {
	case "proto":
		runProtoCmd(args)
	case "dqnode":
		runDQNodeCmd(args)
	case "test":
		runTests(args)
	case "matrix":
		runMatrix(args)
	case "faults":
		runFaults(args)
	case "sqlserve":
		runSQLServe(args)
	default:
		log.Fatalf("unknown command %s", cmd)
	}
}

// ---------------------------------------------------------------- prototype node

func runProtoCmd(args []string) {
	fs := flag.NewFlagSet("proto", flag.ExitOnError)
	i := fs.Int("i", 0, "node index")
	n := fs.Int("n", 5, "cluster size")
	dir := fs.String("dir", "", "data dir")
	bcast := fs.Bool("bcast", false, "broadcast commit path")
	leaderReads := fs.Bool("leader-reads", false, "leader-local serializable reads (dqlite comparison)")
	leaseReads := fs.Bool("lease-reads", false, "experimental bounded-delay local reads")
	hb := fs.Duration("hb", 50*time.Millisecond, "heartbeat")
	fs.Parse(args)
	peers := map[string]string{}
	for j := 0; j < *n; j++ {
		if j != *i {
			peers[fmt.Sprintf("n%d", j)] = hostport(j, protoPeerPort)
		}
	}
	_, err := proto.Start(proto.Config{ID: fmt.Sprintf("n%d", *i), PeerListen: hostport(*i, protoPeerPort),
		ClientAdr: hostport(*i, protoClientPort), Peers: peers, Dir: *dir, Bcast: *bcast, HB: *hb, LeaseReads: *leaseReads, LeaderReads: *leaderReads})
	if err != nil {
		log.Fatal(err)
	}
	waitSignal()
}

// ---------------------------------------------------------------- dqlite node

func dqID(i int) uint64 {
	if i == 0 {
		return godqlite.BootstrapID
	}
	return uint64(i + 1)
}

func runDQNodeCmd(args []string) {
	fs := flag.NewFlagSet("dqnode", flag.ExitOnError)
	i := fs.Int("i", 0, "node index")
	n := fs.Int("n", 5, "cluster size")
	dir := fs.String("dir", "", "data dir")
	fs.Parse(args)
	os.MkdirAll(*dir, 0o755)
	_ = n
	node, err := godqlite.New(dqID(*i), hostport(*i, dqPort), *dir, godqlite.WithBindAddress(hostport(*i, dqPort)))
	if err != nil {
		log.Fatal(err)
	}
	if err := node.Start(); err != nil {
		log.Fatal(err)
	}
	log.Printf("[dq%d] up at %s", *i, hostport(*i, dqPort))
	waitSignal()
	node.Close()
}

// ---------------------------------------------------------------- helpers

func atoi(s string) int {
	v, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		log.Fatal(err)
	}
	return v
}

func waitSignal() {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGTERM, syscall.SIGINT)
	<-ch
}
