package main

// Network simulation for running every system on one Linux host (a privileged container).
//
// Node i owns loopback address 127.0.1.(i+1) and runs as uid 2000+i. Clients that represent an
// application "on" node i bind their sockets to node i's address; an isolated client host k
// uses 127.0.2.(k+1).
//
//   - Delay: a netem qdisc on lo, reached through a prio band selected by fwmark bit 0.
//     iptables marks every packet a node process sends to an address other than its own;
//     clients set SO_MARK themselves when talking to another host. Each cross-host packet is
//     therefore delayed once (one-way delay d, RTT 2d); same-host traffic is not delayed.
//   - Addresses: nodes don't choose their source address when they dial (rqlited, postgres),
//     so a SNAT rule rewrites the source of each node user's loopback traffic to its own
//     address, so every packet reaching the wire carries src = sending host and dst =
//     receiving host. A partition is a set of DROP rules on (sender, destination) pairs.

import (
	"context"
	"fmt"
	"log"
	"net"
	"os/exec"
	"strings"
	"syscall"
	"time"
)

const maxNodes = 100

func nodeIP(i int) string   { return fmt.Sprintf("127.0.1.%d", i+1) }
func clientIP(k int) string { return fmt.Sprintf("127.0.2.%d", k+1) }

// appIP is the source address of application clients running on node i's host. Keeping it
// separate from the node's own address lets byte counters tell replication traffic
// (node -> node) from client traffic.
func appIP(i int) string { return fmt.Sprintf("127.0.3.%d", i+1) }
func nodeUID(i int) int  { return 2000 + i }
func hostport(i, port int) string {
	return net.JoinHostPort(nodeIP(i), fmt.Sprint(port))
}

func sh(args ...string) error {
	out, err := exec.Command(args[0], args[1:]...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s: %v: %s", strings.Join(args, " "), err, out)
	}
	return nil
}

func mustSh(args ...string) {
	if err := sh(args...); err != nil {
		log.Fatal(err)
	}
}

// SetupNet installs the delay and source-address rules for n nodes. Idempotent.
func SetupNet(n int, delay time.Duration) {
	sh("tc", "qdisc", "del", "dev", "lo", "root")
	sh("iptables", "-t", "mangle", "-F", "OUTPUT")
	sh("iptables", "-t", "nat", "-F", "POSTROUTING")
	HealAll()
	mustSh("tc", "qdisc", "add", "dev", "lo", "root", "handle", "1:", "prio", "bands", "3",
		"priomap", "1", "1", "1", "1", "1", "1", "1", "1", "1", "1", "1", "1", "1", "1", "1", "1")
	if delay > 0 {
		mustSh("tc", "qdisc", "add", "dev", "lo", "parent", "1:3", "handle", "30:", "netem",
			"delay", fmt.Sprintf("%dus", delay.Microseconds()), "limit", "1000000")
	}
	mustSh("tc", "filter", "add", "dev", "lo", "parent", "1:", "protocol", "ip", "prio", "1",
		"handle", "0x1/0x1", "fw", "flowid", "1:3")
	for i := 0; i < n; i++ {
		uid := fmt.Sprint(nodeUID(i))
		// replies to clients on the node's own host stay local (no delay)
		mustSh("iptables", "-t", "mangle", "-A", "OUTPUT", "-m", "owner", "--uid-owner", uid,
			"-d", appIP(i), "-j", "RETURN")
		mustSh("iptables", "-t", "mangle", "-A", "OUTPUT", "-m", "owner", "--uid-owner", uid,
			"!", "-d", nodeIP(i), "-j", "MARK", "--set-xmark", "0x1/0x1")
		mustSh("iptables", "-t", "nat", "-A", "POSTROUTING", "-m", "owner", "--uid-owner", uid,
			"-d", "127.0.0.0/8", "-j", "SNAT", "--to-source", nodeIP(i))
	}
	// byte counters (rules without a target): cross-host node->node traffic, and all
	// cross-host traffic including clients talking to remote nodes
	mustSh("iptables", "-t", "mangle", "-A", "OUTPUT", "-m", "owner", "--uid-owner",
		fmt.Sprintf("%d-%d", nodeUID(0), nodeUID(maxNodes-1)), "-m", "mark", "--mark", "0x1/0x1",
		"-d", "127.0.1.0/24", "-m", "comment", "--comment", "dq-repl")
	mustSh("iptables", "-t", "mangle", "-A", "OUTPUT", "-m", "mark", "--mark", "0x1/0x1",
		"-m", "comment", "--comment", "dq-net")
	sh("conntrack", "-F")
}

// NetBytes returns the cumulative bytes sent between hosts: node->node (replication,
// forwarding, consensus and DCS traffic) and all cross-host traffic.
func NetBytes() (repl, total int64) {
	out, err := exec.Command("iptables", "-t", "mangle", "-L", "OUTPUT", "-v", "-x", "-n").Output()
	if err != nil {
		return 0, 0
	}
	for _, line := range strings.Split(string(out), "\n") {
		f := strings.Fields(line)
		if len(f) < 2 {
			continue
		}
		var b int64
		fmt.Sscan(f[1], &b)
		switch {
		case strings.Contains(line, "/* dq-repl */"):
			repl = b
		case strings.Contains(line, "/* dq-net */"):
			total = b
		}
	}
	return
}

// host is a network location: a node index >= 0, or a client host -1-k.
type host int

func clientHost(k int) host { return host(-1 - k) }

// ips: every address that belongs to the host.
func (h host) ips() []string {
	if h >= 0 {
		return []string{nodeIP(int(h)), appIP(int(h))}
	}
	return []string{clientIP(int(-1 - h))}
}

// srcIP: the source address clients on this host use.
func (h host) srcIP() string {
	if h >= 0 {
		return appIP(int(h))
	}
	return clientIP(int(-1 - h))
}

// Partition drops all traffic between hosts in different groups. Hosts not listed are
// unaffected. Replaces any previous partition.
func Partition(groups ...[]host) {
	HealAll()
	for gi, g := range groups {
		for gj, o := range groups {
			if gi == gj {
				continue
			}
			for _, a := range g {
				for _, b := range o {
					for _, db := range b.ips() {
						// Filter OUTPUT runs before SNAT: a node's own connections still carry
						// src 127.0.0.1 here, so match them by owner; replies on accepted
						// connections and client traffic carry the host address already.
						for _, sa := range a.ips() {
							mustSh("iptables", "-A", "OUTPUT", "-s", sa, "-d", db, "-j", "DROP")
						}
						if a >= 0 {
							mustSh("iptables", "-A", "OUTPUT", "-m", "owner", "--uid-owner",
								fmt.Sprint(nodeUID(int(a))), "-d", db, "-j", "DROP")
						}
					}
				}
			}
		}
	}
	// No conntrack flush here: DROP rules apply to established connections anyway, and a
	// flush would erase the SNAT state of every live connection, resetting connections
	// between hosts the partition does not separate.
}

// Isolate cuts h off from every node and client host in 0..n-1.
func Isolate(h host, n int) {
	var others []host
	for i := 0; i < n; i++ {
		if host(i) != h {
			others = append(others, host(i))
		}
	}
	for k := 0; k < 4; k++ {
		if clientHost(k) != h {
			others = append(others, clientHost(k))
		}
	}
	Partition([]host{h}, others)
}

func HealAll() { sh("iptables", "-F", "OUTPUT") }

// Dialer returns a dialer for a client located at `from`; packets to another host are marked
// for delay.
func Dialer(from host) func(ctx context.Context, network, address string) (net.Conn, error) {
	return func(ctx context.Context, network, address string) (net.Conn, error) {
		dst, _, _ := net.SplitHostPort(address)
		remote := from < 0 || dst != nodeIP(int(from))
		d := net.Dialer{
			Timeout:   5 * time.Second,
			LocalAddr: &net.TCPAddr{IP: net.ParseIP(from.srcIP())},
			Control: func(_, _ string, c syscall.RawConn) error {
				var serr error
				c.Control(func(fd uintptr) {
					if remote {
						serr = syscall.SetsockoptInt(int(fd), syscall.SOL_SOCKET, syscall.SO_MARK, 1)
					}
				})
				return serr
			},
		}
		c, err := d.DialContext(ctx, "tcp", address)
		if err == nil {
			c.(*net.TCPConn).SetNoDelay(true)
		}
		return c, err
	}
}

func dialFrom(from host, address string) (net.Conn, error) {
	return Dialer(from)(context.Background(), "tcp", address)
}
