// dqbench: prototype nodes, a dqlite node wrapper, a delay proxy, and the test/benchmark
// harness, all in one binary.
//
//	dqbench proxy  -delay 5ms -map 9001=7201,9002=7202     one-way delay on each link
//	dqbench proto  -i 0 -n 5 -dir D [-bcast]               prototype replica
//	dqbench dqnode -i 0 -n 5 -dir D                        dqlite replica (libdqlite)
//	dqbench test   [-delay 1ms]                            fault tests, both commit paths
//	dqbench bench  [-delays 0.5ms,5ms,20ms] [-dur 20s]      benchmark matrix
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"os/signal"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"dqbench/godqlite"
	"dqbench/proto"
)

const (
	protoPeerBase   = 7200
	protoClientBase = 7300
	dqBase          = 7400
	proxyBase       = 9000
)

func addr(port int) string { return fmt.Sprintf("127.0.0.1:%d", port) }

// proxyPort is the delay-proxy port carrying traffic from node i to node j.
func proxyPort(i, j int) int { return proxyBase + i*10 + j }

func main() {
	log.SetFlags(log.Lmicroseconds)
	if len(os.Args) < 2 {
		fmt.Println("usage: dqbench proxy|proto|dqnode|test|bench ...")
		os.Exit(2)
	}
	cmd, args := os.Args[1], os.Args[2:]
	switch cmd {
	case "proxy":
		runProxyCmd(args)
	case "proto":
		runProtoCmd(args)
	case "dqnode":
		runDQNodeCmd(args)
	case "test":
		runTests(args)
	case "bench":
		runBench(args)
	default:
		log.Fatalf("unknown command %s", cmd)
	}
}

// ---------------------------------------------------------------- delay proxy

func runProxyCmd(args []string) {
	fs := flag.NewFlagSet("proxy", flag.ExitOnError)
	delay := fs.Duration("delay", 0, "one-way delay")
	m := fs.String("map", "", "listenPort=targetPort,...")
	fs.Parse(args)
	for _, pair := range strings.Split(*m, ",") {
		lr := strings.SplitN(pair, "=", 2)
		l, err := net.Listen("tcp", addr(atoi(lr[0])))
		if err != nil {
			log.Fatal(err)
		}
		go serveProxy(l, addr(atoi(lr[1])), *delay)
	}
	waitSignal()
}

func serveProxy(l net.Listener, target string, d time.Duration) {
	for {
		c, err := l.Accept()
		if err != nil {
			return
		}
		go func(c net.Conn) {
			t, err := net.DialTimeout("tcp", target, time.Second)
			if err != nil {
				c.Close()
				return
			}
			c.(*net.TCPConn).SetNoDelay(true)
			t.(*net.TCPConn).SetNoDelay(true)
			go delayPipe(c, t, d)
			go delayPipe(t, c, d)
		}(c)
	}
}

// All links share one delay, so chunks become due in arrival order: a single FIFO and a
// single OS thread sleeping with nanosleep (precise, unlike Go timers, which have ~1ms
// granularity here) delivers every chunk exactly d after it was read, without spinning.
type chunk struct {
	at    time.Time
	dst   net.Conn
	b     []byte
	close net.Conn // non-nil: close this conn (after earlier data was delivered)
}

var (
	proxyQ    = make(chan chunk, 1<<18)
	schedOnce sync.Once
)

func scheduler() {
	runtime.LockOSThread()
	for ck := range proxyQ {
		if w := time.Until(ck.at); w > 0 {
			ts := syscall.NsecToTimespec(w.Nanoseconds())
			for syscall.Nanosleep(&ts, &ts) == syscall.EINTR {
			}
		}
		if ck.close != nil {
			ck.dst.Close()
			ck.close.Close()
			continue
		}
		ck.dst.Write(ck.b)
	}
}

func delayPipe(src, dst net.Conn, d time.Duration) {
	schedOnce.Do(func() { go scheduler() })
	buf := make([]byte, 1<<16)
	for {
		n, err := src.Read(buf)
		if n > 0 {
			proxyQ <- chunk{at: time.Now().Add(d), dst: dst, b: append([]byte(nil), buf[:n]...)}
		}
		if err != nil {
			proxyQ <- chunk{at: time.Now().Add(d), dst: dst, close: src}
			return
		}
	}
}

// ---------------------------------------------------------------- prototype node

func runProtoCmd(args []string) {
	fs := flag.NewFlagSet("proto", flag.ExitOnError)
	i := fs.Int("i", 0, "node index")
	n := fs.Int("n", 5, "cluster size")
	dir := fs.String("dir", "", "data dir")
	bcast := fs.Bool("bcast", false, "broadcast commit path")
	hb := fs.Duration("hb", 50*time.Millisecond, "heartbeat")
	fs.Parse(args)
	peers := map[string]string{}
	for j := 0; j < *n; j++ {
		if j != *i {
			peers[fmt.Sprintf("n%d", j)] = addr(proxyPort(*i, j))
		}
	}
	_, err := proto.Start(proto.Config{ID: fmt.Sprintf("n%d", *i), PeerListen: addr(protoPeerBase + *i),
		ClientAdr: addr(protoClientBase + *i), Peers: peers, Dir: *dir, Bcast: *bcast, HB: *hb})
	if err != nil {
		log.Fatal(err)
	}
	waitSignal()
}

// ---------------------------------------------------------------- dqlite node

// dqDial routes node i's connection to another node through the delay proxy.
func dqDial(i, n int) func(context.Context, string) (net.Conn, error) {
	return func(ctx context.Context, a string) (net.Conn, error) {
		for j := 0; j < n; j++ {
			if a == addr(dqBase+j) && j != i {
				a = addr(proxyPort(i, j))
			}
		}
		var d net.Dialer
		return d.DialContext(ctx, "tcp", a)
	}
}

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
	node, err := godqlite.New(dqID(*i), addr(dqBase+*i), *dir,
		godqlite.WithBindAddress(addr(dqBase+*i)), godqlite.WithDialFunc(dqDial(*i, *n)))
	if err != nil {
		log.Fatal(err)
	}
	if err := node.Start(); err != nil {
		log.Fatal(err)
	}
	log.Printf("[dq%d] up at %s", *i, addr(dqBase+*i))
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

var _ = io.EOF
