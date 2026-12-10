// Package proto is a prototype of Raft-replicated SQLite with local reads.
//
// Two commit paths:
//
//	raft:  receiver -> leader (propose); leader -> followers (append); followers -> leader
//	       (ack); leader -> everyone (commit index pushed immediately).          ~2 RTT
//	bcast: receiver -> leader (propose); leader -> followers (append, batched); followers
//	       ack the position straight to the receiver (the leader included), which commits
//	       on a majority of acks and tells the leader the committed (index, term); the leader
//	       pushes the commit index to everyone on its next append.               ~1.5 RTT
//	       Followers answer the leader only every HB/4 (that keeps its read lease) and at once
//	       when an append doesn't fit their log (a gap or conflict).
//	       With BcastPayload (the original variant), the receiver broadcasts the payload to
//	       every node, the leader's append carries only a reference to it, and the receiver
//	       sends its commit notice to every node: about 4 messages per follower per write
//	       instead of about 3, and none of them batched by the leader.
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
	Peers      map[string]string // peer id -> address to dial
	Dir        string
	Bcast      bool // commit path: false = raft, true = bcast
	// BcastPayload (bcast only): the receiver broadcasts each write's payload itself and the
	// leader's append carries a reference to it, rather than forwarding the write to the leader.
	BcastPayload bool
	LeaderReads  bool // leader-local serializable reads, matching dqlite documented semantics
	LeaseReads   bool // experimental bounded-delay local reads; default uses committed barriers
	HB           time.Duration
}

type Entry struct {
	Term   uint64  `json:"t"`
	SQL    string  `json:"s,omitempty"`
	Req    string  `json:"r"`
	Origin string  `json:"o"`
	Seed   int64   `json:"sd,omitempty"`
	TS     float64 `json:"ts,omitempty"`  // assigned by the leader (leaderAppend)
	Ref    bool    `json:"ref,omitempty"` // payload omitted; receiver has it from the broadcast
}

type Msg struct {
	T          string            `json:"T"`
	ReadID     string            `json:"read_id,omitempty"`
	ReadSQL    string            `json:"read_sql,omitempty"`
	ReadResult *Result           `json:"read_result,omitempty"`
	From       string            `json:"f"`
	Term       uint64            `json:"tm,omitempty"`
	LastIdx    uint64            `json:"li,omitempty"`
	LastTerm   uint64            `json:"lt,omitempty"`
	Granted    bool              `json:"g,omitempty"`
	Prev       uint64            `json:"p,omitempty"`
	PrevTerm   uint64            `json:"pt,omitempty"`
	Entries    []Entry           `json:"e,omitempty"`
	Commit     uint64            `json:"c,omitempty"`
	Digests    map[uint64]string `json:"d,omitempty"`
	OK         bool              `json:"ok,omitempty"`
	Match      uint64            `json:"m,omitempty"`
	Hint       uint64            `json:"h,omitempty"`
	NeedFull   bool              `json:"nf,omitempty"`
	E          *Entry            `json:"E,omitempty"`
	Idx        uint64            `json:"i,omitempty"`
	ETerm      uint64            `json:"et,omitempty"`
	Sent       int64             `json:"sn,omitempty"` // leader's clock when it sent an append; echoed in the reply
	Lease      bool              `json:"ls,omitempty"` // leader held a read lease when it sent this append
	Acks       []Ack             `json:"a,omitempty"`  // oacks: positions confirmed by one durable write
}

// Ack confirms that log[Idx] (an entry of term ETerm) is durable here, delivered by the leader
// of term Term. A follower bundles all the positions one log write made durable into one
// message per receiver; handling the bundle in order is the same as handling single acks.
type Ack struct {
	Idx   uint64 `json:"i"`
	ETerm uint64 `json:"et"`
	Term  uint64 `json:"tm"`
}

type Result struct {
	OK     bool    `json:"ok"`
	Err    string  `json:"err,omitempty"`
	Rows   [][]any `json:"rows,omitempty"`
	Idx    uint64  `json:"idx,omitempty"`
	Digest string  `json:"digest,omitempty"`
}

type Stats struct {
	Reads       int  `json:"reads"`
	ReadRefused int  `json:"read_refused"`
	Verified    int  `json:"verified"`
	Writes      int  `json:"writes"`
	Diag        Diag `json:"diag"`
}

// Diag: timing diagnostics for lease loss. Max values in ms; Over* count events above the
// threshold in the name.
type Diag struct {
	StepMaxMs       float64 `json:"step_max_ms"` // time holding n.mu to handle one peer message
	StepOver50      int     `json:"step_over_50"`
	MuWaitMaxMs     float64 `json:"mu_wait_max_ms"` // peer reader waiting for n.mu
	MuWaitOver50    int     `json:"mu_wait_over_50"`
	FsyncMaxMs      float64 `json:"fsync_max_ms"` // appendLog (durable log write)
	FsyncOver50     int     `json:"fsync_over_50"`
	ApplyMaxMs      float64 `json:"apply_max_ms"`
	AckRTTMaxMs     float64 `json:"ack_rtt_max_ms"` // leader: append sent -> ack processed
	AckRTTOver100   int     `json:"ack_rtt_over_100"`
	NoLeaseSends    int     `json:"no_lease_sends"` // leader: appends sent without a valid lease
	LeaseSends      int     `json:"lease_sends"`
	AppGapMaxMs     float64 `json:"app_gap_max_ms"`   // follower: longest gap between any appends received
	LeaseGapMaxMs   float64 `json:"lease_gap_max_ms"` // follower: longest gap between lease-carrying appends
	LeaseGapOver100 int     `json:"lease_gap_over_100"`
	SendDrops       int     `json:"send_drops"` // peer queue full
}

func ms(d time.Duration) float64 { return float64(d) / 1e6 }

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

	leaderSince   time.Time
	lastLease     time.Time // when we last received an append carrying a valid read lease
	lastApp       time.Time // diag: when we last received any append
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
	digOrder  []uint64 // indexes in digests, ascending (applied order), so sends find new ones fast
	expected  map[uint64]string
	diverged  map[string]any
	dropped   map[string]bool
	dropIn    map[string]bool // one-way failure: drop only messages *from* these peers
	stats     Stats

	peers   map[string]*peer
	readers chan *sqlite.DB

	// Durability and apply run off n.mu, so a slow fsync or SQL apply never delays
	// heartbeats, lease renewal or reads.
	applied     uint64            // last applied index, published under n.mu (sm.applied belongs to the applier)
	durable     uint64            // log[1..durable] is on disk; acks never claim more
	logGen      uint64            // bumped on every truncation; a write queued before it can't advance durable
	delivTerm   map[uint64]uint64 // follower: term of the leader that delivered log[i] (for oacks)
	leaderMatch uint64            // follower: log[1..leaderMatch] matches the leader of term matchTerm
	matchTerm   uint64
	lastSent    int64     // follower: Sent of the latest append, echoed in deferred acks
	lastAck     time.Time // follower: when we last answered the leader (bcast: periodic acks)
	pendCmt     uint64    // bcast: a commit notice for an index we don't hold yet...
	pendCmtTerm uint64    // ...and that entry's term
	cmtIdx      uint64    // bcast: our highest newly committed entry, not yet announced...
	cmtTerm     uint64    // ...and its term
	persistQ    chan persistOp
	applyCh     chan struct{}
	metaMu      sync.Mutex // the log database connection
	smMu        sync.Mutex // the state-machine connection
}

type persistOp struct {
	start uint64 // truncate from here, then append es
	es    []Entry
	gen   uint64
	end   uint64 // last index after this op
}

func Start(cfg Config) (*Node, error) {
	if cfg.HB <= 0 {
		return nil, fmt.Errorf("heartbeat must be positive")
	}
	if cfg.LeaderReads && cfg.LeaseReads {
		return nil, fmt.Errorf("choose either leader reads or lease reads")
	}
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
		trig: make(chan struct{}, 1), readers: make(chan *sqlite.DB, 16),
		delivTerm: map[uint64]uint64{}, persistQ: make(chan persistOp, 1<<16), applyCh: make(chan struct{}, 1)}
	rows, err := meta.Query("SELECT k, v FROM kv")
	if err != nil {
		return nil, err
	}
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
	n.commit, n.applied, n.durable = sm.applied, sm.applied, uint64(len(n.log)-1)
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
		if err := r.Exec("PRAGMA query_only=ON"); err != nil {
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
	go n.persistLoop()
	go n.applyLoop()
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
			w.Write(<-p.ch) // one length-prefixed frame (wire.go)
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
	b := encodeFrame(m)
	select {
	case p.ch <- b:
	default: // queue full: drop, Raft retransmits
		n.stats.Diag.SendDrops++
	}
}

// sendAll sends m to every peer, encoding it once. Called with n.mu held.
func (n *Node) sendAll(m *Msg) {
	m.From = n.id
	b := encodeFrame(m)
	for id, p := range n.peers {
		if n.dropped[id] {
			continue
		}
		select {
		case p.ch <- b:
		default: // queue full: drop, Raft retransmits
			n.stats.Diag.SendDrops++
		}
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
			r := bufio.NewReaderSize(c, 1<<16)
			var buf []byte
			for {
				m, err := readFrame(r, &buf)
				if err != nil {
					return // the peer redials
				}
				t0 := time.Now()
				n.mu.Lock()
				t1 := time.Now()
				if !n.dropped[m.From] && !n.dropIn[m.From] {
					n.step(m)
				}
				d := &n.stats.Diag
				if w := ms(t1.Sub(t0)); w > 50 {
					d.MuWaitOver50++
				}
				d.MuWaitMaxMs = max(d.MuWaitMaxMs, ms(t1.Sub(t0)))
				if w := ms(time.Since(t1)); w > d.StepMaxMs {
					d.StepMaxMs = w
				}
				if ms(time.Since(t1)) > 50 {
					d.StepOver50++
				}
				n.mu.Unlock()
			}
		}(c)
	}
}

func (n *Node) step(m *Msg) {
	switch m.T {
	case "readReq":
		if n.role == "leader" {
			res := n.leaderReadLocked(m.ReadSQL)
			n.send(m.From, &Msg{T: "readRes", ReadID: m.ReadID, ReadResult: &res})
		}
	case "readRes":
		if ch, ok := n.pending[m.ReadID]; ok && m.ReadResult != nil {
			delete(n.pending, m.ReadID)
			ch <- *m.ReadResult
		}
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
	case "oacks":
		for _, a := range m.Acks {
			n.recordOack(a.Idx, m.From, a.Term)
		}
	case "cmt":
		n.onCommitNotice(m.Idx, m.ETerm)
	}
	n.flushCommitNotice()
}

// ---------------------------------------------------------------- persistence

// A node must stop before acknowledging any state it failed to persist.
func (n *Node) mustPersist(err error) {
	if err != nil {
		log.Fatalf("[%s] persistence failed: %v", n.id, err)
	}
}

func (n *Node) saveHard() {
	n.metaMu.Lock()
	_, err := n.meta.Query("INSERT OR REPLACE INTO kv VALUES('term', ?), ('voted', ?)", int64(n.term), n.voted)
	n.metaMu.Unlock()
	n.mustPersist(err)
}

// appendLog updates the in-memory log now and queues the durable write. Nothing that
// depends on durability (acks, the leader sending entries, applying) looks past n.durable.
func (n *Node) appendLog(start uint64, es []Entry) {
	if start < uint64(len(n.log)) {
		n.logGen++
		n.durable = min(n.durable, start-1)
	}
	for j := start; j < uint64(len(n.log)); j++ {
		delete(n.reqIdx, n.log[j].Req)
		delete(n.delivTerm, j)
	}
	n.log = append(n.log[:start], es...)
	for i, e := range es {
		n.reqIdx[e.Req] = start + uint64(i)
	}
	n.persistQ <- persistOp{start: start, es: append([]Entry(nil), es...), gen: n.logGen, end: uint64(len(n.log) - 1)}
}

// persistLoop writes queued log changes in order, batching whatever has queued up into one
// transaction (one fsync), then publishes the new durable index.
func (n *Node) persistLoop() {
	for op := range n.persistQ {
		ops := []persistOp{op}
		for len(ops) < 1024 {
			select {
			case o := <-n.persistQ:
				ops = append(ops, o)
				continue
			default:
			}
			break
		}
		t0 := time.Now()
		n.metaMu.Lock()
		n.mustPersist(n.meta.Exec("BEGIN IMMEDIATE"))
		for _, o := range ops {
			_, err := n.meta.Query("DELETE FROM log WHERE idx >= ?", int64(o.start))
			n.mustPersist(err)
			for i, e := range o.es {
				_, err := n.meta.Query("INSERT INTO log VALUES(?,?,?,?,?,?,?)", int64(o.start)+int64(i), int64(e.Term), e.SQL, e.Req, e.Origin, e.Seed, e.TS)
				n.mustPersist(err)
			}
		}
		n.mustPersist(n.meta.Exec("COMMIT"))
		n.metaMu.Unlock()
		w := ms(time.Since(t0))
		n.mu.Lock()
		n.stats.Diag.FsyncMaxMs = max(n.stats.Diag.FsyncMaxMs, w)
		if w > 50 {
			n.stats.Diag.FsyncOver50++
		}
		n.onDurable(ops[len(ops)-1])
		n.mu.Unlock()
	}
}

// onDurable: log[1..last.end] is on disk (unless the log was truncated since last was queued;
// then a later op will report it). Send the acks that were waiting for it.
func (n *Node) onDurable(last persistOp) {
	if last.gen != n.logGen || last.end <= n.durable {
		return
	}
	old := n.durable
	n.durable = min(last.end, uint64(len(n.log)-1))
	if n.role == "leader" {
		if n.n == 1 {
			n.commit = n.durable
		}
		n.kick() // entries up to durable may now be sent
	} else if n.leader != "" {
		acks := map[string][]Ack{} // receiver -> positions this write made durable
		for j := old + 1; j <= n.durable; j++ {
			n.ackPosition(j, acks)
		}
		for origin, as := range acks {
			n.send(origin, &Msg{T: "oacks", Acks: as})
		}
		n.flushCommitNotice() // our own entries may have committed
		if m := min(n.leaderMatch, n.durable); m > 0 && n.matchTerm == n.term && !n.cfg.Bcast {
			n.send(n.leader, &Msg{T: "appR", Term: n.term, Sent: n.lastSent, OK: true, Match: m})
		}
	}
	n.signalApply()
}

// lastIdxTerm: the durable end of the log, which is what elections compare. Entries not yet
// on disk could vanish in a crash, and this node hasn't acknowledged them to anyone.
func (n *Node) lastIdxTerm() (uint64, uint64) {
	i := min(uint64(len(n.log)-1), n.durable)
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
		if n.role == "leader" && time.Since(n.leaderSince) >= electMin && !n.heardFromMajorityWithin(electMin) {
			n.becomeFollower(n.term, "")
			n.leader = ""
			n.resetElection()
		}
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
			if len(n.votes)*2 > n.n { // a single node is its own majority
				n.becomeLeader()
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
	n.leaderSince = time.Now()
	last := uint64(len(n.log) - 1)
	n.next, n.match, n.fullUpTo, n.digSent = map[string]uint64{}, map[string]uint64{}, map[string]uint64{}, map[string]uint64{}
	n.lastProgress, n.ackTime = map[string]time.Time{}, map[string]time.Time{}
	for p := range n.peers {
		n.next[p], n.fullUpTo[p], n.digSent[p] = last+1, last, n.applied
		n.lastProgress[p] = time.Now()
	}
	log.Printf("[%s] LEADER term=%d", n.id, n.term)
	n.leaderAppend(Entry{SQL: "SELECT 1", Req: fmt.Sprintf("noop-%s-%d", n.id, n.term), Origin: n.id})
	go n.replLoop(n.term)
}

// ---------------------------------------------------------------- leader replication

func (n *Node) kick() {
	select {
	case n.trig <- struct{}{}:
	default:
	}
}

// leaderAppend gives e its log position, term and timestamp. The timestamp is the leader's
// clock, but always after the previous entry's, so CURRENT_TIMESTAMP and 'now' never go
// backwards along the log: not when writes reach the leader in a different order from the
// one their receivers saw, nor across a leader change to a node whose clock is behind (the
// new leader's log holds every committed entry, so its tail is at least as late).
func (n *Node) leaderAppend(e Entry) {
	if _, dup := n.reqIdx[e.Req]; dup {
		return
	}
	e.Term, e.Ref = n.term, false
	e.TS = max(nowTS(), n.log[len(n.log)-1].TS+tsStep)
	n.appendLog(uint64(len(n.log)), []Entry{e}) // sent once durable (onDurable kicks)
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
	// Only entries already on our disk: followers' acks (and bcast receivers, which count the
	// leader's copy without an ack) rely on the leader having stored what it sent.
	last := min(uint64(len(n.log)-1), n.durable)
	if ni > n.match[p]+1 && now.Sub(n.lastProgress[p]) > 3*n.cfg.HB { // looks lost: resend in full
		ni = n.match[p] + 1
		n.fullUpTo[p] = last
		n.lastProgress[p] = now
	}
	end := min(last, ni+255)
	var es []Entry
	for j := ni; j <= end && end >= ni; j++ {
		e := n.log[j]
		if n.cfg.BcastPayload && j > n.fullUpTo[p] && e.Origin != n.id {
			e = Entry{Term: e.Term, Req: e.Req, Origin: e.Origin, TS: e.TS, Ref: true}
		}
		es = append(es, e)
	}
	// Digests applied since the last send to p. Scanning the whole digest map for each peer
	// cost the leader a core on 20 nodes and held n.mu while it did, so every write queued
	// behind it; digOrder is in index order, so search for the first new one instead.
	var digs map[uint64]string
	k := sort.Search(len(n.digOrder), func(k int) bool { return n.digOrder[k] > n.digSent[p] })
	for _, i := range n.digOrder[k:] {
		if d, ok := n.digests[i]; ok {
			if digs == nil {
				digs = map[uint64]string{}
			}
			digs[i] = d
			n.digSent[p] = i
		}
	}
	lease := n.leaseValid()
	if lease {
		n.stats.Diag.LeaseSends++
	} else {
		n.stats.Diag.NoLeaseSends++
	}
	n.send(p, &Msg{T: "app", Term: n.term, Prev: ni - 1, PrevTerm: n.log[ni-1].Term, Entries: es, Commit: n.commit,
		Digests: digs, Sent: mono(), Lease: lease})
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
	if m.Sent != 0 {
		w := ms(time.Since(monoTime(m.Sent)))
		n.stats.Diag.AckRTTMaxMs = max(n.stats.Diag.AckRTTMaxMs, w)
		if w > 100 {
			n.stats.Diag.AckRTTOver100++
		}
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
			n.signalApply()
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
	n.lastSent = m.Sent
	{
		d, now := &n.stats.Diag, time.Now()
		if !n.lastApp.IsZero() {
			d.AppGapMaxMs = max(d.AppGapMaxMs, ms(now.Sub(n.lastApp)))
		}
		n.lastApp = now
		if m.Lease && n.leaseTerm == m.Term && !n.lastLease.IsZero() {
			g := ms(now.Sub(n.lastLease))
			d.LeaseGapMaxMs = max(d.LeaseGapMaxMs, g)
			if g > 100 {
				d.LeaseGapOver100++
			}
		}
	}
	if m.Lease {
		n.lastLease, n.leaseTerm, n.hbCommit = time.Now(), m.Term, m.Commit
	}
	n.resetElection()
	for i, d := range m.Digests {
		if i <= n.applied {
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
			// The payload (SQL, seed) comes from the broadcast or our own log; the term and
			// timestamp are the leader's.
			full, ok := n.bcastPend[e.Req]
			if !ok {
				j := m.Prev + 1 + uint64(i)
				if j >= uint64(len(n.log)) || n.log[j].Req != e.Req {
					n.send(m.From, &Msg{T: "appR", Term: n.term, Sent: m.Sent, Hint: j, NeedFull: true})
					return
				}
				full = n.log[j]
			}
			full.Term, full.TS, full.Ref = e.Term, e.TS, false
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
				n.delivTerm[k] = m.Term // its position is confirmed once durable (onDurable)
			}
			break
		}
	}
	lastNew := m.Prev + uint64(len(m.Entries))
	if n.matchTerm != n.term {
		n.leaderMatch, n.matchTerm = 0, n.term
	}
	n.leaderMatch = max(n.leaderMatch, lastNew)
	if c := min(m.Commit, lastNew); c > n.commit {
		n.commit = c
		n.signalApply()
	}
	n.checkPendingCommit()
	// The reply renews the leader's read lease and reports how far our log matches (only
	// what is on disk). In bcast mode commits don't depend on it (positions are acked to the
	// receiver), so answer only every HB/4: the leader's heartbeats keep that at least once
	// per heartbeat, inside its 2-heartbeat lease window.
	if !n.cfg.Bcast || time.Since(n.lastAck) >= n.cfg.HB/4 {
		n.lastAck = time.Now()
		n.send(m.From, &Msg{T: "appR", Term: n.term, Sent: m.Sent, OK: true, Match: min(lastNew, n.durable)})
	}
}

// onCommitNotice: a receiver committed (idx, term). If our log holds that entry, everything
// up to it is committed here too (log matching); otherwise remember it until it arrives.
func (n *Node) onCommitNotice(idx, term uint64) {
	if idx <= n.commit {
		return
	}
	if idx < uint64(len(n.log)) && n.log[idx].Term == term {
		n.commit = idx
		n.signalApply()
		if n.role == "leader" && !n.cfg.BcastPayload {
			n.kick() // followers learn the commit index from the leader's appends
		}
		return
	}
	if idx > n.pendCmt {
		n.pendCmt, n.pendCmtTerm = idx, term
	}
}

func (n *Node) checkPendingCommit() {
	if n.pendCmt > n.commit && n.pendCmt < uint64(len(n.log)) {
		idx, t := n.pendCmt, n.pendCmtTerm
		n.pendCmt = 0
		n.onCommitNotice(idx, t)
	}
}

// ackPosition: in bcast mode, once log[j] is durable, confirm its position straight to the
// receiver, tagged with the term of the leader that delivered it.
//
// Only while still in the term it was delivered in: once we have moved to a newer term we
// may have voted (on our durable log, which lacked this entry) for a leader that doesn't
// have it, and an ack now could let the old receiver commit a write that leader will
// overwrite. TLC found this (tla/BcastRaft.tla, AckOldTerm). The write still commits
// through the new leader if it keeps the entry.
func (n *Node) ackPosition(j uint64, acks map[string][]Ack) {
	t, ok := n.delivTerm[j]
	if !n.cfg.Bcast || !ok {
		return
	}
	delete(n.delivTerm, j)
	if t != n.term {
		return
	}
	e := n.log[j]
	if e.Origin == n.id {
		n.recordOack(j, n.id, t)
	} else {
		acks[e.Origin] = append(acks[e.Origin], Ack{Idx: j, ETerm: e.Term, Term: t})
	}
}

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
		n.signalApply()
		n.cmtIdx, n.cmtTerm = idx, e.Term // announced by flushCommitNotice
	}
}

// flushCommitNotice tells every node the highest entry of ours committed since the last
// notice. A notice covers everything before it (log matching), so one per batch of acks is
// enough. Called with n.mu held, after handling a peer message or a durable log write.
//
// Without BcastPayload only the leader is told, and it passes the commit index on in its
// appends, batched with whatever it sends next; a leader that is the receiver just sends.
func (n *Node) flushCommitNotice() {
	if n.cmtIdx == 0 {
		return
	}
	switch {
	case n.cfg.BcastPayload:
		n.sendAll(&Msg{T: "cmt", Term: n.term, Idx: n.cmtIdx, ETerm: n.cmtTerm})
	case n.role == "leader":
		n.kick()
	case n.leader != "":
		n.send(n.leader, &Msg{T: "cmt", Term: n.term, Idx: n.cmtIdx, ETerm: n.cmtTerm})
	}
	n.cmtIdx = 0
}

// ---------------------------------------------------------------- applying

func (n *Node) signalApply() {
	select {
	case n.applyCh <- struct{}{}:
	default:
	}
}

// applyLoop executes committed, durable entries on the state machine without holding n.mu,
// then publishes the results (applied index, digests, client replies) under it.
func (n *Node) applyLoop() {
	type done struct {
		j   uint64
		e   Entry
		res ExecResult
	}
	for range n.applyCh {
		for {
			n.mu.Lock()
			from, upto := n.applied+1, min(n.commit, n.durable)
			if upto > from+255 {
				upto = from + 255
			}
			var es []Entry
			if upto >= from {
				es = append(es, n.log[from:upto+1]...)
			}
			n.mu.Unlock()
			if len(es) == 0 {
				break
			}
			t0 := time.Now()
			out := make([]done, 0, len(es))
			n.smMu.Lock()
			for i, e := range es {
				j := from + uint64(i)
				n.mustPersist(n.sm.Begin())
				res := n.sm.Exec(e.SQL, e.Seed, e.TS)
				if err := n.sm.CommitAt(j); err != nil {
					log.Fatalf("[%s] commit %d: %v", n.id, j, err)
				}
				out = append(out, done{j, e, res})
			}
			n.smMu.Unlock()
			n.mu.Lock()
			n.stats.Diag.ApplyMaxMs = max(n.stats.Diag.ApplyMaxMs, ms(time.Since(t0)))
			for _, d := range out {
				j, e, res := d.j, d.e, d.res
				n.applied = j
				if len(e.Req) < 5 || e.Req[:5] != "noop-" {
					n.digests[j] = res.Digest
					delete(n.digests, j-5000)
					n.digOrder = append(n.digOrder, j)
					if len(n.digOrder) > 10000 { // keep about the 5000 the map keeps
						n.digOrder = append(n.digOrder[:0], n.digOrder[len(n.digOrder)-5000:]...)
					}
					if x, ok := n.expected[j]; ok {
						delete(n.expected, j)
						n.verify(j, x)
					}
				}
				delete(n.bcastPend, e.Req)
				delete(n.oacks, j)
				if ch, ok := n.pending[e.Req]; ok {
					delete(n.pending, e.Req)
					ch <- Result{OK: res.OK, Err: res.Err, Rows: res.Rows, Idx: j, Digest: res.Digest}
				}
			}
			n.mu.Unlock()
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

// tsStep separates consecutive timestamps in the log: 1 µs, well above float64's resolution
// for Unix seconds (about 0.24 µs).
const tsStep = 1e-6

var monoStart = time.Now()

func mono() int64                 { return int64(time.Since(monoStart)) }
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
	if n.applied < n.hbCommit {
		return false, "catching up"
	}
	return true, ""
}

func (n *Node) Query(sql string) Result {
	r := <-n.readers
	ro, err := r.UserReadOnly(sql)
	n.readers <- r
	if err == nil && ro {
		if n.cfg.LeaderReads {
			return n.readAtLeader(sql)
		}
		if n.cfg.LeaseReads {
			return n.read(sql)
		}
		// A unique, committed barrier orders this read after all earlier completed writes.
		// Unlike a received lease flag, this needs no bound on message delay.
		if res := n.write("SELECT 1"); !res.OK {
			return res
		}
		return n.readAfterBarrier(sql)
	}
	return n.write(sql)
}

// readWait: how long a read waits for a lease (or to catch up) before giving up. Waiting is
// always safe; only the lease decides whether a read may run.
const readWait = time.Second

func (n *Node) read(sql string) Result {
	deadline := time.Now().Add(readWait)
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
	rows, err := r.UserQuery(sql)
	n.readers <- r
	if err != nil {
		return Result{Err: err.Error()}
	}
	return Result{OK: true, Rows: rows}
}

// These reads deliberately use the same leader-local semantics documented by dqlite:
// an isolated former leader may briefly return a committed but stale snapshot.
func (n *Node) leaderReadLocked(sql string) Result {
	if n.diverged != nil {
		return Result{Err: "diverged"}
	}
	r := <-n.readers
	defer func() { n.readers <- r }()
	ro, err := r.UserReadOnly(sql)
	if err != nil {
		return Result{Err: err.Error()}
	}
	if !ro {
		return Result{Err: "read request must be read-only"}
	}
	rows, err := r.UserQuery(sql)
	if err != nil {
		return Result{Err: err.Error()}
	}
	n.stats.Reads++
	return Result{OK: true, Rows: rows, Idx: n.applied}
}

func (n *Node) readAtLeader(sql string) Result {
	n.mu.Lock()
	if n.role == "leader" {
		res := n.leaderReadLocked(sql)
		n.mu.Unlock()
		return res
	}
	if n.leader == "" {
		n.mu.Unlock()
		return Result{Err: "no leader"}
	}
	id := fmt.Sprintf("read-%s-%d-%d", n.id, time.Now().UnixNano(), rand.Int63())
	ch := make(chan Result, 1)
	n.pending[id] = ch
	n.send(n.leader, &Msg{T: "readReq", ReadID: id, ReadSQL: sql})
	n.mu.Unlock()
	select {
	case res := <-ch:
		return res
	case <-time.After(5 * time.Second):
		n.mu.Lock()
		delete(n.pending, id)
		n.mu.Unlock()
		return Result{Err: "read timeout"}
	}
}

func (n *Node) readAfterBarrier(sql string) Result {
	r := <-n.readers
	defer func() { n.readers <- r }()
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.diverged != nil {
		return Result{Err: "diverged"}
	}
	rows, err := r.UserQuery(sql)
	if err != nil {
		return Result{Err: err.Error()}
	}
	n.stats.Reads++
	return Result{OK: true, Rows: rows, Idx: n.applied}
}

func (n *Node) submit(e Entry) {
	if n.cfg.BcastPayload && n.role != "leader" { // the leader ships its own writes in full
		n.bcastPend[e.Req] = e
		n.sendAll(&Msg{T: "bcast", E: &e})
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
	// The leader sets TS; CURRENT_TIMESTAMP etc. are rewritten from it when the entry is applied.
	e := Entry{SQL: sql, Req: fmt.Sprintf("%s-%d-%d", n.id, time.Now().UnixNano(), rand.Int63()),
		Origin: n.id, Seed: rand.Int63()}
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
		"log": len(n.log) - 1, "commit": n.commit, "applied": n.applied,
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
				case "diagreset":
					n.mu.Lock()
					n.stats.Diag = Diag{}
					n.mu.Unlock()
					resp = map[string]any{"ok": true}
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
					n.smMu.Lock()
					err := n.sm.db.Exec(q.SQL)
					n.smMu.Unlock()
					resp = Result{OK: err == nil}
				}
				if enc.Encode(resp) != nil {
					return
				}
			}
		}(c)
	}
}
