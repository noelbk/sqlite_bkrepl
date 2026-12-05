----------------------------- MODULE LeaseRead -----------------------------
(***************************************************************************)
(* Timed model of the read rule: may a node answer a read locally?         *)
(*                                                                         *)
(* Logs are abstracted away; what matters is who leads which term, when.   *)
(* A global clock `now` advances in ticks.  Messages are delivered within  *)
(* D ticks or lost (bounded delay, loss allowed).                          *)
(*                                                                         *)
(*  - Leader lease: a majority (counting the leader) acknowledged appends  *)
(*    the leader SENT within the last L ticks.                             *)
(*  - Appends carry `lease` = whether the leader held its lease when it    *)
(*    sent them.                                                           *)
(*  - A follower may read for L ticks after RECEIVING a lease-carrying     *)
(*    append.                                                              *)
(*  - Elections: a node may start one only after ET ticks without hearing  *)
(*    from a leader.  With Sticky = TRUE, a node also refuses to vote      *)
(*    while it has heard from a leader within ET, and a leader refuses     *)
(*    while a majority was in contact within LeaderWindow (= ET).          *)
(*                                                                         *)
(* Safety property ReadSafe: whenever a node can answer a read under term  *)
(* T, no leader of a later term exists.  (A later leader is what could     *)
(* commit writes the reader would miss.)  Expected to hold iff Sticky and  *)
(* 2*L + D <= ET.  In the prototype L = 2 heartbeats = 100 ms, ET = 300 ms *)
(* minimum, so the bound needs one-way delay D <= 100 ms.                  *)
(***************************************************************************)
EXTENDS Integers, FiniteSets

CONSTANTS Server, MaxTerm, MaxTime, L, D, ET, Sticky, LeaderWindow, Nil

VARIABLES now, term, role, votedFor, votes,
          lastHeard,  \* last time a node heard from a leader of its term (or reset its timer)
          leaseRecv,  \* follower: when it last received a lease-carrying append
          leaseTerm,  \* ...and that append's term
          ackSent,    \* leader i: ackSent[i][j] = send time of the latest append j acknowledged
          msgs

vars == <<now, term, role, votedFor, votes, lastHeard, leaseRecv, leaseTerm, ackSent, msgs>>

Never == 0 - 1000  \* "long ago" (Int)

Quorum(S) == Cardinality(S) * 2 > Cardinality(Server)

LeaseValid(i) ==
    /\ role[i] = "leader"
    /\ Quorum({i} \cup {j \in Server \ {i} : now - ackSent[i][j] < L})

\* Can node s answer a read now, and under which term?
CanRead(s) ==
    \/ LeaseValid(s)
    \/ role[s] = "follower" /\ now - leaseRecv[s] < L /\ leaseTerm[s] = term[s]
ReadTerm(s) == IF role[s] = "leader" THEN term[s] ELSE leaseTerm[s]

Init ==
    /\ now = 0
    /\ term = [s \in Server |-> 0]
    /\ role = [s \in Server |-> "follower"]
    /\ votedFor = [s \in Server |-> Nil]
    /\ votes = [s \in Server |-> {}]
    /\ lastHeard = [s \in Server |-> 0]
    /\ leaseRecv = [s \in Server |-> Never]
    /\ leaseTerm = [s \in Server |-> 0]
    /\ ackSent = [s \in Server |-> [t \in Server |-> Never]]
    /\ msgs = {}

\* Time passes; messages older than D can no longer be delivered (they are lost).
Tick ==
    /\ now < MaxTime
    /\ now' = now + 1
    /\ msgs' = {m \in msgs : m.sent + D >= now + 1}
    /\ UNCHANGED <<term, role, votedFor, votes, lastHeard, leaseRecv, leaseTerm, ackSent>>

Drop(m) ==
    /\ msgs' = msgs \ {m}
    /\ UNCHANGED <<now, term, role, votedFor, votes, lastHeard, leaseRecv, leaseTerm, ackSent>>

Timeout(i) ==
    /\ role[i] # "leader"
    /\ now - lastHeard[i] >= ET
    /\ term[i] < MaxTerm
    /\ term' = [term EXCEPT ![i] = @ + 1]
    /\ role' = [role EXCEPT ![i] = "candidate"]
    /\ votedFor' = [votedFor EXCEPT ![i] = i]
    /\ votes' = [votes EXCEPT ![i] = {i}]
    /\ lastHeard' = [lastHeard EXCEPT ![i] = now]
    /\ msgs' = msgs \cup {[type |-> "RV", from |-> i, to |-> j, term |-> term[i] + 1, sent |-> now] : j \in Server \ {i}}
    /\ UNCHANGED <<now, leaseRecv, leaseTerm, ackSent>>

\* Sticky: a follower that heard from a leader within ET, or a leader that heard from a
\* majority within ET, ignores vote requests (and does not adopt their term).  The leader's
\* window must be ET, not L: the leader itself is in every lease majority, so if it voted
\* as soon as its lease lapsed, a newer leader could exist while a lease-carrying append it
\* sent just before is still in flight (TLC found exactly this with the L window).
LeaderSticky(j) ==
    role[j] = "leader" /\ Quorum({j} \cup {k \in Server \ {j} : now - ackSent[j][k] < LeaderWindow})
Ignores(j) ==
    Sticky /\ ((role[j] = "follower" /\ now - lastHeard[j] < ET) \/ LeaderSticky(j))

HandleRV(j, m) ==
    /\ m.type = "RV" /\ m.to = j
    /\ IF Ignores(j) \/ m.term < term[j]
       THEN /\ msgs' = msgs \ {m}
            /\ UNCHANGED <<term, role, votedFor, lastHeard>>
       ELSE LET newer == m.term > term[j]
                free == newer \/ votedFor[j] \in {Nil, m.from}
            IN /\ term' = [term EXCEPT ![j] = m.term]
               /\ role' = [role EXCEPT ![j] = IF newer THEN "follower" ELSE @]
               /\ votedFor' = [votedFor EXCEPT ![j] = IF free THEN m.from ELSE @]
               /\ lastHeard' = [lastHeard EXCEPT ![j] = IF free THEN now ELSE @]
               /\ msgs' = (msgs \ {m}) \cup
                          (IF free THEN {[type |-> "RVR", from |-> j, to |-> m.from, term |-> m.term, sent |-> now]} ELSE {})
    /\ UNCHANGED <<now, votes, leaseRecv, leaseTerm, ackSent>>

HandleRVR(i, m) ==
    /\ m.type = "RVR" /\ m.to = i
    /\ IF role[i] = "candidate" /\ m.term = term[i]
       THEN /\ votes' = [votes EXCEPT ![i] = @ \cup {m.from}]
            /\ IF Quorum(votes[i] \cup {m.from})
               THEN /\ role' = [role EXCEPT ![i] = "leader"]
                    /\ ackSent' = [ackSent EXCEPT ![i] = [t \in Server |-> Never]]
               ELSE UNCHANGED <<role, ackSent>>
       ELSE UNCHANGED <<votes, role, ackSent>>
    /\ msgs' = msgs \ {m}
    /\ UNCHANGED <<now, term, votedFor, lastHeard, leaseRecv, leaseTerm>>

SendAppend(i, j) ==
    /\ role[i] = "leader" /\ i # j
    /\ ~\E m \in msgs : m.type = "AE" /\ m.from = i /\ m.to = j /\ m.sent = now
    /\ msgs' = msgs \cup {[type |-> "AE", from |-> i, to |-> j, term |-> term[i], sent |-> now, lease |-> LeaseValid(i)]}
    /\ UNCHANGED <<now, term, role, votedFor, votes, lastHeard, leaseRecv, leaseTerm, ackSent>>

HandleAE(j, m) ==
    /\ m.type = "AE" /\ m.to = j
    /\ IF m.term < term[j]
       THEN /\ msgs' = msgs \ {m}
            /\ UNCHANGED <<term, role, votedFor, lastHeard, leaseRecv, leaseTerm>>
       ELSE /\ term' = [term EXCEPT ![j] = m.term]
            /\ role' = [role EXCEPT ![j] = "follower"]
            /\ votedFor' = [votedFor EXCEPT ![j] = IF m.term > term[j] THEN Nil ELSE @]
            /\ lastHeard' = [lastHeard EXCEPT ![j] = now]
            /\ leaseRecv' = [leaseRecv EXCEPT ![j] = IF m.lease THEN now ELSE @]
            /\ leaseTerm' = [leaseTerm EXCEPT ![j] = IF m.lease THEN m.term ELSE @]
            /\ msgs' = (msgs \ {m}) \cup {[type |-> "AER", from |-> j, to |-> m.from, term |-> m.term, sent |-> now, echo |-> m.sent]}
    /\ UNCHANGED <<now, votes, ackSent>>

HandleAER(i, m) ==
    /\ m.type = "AER" /\ m.to = i
    /\ IF role[i] = "leader" /\ m.term = term[i] /\ m.echo > ackSent[i][m.from]
       THEN ackSent' = [ackSent EXCEPT ![i][m.from] = m.echo]
       ELSE UNCHANGED ackSent
    /\ msgs' = msgs \ {m}
    /\ UNCHANGED <<now, term, role, votedFor, votes, lastHeard, leaseRecv, leaseTerm>>

Next ==
    \/ Tick
    \/ \E i \in Server : Timeout(i)
    \/ \E i, j \in Server : SendAppend(i, j)
    \/ \E i \in Server, m \in msgs : HandleRV(i, m) \/ HandleRVR(i, m) \/ HandleAE(i, m) \/ HandleAER(i, m)
    \/ \E m \in msgs : Drop(m)

Spec == Init /\ [][Next]_vars

ReadSafe ==
    \A s \in Server : CanRead(s) =>
        ~\E i \in Server : role[i] = "leader" /\ term[i] > ReadTerm(s)

MsgBound == Cardinality(msgs) <= 4
=============================================================================
