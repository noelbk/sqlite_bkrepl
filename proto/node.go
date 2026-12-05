// Package proto is a prototype of Raft-replicated SQLite with local reads.
//
// Two commit paths:
//
//	raft:  receiver -> leader (propose); leader -> followers (append); followers -> leader
//	       (ack); leader -> everyone (commit index pushed immediately).          ~2 RTT
//	bcast: receiver -> all nodes (payload); leader assigns the position and sends a small
//	       append carrying only a reference; followers ack the position straight to the
//	       receiver, which commits on a majority of acks.                        ~1.5 RTT
//
// Safety in bcast mode: the receiver only counts an ack for an entry of term T if it was
// delivered by the leader of term T (Raft's rule that a leader only commits entries of its
// own term by counting replicas), so a position confirmed to a client is on a majority.
package proto

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"dqbench/sqlite"
)

type Config struct {
	ID         string
	PeerListen string            // address peers connect to
	ClientAdr  string            // address clients connect to
	Peers      map[string]string // peer id -> address to dial (may be a delay proxy)
	Dir        string
	Bcast      bool // commit path: false = raft, true = bcast
	HB         time.Duration
}

type Entry struct {
	Term   uint64  `json:"t"`
	SQL    string  `json:"s,omitempty"`
	Req    string  `json:"r"`
	Origin string  `json:"o"`
	Seed   int64   `json:"sd,omitempty"`
	TS     float64 `json:"ts,omitempty"`
	Ref    bool    `json:"ref,omitempty"` // payload omitted; receiver has it from the broadcast
}

type Msg struct {
	T        string            `json:"T"`
	From     string            `json:"f"`
	Term     uint64            `json:"tm,omitempty"`
	LastIdx  uint64            `json:"li,omitempty"`
	LastTerm uint64            `json:"lt,omitempty"`
	Granted  bool              `json:"g,omitempty"`
	Prev     uint64            `json:"p,omitempty"`
	PrevTerm uint64            `json:"pt,omitempty"`
	Entries  []Entry           `json:"e,omitempty"`
	Commit   uint64            `json:"c,omitempty"`
	Digests  map[uint64]string `json:"d,omitempty"`
	OK       bool              `json:"ok,omitempty"`
	Match    uint64            `json:"m,omitempty"`
	Hint     uint64            `json:"h,omitempty"`
	NeedFull bool              `json:"nf,omitempty"`
	E        *Entry            `json:"E,omitempty"`
	Idx      uint64            `json:"i,omitempty"`
	ETerm    uint64            `json:"et,omitempty"`
	Sent     int64             `json:"sn,omitempty"` // leader's clock when it sent an append; echoed in the reply
	Lease    bool              `json:"ls,omitempty"` // leader held a read lease when it sent this append
}

type Result struct {
	OK     bool    `json:"ok"`
	Err    string  `json:"err,omitempty"`
	Rows   [][]any `json:"rows,omitempty"`
	Idx    uint64  `json:"idx,omitempty"`
	Digest string  `json:"digest,omitempty"`
}

type Stats struct {
	Reads       int `json:"reads"`
	ReadRefused int `json:"read_refused"`
	Verified    int `json:"verified"`
	Writes      int `json:"writes"`
}

type peer struct {
	id, addr string
	ch       chan []byte
}

type Node struct {
	cfg  Config
	id   string
	n    int
	mu   sync.Mutex
	meta *sqlite.DB
	sm   *SM

	log    []Entry
	reqIdx map[string]uint64
	term   uint64
	voted  string
	role   string
	leader string
	commit uint64

	lastLease     time.Time // when we last received an append carrying a valid read lease
	leaseTerm     uint64    // ...and its term
	lastContact   time.Time // when we last received any append from the current leader
	hbCommit      uint64
	electDeadline time.Time
	votes         map[string]bool

	next, match, fullUpTo, digSent map[string]uint64
	lastProgress, ackTime          map[string]time.Time
	trig                           chan struct{}

	pending   map[string]chan Result
	bcastPend map[string]Entry
	oacks     map[uint64]map[string]uint64 // idx -> acker -> term of the delivering leader
	digests   map[uint64]string
	expected  map[uint64]string
	diverged  map[string]any
	dropped   map[string]bool
	dropIn    map[string]bool // one-way failure: drop only messages *from* these peers
	stats     Stats

	peers   map[string]*peer
	readers chan *sqlite.DB
}

func Start(cfg Config) (*Node, error) {
	if err := os.MkdirAll(cfg.Dir, 0o755); err != nil {
		return nil, err
	}
	meta, err := sqlite.Open(filepath.Join(cfg.Dir, "raft.db"))
	if err != nil {
		return nil, err
	}
	if err := meta.Exec(`PRAGMA journal_mode=WAL; PRAGMA synchronous=FULL;
		CREATE TABLE IF NOT EXISTS kv(k PRIMARY KEY, v);
		CREATE TABLE IF NOT EXISTS log(idx INTEGER PRIMARY KEY, term, sql, req, origin, seed, ts)`); err != nil {
		return nil, err
	}
	sm, err := OpenSM(filepath.Join(cfg.Dir, "data.db"))
	if err != nil {
		return nil, err
	}
	n := &Node{cfg: cfg, id: cfg.ID, n: len(cfg.Peers) + 1, meta: meta, sm: sm,
		log: []Entry{{}}, reqIdx: map[string]uint64{}, role: "follower",
		pending: map[string]chan Result{}, bcastPend: map[string]Entry{},
		oacks: map[uint64]map[string]uint64{}, digests: map[uint64]string{},
		expected: map[uint64]string{}, dropped: map[string]bool{}, dropIn: map[string]bool{}, peers: map[string]*peer{},
		trig: make(chan struct{}, 1), readers: make(chan *sqlite.DB, 16)}
	rows, _ := meta.Query("SELECT k, v FROM kv")
	for _, r := range rows {
		switch r[0].(string) {
		case "term":
			n.term = uint64(r[1].(int64))
		case "voted":
			if s, ok := r[1].(string); ok {
				n.voted = s
			}
		}
	}
	rows, err = meta.Query("SELECT term, sql, req, origin, seed, ts FROM log ORDER BY idx")
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		e := Entry{Term: uint64(r[0].(int64)), SQL: r[1].(string), Req: r[2].(string), Origin: r[3].(string),
			Seed: r[4].(int64), TS: r[5].(float64)}
		n.log = append(n.log, e)
		n.reqIdx[e.Req] = uint64(len(n.log) - 1)
	}
	n.commit = sm.applied
	if sm.applied > 0 {
		if err := sm.rebuildTriggers(); err != nil {
			return nil, err
		}
	}
	for i := 0; i < cap(n.readers); i++ {
		r, err := sqlite.Open(filepath.Join(cfg.Dir, "data.db"))
		if err != nil {
			return nil, err
		}
		r.RegisterFunc("_rec", -1, func([]any) any { return nil })
		n.readers <- r
	}
	for id, addr := range cfg.Peers {
		p := &peer{id: id, addr: addr, ch: make(chan []byte, 8192)}
		n.peers[id] = p
		go p.run()
	}
	n.resetElection()
	pl, err := net.Listen("tcp", cfg.PeerListen)
	if err != nil {
		return nil, err
	}
	cl, err := net.Listen("tcp", cfg.ClientAdr)
	if err != nil {
		return nil, err
	}
	go n.acceptPeers(pl)
	go n.acceptClients(cl)
	go n.electionLoop()
	log.Printf("[%s] up log=%d applied=%d bcast=%v", n.id, len(n.log)-1, sm.applied, cfg.Bcast)
	return n, nil
}

// ---------------------------------------------------------------- transport

func (p *peer) run() {
	for {
		conn, err := net.DialTimeout("tcp", p.addr, 500*time.Millisecond)
		if err != nil {
			time.Sleep(50 * time.Millisecond)
			continue
		}
		conn.(*net.TCPConn).SetNoDelay(true)
		w := bufio.NewWriterSize(conn, 1<<16)
		for {
			b := <-p.ch
			w.Write(b)
			w.WriteByte('\n')
			if len(p.ch) == 0 {
				if err := w.Flush(); err != nil {
					break
				}
			}
		}
		conn.Close()
	}
}

func (n *Node) send(to string, m *Msg) { // called with n.mu held
	if n.dropped[to] {
		return
	}
	p := n.peers[to]
	if p == nil {
		return
	}
	m.From = n.id
	b, _ := json.Marshal(m)
	select {
	case p.ch <- b:
	default: // queue full: drop, Raft retransmits
	}
}

func (n *Node) acceptPeers(l net.Listener) {
	for {
		c, err := l.Accept()
		if err != nil {
			return
		}
		go func(c net.Conn) {
			defer c.Close()
			sc := bufio.NewScanner(c)
			sc.Buffer(make([]byte, 1<<20), 1<<26)
			for sc.Scan() {
				var m Msg
				if json.Unmarshal(sc.Bytes(), &m) != nil {
					continue
				}
				n.mu.Lock()
				if !n.dropped[m.From] && !n.dropIn[m.From] {
					n.step(&m)
				}
				n.mu.Unlock()
			}
		}(c)
	}
}

func (n *Node) step(m *Msg) {
	switch m.T {
	case "vote":
		n.onVote(m)
	case "voteR":
		n.onVoteR(m)
	case "app":
		n.onAppend(m)
	case "appR":
		n.onAppendR(m)
	case "prop":
		if n.role == "leader" {
			n.leaderAppend(*m.E)
		}
	case "bcast":
		n.bcastPend[m.E.Req] = *m.E
		if n.role == "leader" {
			n.leaderAppend(*m.E)
		}
	case "oack":
		n.onOack(m)
	}
}

// ---------------------------------------------------------------- persistence

func (n *Node) saveHard() {
	n.meta.Query("INSERT OR REPLACE INTO kv VALUES('term', ?), ('voted', ?)", int64(n.term), n.voted)
}

func (n *Node) appendLog(start uint64, es []Entry) {
	n.meta.Exec("BEGIN")
	if start < uint64(len(n.log)) {
		n.meta.Query("DELETE FROM log WHERE idx >= ?", int64(start))
		for _, e := range n.log[start:] {
			delete(n.reqIdx, e.Req)
		}
		n.log = n.log[:start]
	}
	for i, e := range es {
		n.meta.Query("INSERT INTO log VALUES(?,?,?,?,?,?,?)", int64(start)+int64(i), int64(e.Term), e.SQL, e.Req, e.Origin, e.Seed, e.TS)
		n.log = append(n.log, e)
		n.reqIdx[e.Req] = uint64(len(n.log) - 1)
	}
	n.meta.Exec("COMMIT")
}

func (n *Node) lastIdxTerm() (uint64, uint64) {
	i := uint64(len(n.log) - 1)
	return i, n.log[i].Term
}

// ---------------------------------------------------------------- elections

func (n *Node) resetElection() {
	d := 300 + rand.Intn(300)
	n.electDeadline = time.Now().Add(time.Duration(d) * time.Millisecond)
}

func (n *Node) electionLoop() {
	for range time.Tick(10 * time.Millisecond) {
		n.mu.Lock()
		if n.role != "leader" && time.Now().After(n.electDeadline) {
			n.term++
			n.voted = n.id
			n.saveHard()
			n.role, n.leader = "candidate", ""
			n.votes = map[string]bool{n.id: true}
			n.resetElection()
			li, lt := n.lastIdxTerm()
			for p := range n.peers {
				n.send(p, &Msg{T: "vote", Term: n.term, LastIdx: li, LastTerm: lt})
			}
		}
		n.mu.Unlock()
	}
}

func (n *Node) becomeFollower(term uint64, leader string) {
	if term > n.term {
		n.term, n.voted = term, ""
		n.saveHard()
	}
	n.role = "follower"
	if leader != "" {
		n.leader = leader
	}
}

const electMin = 300 * time.Millisecond

func (n *Node) onVote(m *Msg) {
	// Leader stickiness: while we have a live leader, ignore vote requests entirely (and
	// don't adopt their term). Without this, a node that merely lost the leader's messages
	// can win an election while the old leader's read lease is still valid.
	if (n.role == "follower" && n.leader != "" && time.Since(n.lastContact) < electMin) ||
		(n.role == "leader" && n.heardFromMajorityWithin(electMin)) {
		n.send(m.From, &Msg{T: "voteR", Term: n.term})
		return
	}
	if m.Term > n.term {
		n.becomeFollower(m.Term, "")
	}
	li, lt := n.lastIdxTerm()
	upToDate := m.LastTerm > lt || (m.LastTerm == lt && m.LastIdx >= li)
	granted := m.Term == n.term && (n.voted == "" || n.voted == m.From) && upToDate
	if granted {
		n.voted = m.From
		n.saveHard()
		n.resetElection()
	}
	n.send(m.From, &Msg{T: "voteR", Term: n.term, Granted: granted})
}

func (n *Node) onVoteR(m *Msg) {
	if m.Term > n.term {
		n.becomeFollower(m.Term, "")
		return
	}
	if n.role != "candidate" || m.Term != n.term || !m.Granted {
		return
	}
	n.votes[m.From] = true
	if len(n.votes)*2 > n.n {
		n.becomeLeader()
	}
}

func (n *Node) becomeLeader() {
	n.role, n.leader = "leader", n.id
	last := uint64(len(n.log) - 1)
	n.next, n.match, n.fullUpTo, n.digSent = map[string]uint64{}, map[string]uint64{}, map[string]uint64{}, map[string]uint64{}
	n.lastProgress, n.ackTime = map[string]time.Time{}, map[string]time.Time{}
	for p := range n.peers {
		n.next[p], n.fullUpTo[p], n.digSent[p] = last+1, last, n.sm.applied
		n.lastProgress[p] = time.Now()
	}
	log.Printf("[%s] LEADER term=%d", n.id, n.term)
	n.leaderAppend(Entry{SQL: "SELECT 1", Req: fmt.Sprintf("noop-%s-%d", n.id, n.term), Origin: n.id, TS: nowTS()})
	go n.replLoop(n.term)
}

// ---------------------------------------------------------------- leader replication

func (n *Node) kick() {
	select {
	case n.trig <- struct{}{}:
	default:
	}
}

func (n *Node) leaderAppend(e Entry) {
	if _, dup := n.reqIdx[e.Req]; dup {
		return
	}
	e.Term, e.Ref = n.term, false
	n.appendLog(uint64(len(n.log)), []Entry{e})
	if n.n == 1 {
		n.commit = uint64(len(n.log) - 1)
		n.applyCommitted()
	}
	n.kick()
}

func (n *Node) replLoop(term uint64) {
	t := time.NewTicker(n.cfg.HB)
	defer t.Stop()
	for {
		select {
		case <-n.trig:
		case <-t.C:
		}
		n.mu.Lock()
		if n.role != "leader" || n.term != term {
			n.mu.Unlock()
			return
		}
		for p := range n.peers {
			n.sendAppend(p)
		}
		n.mu.Unlock()
	}
}

func (n *Node) sendAppend(p string) {
	now := time.Now()
	ni := n.next[p]
	if ni <= n.match[p] {
		ni = n.match[p] + 1
	}
	last := uint64(len(n.log) - 1)
	if ni > n.match[p]+1 && now.Sub(n.lastProgress[p]) > 3*n.cfg.HB { // looks lost: resend in full
		ni = n.match[p] + 1
		n.fullUpTo[p] = last
		n.lastProgress[p] = now
	}
	end := min(last, ni+255)
	var es []Entry
	for j := ni; j <= end; j++ {
		e := n.log[j]
		if n.cfg.Bcast && j > n.fullUpTo[p] && e.Origin != n.id {
			e = Entry{Term: e.Term, Req: e.Req, Origin: e.Origin, Ref: true}
		}
		es = append(es, e)
	}
	var digs map[uint64]string
	for i, d := range n.digests {
		if i > n.digSent[p] {
			if digs == nil {
				digs = map[uint64]string{}
			}
			digs[i] = d
		}
	}
	for i := range digs {
		n.digSent[p] = max(n.digSent[p], i)
	}
	n.send(p, &Msg{T: "app", Term: n.term, Prev: ni - 1, PrevTerm: n.log[ni-1].Term, Entries: es, Commit: n.commit,
		Digests: digs, Sent: mono(), Lease: n.leaseValid()})
	if end >= ni {
		n.next[p] = end + 1
	}
}

func (n *Node) onAppendR(m *Msg) {
	if m.Term > n.term {
		n.becomeFollower(m.Term, "")
		return
	}
	if n.role != "leader" || m.Term != n.term {
		return
	}
	p := m.From
	// The follower was in contact with us at (at least) the time we *sent* the append it
	// answers, and reset its election timer then; measure the lease from that send time.
	if sent := monoTime(m.Sent); sent.After(n.ackTime[p]) {
		n.ackTime[p] = sent
	}
	if m.OK {
		if m.Match > n.match[p] {
			n.match[p] = m.Match
			n.lastProgress[p] = time.Now()
		}
		n.next[p] = max(n.next[p], n.match[p]+1)
		n.advanceCommit()
	} else {
		n.next[p] = max(n.match[p]+1, min(n.next[p], m.Hint))
		if m.NeedFull {
			n.fullUpTo[p] = uint64(len(n.log) - 1)
		}
		n.lastProgress[p] = time.Now()
		n.kick()
	}
}

func (n *Node) advanceCommit() {
	for i := uint64(len(n.log) - 1); i > n.commit; i-- {
		if n.log[i].Term != n.term {
			break
		}
		c := 1
		for _, m := range n.match {
			if m >= i {
				c++
			}
		}
		if c*2 > n.n {
			n.commit = i
			n.applyCommitted()
			n.kick() // push the new commit index now, not at the next heartbeat
			return
		}
	}
}

// ---------------------------------------------------------------- follower side

func (n *Node) onAppend(m *Msg) {
	if m.Term < n.term {
		n.send(m.From, &Msg{T: "appR", Term: n.term})
		return
	}
	n.becomeFollower(m.Term, m.From)
	n.lastContact = time.Now()
	if m.Lease {
		n.lastLease, n.leaseTerm, n.hbCommit = time.Now(), m.Term, m.Commit
	}
	n.resetElection()
	for i, d := range m.Digests {
		if i <= n.sm.applied {
			n.verify(i, d)
		} else {
			n.expected[i] = d
		}
	}
	if m.Prev >= uint64(len(n.log)) {
		n.send(m.From, &Msg{T: "appR", Term: n.term, Sent: m.Sent, Hint: uint64(len(n.log))})
		return
	}
	if m.Prev > 0 && n.log[m.Prev].Term != m.PrevTerm {
		h := m.Prev
		for h > n.commit+1 && n.log[h-1].Term == n.log[m.Prev].Term {
			h--
		}
		n.send(m.From, &Msg{T: "appR", Term: n.term, Sent: m.Sent, Hint: h})
		return
	}
	for i := range m.Entries { // resolve payloads sent by reference
		if e := &m.Entries[i]; e.Ref {
			full, ok := n.bcastPend[e.Req]
			if !ok {
				j := m.Prev + 1 + uint64(i)
				if j < uint64(len(n.log)) && n.log[j].Req == e.Req {
					*e = n.log[j]
					continue
				}
				n.send(m.From, &Msg{T: "appR", Term: n.term, Sent: m.Sent, Hint: j, NeedFull: true})
				return
			}
			full.Term = e.Term
			*e = full
		}
	}
	for i, e := range m.Entries {
		j := m.Prev + 1 + uint64(i)
		if j >= uint64(len(n.log)) || n.log[j].Term != e.Term {
			if j <= n.commit {
				log.Fatalf("[%s] SAFETY: truncating committed entry %d", n.id, j)
			}
			n.appendLog(j, m.Entries[i:])
			for k := j; k < uint64(len(n.log)); k++ {
				n.afterAppend(k, m)
			}
			break
		}
	}
	lastNew := m.Prev + uint64(len(m.Entries))
	if c := min(m.Commit, lastNew); c > n.commit {
		n.commit = c
		n.applyCommitted()
	}
	n.send(m.From, &Msg{T: "appR", Term: n.term, Sent: m.Sent, OK: true, Match: lastNew})
}

// afterAppend: in bcast mode, confirm the entry's position straight to the receiver.
func (n *Node) afterAppend(j uint64, m *Msg) {
	if !n.cfg.Bcast {
		return
	}
	e := n.log[j]
	if e.Origin == n.id {
		n.recordOack(j, n.id, m.Term)
	} else if e.Origin != m.From {
		n.send(e.Origin, &Msg{T: "oack", Term: m.Term, Idx: j, ETerm: e.Term})
	}
}

func (n *Node) onOack(m *Msg) { n.recordOack(m.Idx, m.From, m.Term) }

func (n *Node) recordOack(idx uint64, from string, deliveredTerm uint64) {
	if idx <= n.commit {
		return
	}
	if n.oacks[idx] == nil {
		n.oacks[idx] = map[string]uint64{}
	}
	n.oacks[idx][from] = deliveredTerm
	if idx >= uint64(len(n.log)) {
		return // our own copy hasn't arrived yet; re-checked when it does
	}
	e := n.log[idx]
	if e.Origin != n.id {
		return
	}
	c := 1 // the leader of term e.Term stored it before sending it
	for _, t := range n.oacks[idx] {
		if t == e.Term { // only copies delivered by the leader of the entry's own term count
			c++
		}
	}
	if c*2 > n.n && idx > n.commit {
		n.commit = idx
		n.applyCommitted()
	}
}

// ---------------------------------------------------------------- applying

func (n *Node) applyCommitted() {
	for n.sm.applied < n.commit {
		j := n.sm.applied + 1
		e := n.log[j]
		n.sm.Begin()
		res := n.sm.Exec(e.SQL, e.Seed, e.TS)
		if err := n.sm.CommitAt(j); err != nil {
			log.Fatalf("[%s] commit %d: %v", n.id, j, err)
		}
		if len(e.Req) < 5 || e.Req[:5] != "noop-" {
			n.digests[j] = res.Digest
			delete(n.digests, j-5000)
			if d, ok := n.expected[j]; ok {
				delete(n.expected, j)
				n.verify(j, d)
			}
		}
		delete(n.bcastPend, e.Req)
		delete(n.oacks, j)
		if ch, ok := n.pending[e.Req]; ok {
			delete(n.pending, e.Req)
			ch <- Result{OK: res.OK, Err: res.Err, Rows: res.Rows, Idx: j, Digest: res.Digest}
		}
	}
}

func (n *Node) verify(idx uint64, leaderDigest string) {
	if n.diverged != nil {
		return
	}
	mine, ok := n.digests[idx]
	if !ok {
		return
	}
	if mine == leaderDigest {
		n.stats.Verified++
		return
	}
	n.diverged = map[string]any{"index": idx, "sql": n.log[idx].SQL, "mine": mine, "leader": leaderDigest}
	log.Printf("[%s] DIVERGED at %d: mine=%s leader=%s; refusing reads", n.id, idx, mine, leaderDigest)
}

// ---------------------------------------------------------------- client API

func nowTS() float64 { return float64(time.Now().UnixNano()) / 1e9 }

var monoStart = time.Now()

func mono() int64                { return int64(time.Since(monoStart)) }
func monoTime(ns int64) time.Time { return monoStart.Add(time.Duration(ns)) }

// leaseValid: a majority (counting us) acknowledged appends we sent within the last 2
// heartbeats, so none of them can start an election for at least ELECT_MIN - 2*HB.
func (n *Node) leaseValid() bool { return n.heardFromMajorityWithin(2 * n.cfg.HB) }

// heardFromMajorityWithin: a majority (counting us) acknowledged appends we sent within w.
// A leader ignores vote requests while this holds for w = electMin, not just for the lease
// window: the leader is in every lease majority, so if it voted as soon as its lease lapsed
// a newer leader could exist while a lease-carrying append it just sent is still in flight.
// (Found by TLC; see tla/LeaseRead.tla.)
func (n *Node) heardFromMajorityWithin(w time.Duration) bool {
	if n.role != "leader" {
		return false
	}
	c := 1
	for _, t := range n.ackTime {
		if time.Since(t) < w {
			c++
		}
	}
	return c*2 > n.n
}

// Read rule. Leader: holds the lease. Follower: received a lease-carrying append within
// the last 2 heartbeats and has applied everything that append said was committed.
// Safety condition: 4*HB + max one-way delay < minimum election timeout (300 ms), so a
// reader stops before any newer leader can exist.
func (n *Node) readReady() (bool, string) {
	if n.diverged != nil {
		return false, "diverged"
	}
	if n.role == "leader" {
		if n.leaseValid() {
			return true, ""
		}
		return false, "no quorum"
	}
	if n.leader == "" || n.leaseTerm != n.term || time.Since(n.lastLease) >= 2*n.cfg.HB {
		return false, "no quorum"
	}
	if n.sm.applied < n.hbCommit {
		return false, "catching up"
	}
	return true, ""
}

func (n *Node) Query(sql string) Result {
	r := <-n.readers
	ro, err := r.IsReadOnly(sql)
	n.readers <- r
	if err == nil && ro {
		return n.read(sql)
	}
	return n.write(sql)
}

func (n *Node) read(sql string) Result {
	deadline := time.Now().Add(2 * n.cfg.HB)
	for {
		n.mu.Lock()
		ok, why := n.readReady()
		if ok {
			n.stats.Reads++
		} else if time.Now().After(deadline) {
			n.stats.ReadRefused++
			n.mu.Unlock()
			return Result{Err: why}
		}
		n.mu.Unlock()
		if ok {
			break
		}
		time.Sleep(time.Millisecond)
	}
	r := <-n.readers
	rows, err := r.Query(sql)
	n.readers <- r
	if err != nil {
		return Result{Err: err.Error()}
	}
	return Result{OK: true, Rows: rows}
}

func (n *Node) submit(e Entry) {
	if n.cfg.Bcast && n.role != "leader" { // the leader ships its own writes in full
		n.bcastPend[e.Req] = e
		for p := range n.peers {
			n.send(p, &Msg{T: "bcast", E: &e})
		}
		return
	}
	if n.role == "leader" {
		n.leaderAppend(e)
	} else if n.leader != "" {
		n.send(n.leader, &Msg{T: "prop", E: &e})
	}
}

func (n *Node) write(sql string) Result {
	n.mu.Lock()
	ts := nowTS()
	e := Entry{SQL: RewriteCurrent(sql, ts), Req: fmt.Sprintf("%s-%d-%d", n.id, time.Now().UnixNano(), rand.Int63()),
		Origin: n.id, Seed: rand.Int63(), TS: ts}
	ch := make(chan Result, 1)
	n.pending[e.Req] = ch
	n.stats.Writes++
	n.submit(e)
	n.mu.Unlock()

	timeout := time.After(5 * time.Second)
	retry := time.NewTicker(300 * time.Millisecond)
	defer retry.Stop()
	for {
		select {
		case r := <-ch:
			return r
		case <-retry.C: // resubmit until it is in the log (leader dedupes by request id)
			n.mu.Lock()
			if _, in := n.reqIdx[e.Req]; !in {
				n.submit(e)
			}
			n.mu.Unlock()
		case <-timeout:
			n.mu.Lock()
			delete(n.pending, e.Req)
			n.mu.Unlock()
			select {
			case r := <-ch:
				return r
			default:
			}
			return Result{Err: "timeout (outcome unknown)"}
		}
	}
}

type ClientReq struct {
	Op    string   `json:"op"`
	SQL   string   `json:"sql,omitempty"`
	Peers []string `json:"peers,omitempty"`
}

func (n *Node) Status() map[string]any {
	n.mu.Lock()
	defer n.mu.Unlock()
	return map[string]any{"id": n.id, "role": n.role, "term": n.term, "leader": n.leader,
		"log": len(n.log) - 1, "commit": n.commit, "applied": n.sm.applied,
		"diverged": n.diverged, "stats": n.stats}
}

func (n *Node) acceptClients(l net.Listener) {
	for {
		c, err := l.Accept()
		if err != nil {
			return
		}
		go func(c net.Conn) {
			defer c.Close()
			sc := bufio.NewScanner(c)
			sc.Buffer(make([]byte, 1<<20), 1<<24)
			enc := json.NewEncoder(c)
			for sc.Scan() {
				var q ClientReq
				if json.Unmarshal(sc.Bytes(), &q) != nil {
					return
				}
				var resp any
				switch q.Op {
				case "q":
					resp = n.Query(q.SQL)
				case "status":
					resp = n.Status()
				case "part", "partin":
					n.mu.Lock()
					set := map[string]bool{}
					for _, p := range q.Peers {
						set[p] = true
					}
					if q.Op == "part" {
						n.dropped, n.dropIn = set, map[string]bool{}
					} else {
						n.dropIn = set
					}
					n.mu.Unlock()
					resp = Result{OK: true}
				case "tamper": // test hook: change local data outside Raft
					n.mu.Lock()
					err := n.sm.db.Exec(q.SQL)
					n.mu.Unlock()
					resp = Result{OK: err == nil}
				}
				if enc.Encode(resp) != nil {
					return
				}
			}
		}(c)
	}
}

func SortedKeys[M ~map[string]V, V any](m M) []string {
	k := make([]string, 0, len(m))
	for x := range m {
		k = append(k, x)
	}
	sort.Strings(k)
	return k
}
