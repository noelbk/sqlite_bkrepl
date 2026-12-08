----------------------------- MODULE BcastRaft -----------------------------
(***************************************************************************)
(* Raft with the "broadcast" commit path used by the prototype.            *)
(*                                                                         *)
(* A receiving node broadcasts a client write; the leader appends it to    *)
(* its log (that position is the global order) and replicates it; every    *)
(* follower that appends it sends an order-ack straight to the receiver,   *)
(* which treats the write as committed once a majority holds it and then   *)
(* acknowledges the client -- possibly before the leader knows.            *)
(*                                                                         *)
(* The key rule: an order-ack only counts if it was delivered by the       *)
(* leader of the entry's own term (Raft's "only count replicas of          *)
(* current-term entries" rule, Figure 8 of the Raft paper).  Setting       *)
(* CheckDeliveredTerm = FALSE drops that rule; TLC then finds an           *)
(* acknowledged write that a later leader overwrites.                      *)
(*                                                                         *)
(* Network: a set of in-flight messages, delivered in any order or dropped *)
(* (loss, reordering).  Duplicates are not modelled.                       *)
(*                                                                         *)
(* Durability: appends update the in-memory log; Persist writes it to disk *)
(* later (the prototype's background log writer).  durLen[i] is how much   *)
(* of log[i] is on disk.  Crash(i) loses everything else in memory: the    *)
(* unpersisted log suffix, order-acks, votes received.  Rules the          *)
(* prototype follows and the model checks:                                 *)
(*  - followers send order-acks only for entries on disk, and report only  *)
(*    durable entries as matching (AckBeforeDurable = TRUE breaks this;    *)
(*    TLC then finds a lost acknowledged write);                           *)
(*  - the leader sends only entries on its own disk;                       *)
(*  - elections compare the durable log;                                   *)
(*  - an order-ack is sent only in the term the entry was delivered in      *)
(*    (AckOldTerm = TRUE drops this; TLC finds a lost acknowledged write).  *)
(* Commit notices: a receiver that commits (idx, term) tells every node;   *)
(* a node holding that entry may commit up to idx (log matching).          *)
(* Order-acks also go to the leader for its own writes.  Append replies    *)
(* (AER) may be dropped like any message, which covers periodic acks.      *)
(***************************************************************************)
EXTENDS Naturals, Sequences, FiniteSets, TLC

CONSTANTS Server, Value, MaxTerm, MaxLogLen, MaxMsgs, CheckDeliveredTerm, Nil,
          MaxCrashes, AckBeforeDurable, AckOldTerm

VARIABLES
    currentTerm, role, votedFor, log, commitIndex,
    votesGranted, matchIndex,
    oacks,       \* oacks[o]: order-acks received by origin o
    msgs,        \* the network
    acked,       \* ghost: writes acknowledged to a client, as [idx, entry]
    leaderCommitted, \* ghost: entries the leader committed, as [idx, entry]
    written,     \* ghost: values already submitted by clients
    durLen,      \* durLen[i]: log[i][1..durLen[i]] is on disk
    dterm,       \* dterm[i][k]: term of the leader that delivered log[i][k] (0: none pending)
    crashes      \* number of crashes so far (bounded by MaxCrashes)

vars == <<currentTerm, role, votedFor, log, commitIndex, votesGranted,
          matchIndex, oacks, msgs, acked, leaderCommitted, written, durLen, dterm, crashes>>
pvars == <<durLen, dterm, crashes>>

Quorum(S) == Cardinality(S) * 2 > Cardinality(Server)
LastTerm(l) == IF Len(l) = 0 THEN 0 ELSE l[Len(l)].term
Min(a, b) == IF a < b THEN a ELSE b
Max(a, b) == IF a > b THEN a ELSE b
DLog(i) == SubSeq(log[i], 1, durLen[i])

Send(m) == msgs' = msgs \cup {m}
Reply(req, m) == msgs' = (msgs \ {req}) \cup {m}

Drop(m) ==
    /\ msgs' = msgs \ {m}
    /\ UNCHANGED <<currentTerm, role, votedFor, log, commitIndex, votesGranted, matchIndex, oacks, acked, leaderCommitted, written>>
    /\ UNCHANGED pvars

Init ==
    /\ currentTerm = [s \in Server |-> 0]
    /\ role = [s \in Server |-> "follower"]
    /\ votedFor = [s \in Server |-> Nil]
    /\ log = [s \in Server |-> <<>>]
    /\ commitIndex = [s \in Server |-> 0]
    /\ votesGranted = [s \in Server |-> {}]
    /\ matchIndex = [s \in Server |-> [t \in Server |-> 0]]
    /\ oacks = [s \in Server |-> {}]
    /\ msgs = {}
    /\ acked = {}
    /\ leaderCommitted = {}
    /\ written = {}
    /\ durLen = [s \in Server |-> 0]
    /\ dterm = [s \in Server |-> [k \in 1..MaxLogLen |-> 0]]
    /\ crashes = 0

---------------------------------------------------------------------------
(* Elections *)

Timeout(i) ==
    /\ role[i] \in {"follower", "candidate"}
    /\ currentTerm[i] < MaxTerm
    /\ currentTerm' = [currentTerm EXCEPT ![i] = @ + 1]
    /\ role' = [role EXCEPT ![i] = "candidate"]
    /\ votedFor' = [votedFor EXCEPT ![i] = i]
    /\ votesGranted' = [votesGranted EXCEPT ![i] = {i}]
    /\ msgs' = msgs \cup {[type |-> "RV", from |-> i, to |-> j, term |-> currentTerm[i] + 1,
                           lastIdx |-> durLen[i], lastTerm |-> LastTerm(DLog(i))] : j \in Server \ {i}}
    /\ UNCHANGED <<log, commitIndex, matchIndex, oacks, acked, leaderCommitted, written>>
    /\ UNCHANGED pvars

\* Any message with a higher term makes the receiver adopt it and step down.
UpdateTerm(i, m) ==
    /\ m.type \in {"RV", "RVR", "AE", "AER"} /\ m.to = i
    /\ m.term > currentTerm[i]
    /\ currentTerm' = [currentTerm EXCEPT ![i] = m.term]
    /\ role' = [role EXCEPT ![i] = "follower"]
    /\ votedFor' = [votedFor EXCEPT ![i] = Nil]
    /\ UNCHANGED <<log, commitIndex, votesGranted, matchIndex, oacks, msgs, acked, leaderCommitted, written>>
    /\ UNCHANGED pvars

HandleRV(i, m) ==
    /\ m.type = "RV" /\ m.to = i /\ m.term = currentTerm[i]
    /\ LET upToDate == \/ m.lastTerm > LastTerm(DLog(i))
                       \/ m.lastTerm = LastTerm(DLog(i)) /\ m.lastIdx >= durLen[i]
           grant == upToDate /\ votedFor[i] \in {Nil, m.from}
       IN /\ votedFor' = [votedFor EXCEPT ![i] = IF grant THEN m.from ELSE @]
          /\ Reply(m, [type |-> "RVR", from |-> i, to |-> m.from, term |-> currentTerm[i], granted |-> grant])
    /\ UNCHANGED <<currentTerm, role, log, commitIndex, votesGranted, matchIndex, oacks, acked, leaderCommitted, written>>
    /\ UNCHANGED pvars

HandleRVR(i, m) ==
    /\ m.type = "RVR" /\ m.to = i /\ m.term = currentTerm[i] /\ role[i] = "candidate" /\ m.granted
    /\ votesGranted' = [votesGranted EXCEPT ![i] = @ \cup {m.from}]
    /\ msgs' = msgs \ {m}
    /\ UNCHANGED <<currentTerm, role, votedFor, log, commitIndex, matchIndex, oacks, acked, leaderCommitted, written>>
    /\ UNCHANGED pvars

BecomeLeader(i) ==
    /\ role[i] = "candidate" /\ Quorum(votesGranted[i])
    /\ role' = [role EXCEPT ![i] = "leader"]
    /\ matchIndex' = [matchIndex EXCEPT ![i] = [t \in Server |-> 0]]
    /\ UNCHANGED <<currentTerm, votedFor, log, commitIndex, votesGranted, oacks, msgs, acked, leaderCommitted, written>>
    /\ UNCHANGED pvars

---------------------------------------------------------------------------
(* Writes *)

\* A client sends write v to node r, which broadcasts it (only the leader's copy matters
\* for safety; followers get the payload inside the append).
ClientWrite(r, v) ==
    /\ v \notin written
    /\ written' = written \cup {v}
    /\ Send([type |-> "BC", from |-> r, val |-> v])
    /\ UNCHANGED <<currentTerm, role, votedFor, log, commitIndex, votesGranted, matchIndex, oacks, acked, leaderCommitted>>
    /\ UNCHANGED pvars

\* The leader orders a broadcast write by appending it.
LeaderAppend(i, m) ==
    /\ m.type = "BC" /\ role[i] = "leader"
    /\ Len(log[i]) < MaxLogLen
    /\ \A k \in 1..Len(log[i]) : log[i][k].val # m.val
    /\ log' = [log EXCEPT ![i] = Append(@, [term |-> currentTerm[i], val |-> m.val, origin |-> m.from])]
    /\ msgs' = msgs \ {m}
    /\ UNCHANGED <<currentTerm, role, votedFor, commitIndex, votesGranted, matchIndex, oacks, acked, leaderCommitted, written>>
    /\ UNCHANGED pvars

\* The leader sends an append for any prefix point p (over-approximates nextIndex),
\* carrying an entry only if it is on the leader's disk.
SendAppend(i, j, p) ==
    /\ role[i] = "leader" /\ i # j /\ p <= Len(log[i])
    /\ LET ents == IF p < durLen[i] THEN <<log[i][p + 1]>> ELSE <<>>
       IN Send([type |-> "AE", from |-> i, to |-> j, term |-> currentTerm[i],
                prevIdx |-> p, prevTerm |-> IF p = 0 THEN 0 ELSE log[i][p].term,
                ents |-> ents, commit |-> Min(commitIndex[i], p + Len(ents))])
    /\ UNCHANGED <<currentTerm, role, votedFor, log, commitIndex, votesGranted, matchIndex, oacks, acked, leaderCommitted, written>>
    /\ UNCHANGED pvars

HandleAE(i, m) ==
    /\ m.type = "AE" /\ m.to = i /\ m.term = currentTerm[i]
    /\ m.prevIdx <= Len(log[i])
    /\ IF m.prevIdx = 0 THEN TRUE ELSE log[i][m.prevIdx].term = m.prevTerm
    /\ LET idx == m.prevIdx + 1
           new == m.ents # <<>> /\ ~(Len(log[i]) >= idx /\ log[i][idx].term = m.ents[1].term)
           newLog == IF new THEN Append(SubSeq(log[i], 1, m.prevIdx), m.ents[1]) ELSE log[i]
           newDur == IF new THEN Min(durLen[i], m.prevIdx) ELSE durLen[i]
           ackDur == IF AckBeforeDurable THEN Len(newLog) ELSE newDur
           match == m.prevIdx + Len(m.ents)
           e == m.ents[1]
           ack == [type |-> "OA", from |-> i, to |-> e.origin, idx |-> idx,
                   eterm |-> e.term, dterm |-> m.term]
       IN /\ log' = [log EXCEPT ![i] = newLog]
          /\ durLen' = [durLen EXCEPT ![i] = newDur]
          /\ dterm' = IF new /\ ~AckBeforeDurable THEN [dterm EXCEPT ![i][idx] = m.term] ELSE dterm
          /\ role' = [role EXCEPT ![i] = "follower"]
          /\ commitIndex' = [commitIndex EXCEPT ![i] = Max(@, Min(m.commit, match))]
          /\ msgs' = (msgs \ {m}) \cup {[type |-> "AER", from |-> i, to |-> m.from, term |-> currentTerm[i], match |-> Min(match, ackDur)]}
                          \cup (IF new /\ AckBeforeDurable THEN {ack} ELSE {})
    /\ UNCHANGED <<currentTerm, votedFor, votesGranted, matchIndex, oacks, acked, leaderCommitted, written, crashes>>

\* The background log writer: everything in memory reaches the disk; a follower then sends
\* the order-acks that waited for it (to the entry's receiver, the leader included), but only
\* while it is still in the term in which the entry was delivered.  Without that check
\* (AckOldTerm = TRUE) TLC finds: a follower holds an entry only in memory, votes (on its
\* durable log) for a candidate that lacks it, then persists it and acks the old leader, which
\* commits a write the new leader doesn't have.
Persist(i) ==
    /\ durLen[i] < Len(log[i])
    /\ durLen' = [durLen EXCEPT ![i] = Len(log[i])]
    /\ dterm' = [dterm EXCEPT ![i] = [k \in 1..MaxLogLen |-> IF k > durLen[i] /\ k <= Len(log[i]) THEN 0 ELSE @[k]]]
    /\ msgs' = msgs \cup {[type |-> "OA", from |-> i, to |-> log[i][k].origin, idx |-> k,
                           eterm |-> log[i][k].term, dterm |-> dterm[i][k]] :
                          k \in {k \in durLen[i] + 1 .. Len(log[i]) :
                                    role[i] # "leader" /\
                                    IF AckOldTerm THEN dterm[i][k] # 0 ELSE dterm[i][k] = currentTerm[i]}}
    /\ UNCHANGED <<currentTerm, role, votedFor, log, commitIndex, votesGranted, matchIndex, oacks, acked, leaderCommitted, written, crashes>>

\* A crash loses what is only in memory.  On restart commitIndex is the applied index,
\* which never exceeds the durable log.
Crash(i) ==
    /\ crashes < MaxCrashes
    /\ crashes' = crashes + 1
    /\ log' = [log EXCEPT ![i] = DLog(i)]
    /\ commitIndex' = [commitIndex EXCEPT ![i] = Min(@, durLen[i])]
    /\ role' = [role EXCEPT ![i] = "follower"]
    /\ votesGranted' = [votesGranted EXCEPT ![i] = {}]
    /\ matchIndex' = [matchIndex EXCEPT ![i] = [t \in Server |-> 0]]
    /\ oacks' = [oacks EXCEPT ![i] = {}]
    /\ dterm' = [dterm EXCEPT ![i] = [k \in 1..MaxLogLen |-> 0]]
    /\ UNCHANGED <<currentTerm, votedFor, msgs, acked, leaderCommitted, written, durLen>>

HandleAER(i, m) ==
    /\ m.type = "AER" /\ m.to = i /\ m.term = currentTerm[i] /\ role[i] = "leader"
    /\ matchIndex' = [matchIndex EXCEPT ![i][m.from] = Max(@, m.match)]
    /\ msgs' = msgs \ {m}
    /\ UNCHANGED <<currentTerm, role, votedFor, log, commitIndex, votesGranted, oacks, acked, leaderCommitted, written>>
    /\ UNCHANGED pvars

\* Ordinary Raft commit by the leader.
LeaderCommit(i, idx) ==
    /\ role[i] = "leader" /\ idx > commitIndex[i] /\ idx <= Len(log[i])
    /\ log[i][idx].term = currentTerm[i]
    /\ Quorum({i} \cup {t \in Server : matchIndex[i][t] >= idx})
    /\ commitIndex' = [commitIndex EXCEPT ![i] = idx]
    /\ leaderCommitted' = leaderCommitted \cup {[idx |-> k, entry |-> log[i][k]] : k \in 1..idx}
    /\ UNCHANGED <<currentTerm, role, votedFor, log, votesGranted, matchIndex, oacks, msgs, acked, written>>
    /\ UNCHANGED pvars

\* The receiver collects order-acks.
HandleOA(o, m) ==
    /\ m.type = "OA" /\ m.to = o
    /\ oacks' = [oacks EXCEPT ![o] = @ \cup {m}]
    /\ msgs' = msgs \ {m}
    /\ UNCHANGED <<currentTerm, role, votedFor, log, commitIndex, votesGranted, matchIndex, acked, leaderCommitted, written>>
    /\ UNCHANGED pvars

\* The receiver commits its own write on a majority and acknowledges the client.
\* Counted: the leader of the entry's term (which appended it) + valid order-acks.
OriginCommit(o, idx) ==
    /\ idx <= Len(log[o]) /\ log[o][idx].origin = o /\ idx > commitIndex[o]
    /\ LET e == log[o][idx]
           ackers == {a.from : a \in {x \in oacks[o] :
                        /\ x.idx = idx /\ x.eterm = e.term
                        /\ (CheckDeliveredTerm => x.dterm = e.term)}}
       IN /\ Cardinality(ackers) + 1 > Cardinality(Server) \div 2
          /\ commitIndex' = [commitIndex EXCEPT ![o] = idx]
          /\ acked' = acked \cup {[idx |-> idx, entry |-> e]}
          /\ msgs' = msgs \cup {[type |-> "CN", from |-> o, to |-> j, idx |-> idx, eterm |-> e.term] : j \in Server \ {o}}
    /\ UNCHANGED <<currentTerm, role, votedFor, log, votesGranted, matchIndex, oacks, leaderCommitted, written>>
    /\ UNCHANGED pvars

\* A commit notice: if we hold the entry (same index and term), everything up to it is
\* committed (log matching).  Otherwise the notice waits (or is lost).
HandleCN(i, m) ==
    /\ m.type = "CN" /\ m.to = i
    /\ m.idx <= Len(log[i]) /\ log[i][m.idx].term = m.eterm
    /\ commitIndex' = [commitIndex EXCEPT ![i] = Max(@, m.idx)]
    /\ msgs' = msgs \ {m}
    /\ UNCHANGED <<currentTerm, role, votedFor, log, votesGranted, matchIndex, oacks, acked, leaderCommitted, written>>
    /\ UNCHANGED pvars

---------------------------------------------------------------------------
Next ==
    \/ \E i \in Server : Timeout(i) \/ BecomeLeader(i) \/ Persist(i) \/ Crash(i)
    \/ \E i \in Server, m \in msgs :
          \/ UpdateTerm(i, m) \/ HandleRV(i, m) \/ HandleRVR(i, m)
          \/ LeaderAppend(i, m) \/ HandleAE(i, m) \/ HandleAER(i, m) \/ HandleOA(i, m)
          \/ HandleCN(i, m)
    \/ \E m \in msgs : Drop(m)
    \/ \E r \in Server, v \in Value : ClientWrite(r, v)
    \/ \E i, j \in Server, p \in 0..MaxLogLen : SendAppend(i, j, p)
    \/ \E i \in Server, idx \in 1..MaxLogLen : LeaderCommit(i, idx) \/ OriginCommit(i, idx)

Spec == Init /\ [][Next]_vars

---------------------------------------------------------------------------
(* Properties *)

\* Raft's election safety: at most one leader per term.
ElectionSafety ==
    \A i, j \in Server : role[i] = "leader" /\ role[j] = "leader" /\ currentTerm[i] = currentTerm[j] => i = j

\* Committed prefixes agree everywhere (whether the commit was learned from the leader
\* or from order-acks).
StateMachineSafety ==
    \A i, j \in Server : \A k \in 1..Min(commitIndex[i], commitIndex[j]) :
        k <= Len(log[i]) /\ k <= Len(log[j]) /\ log[i][k] = log[j][k]

\* A write acknowledged to a client is in the log of every later-term leader.
AckedWritesDurable ==
    \A a \in acked \cup leaderCommitted : \A i \in Server :
        (role[i] = "leader" /\ currentTerm[i] > a.entry.term) =>
            (a.idx <= Len(log[i]) /\ log[i][a.idx] = a.entry)

\* Nothing is ever committed beyond what a node actually holds.
CommitWithinLog == \A i \in Server : commitIndex[i] <= Len(log[i])

\* State-space bound for model checking.
MsgBound == Cardinality(msgs) <= MaxMsgs

TypeOK == \A i \in Server : role[i] \in {"follower", "candidate", "leader"}
=============================================================================
