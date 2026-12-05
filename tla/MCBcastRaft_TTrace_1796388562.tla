---- MODULE MCBcastRaft_TTrace_1796388562 ----
EXTENDS Sequences, TLCExt, MCBcastRaft_TEConstants, MCBcastRaft, Toolbox, Naturals, TLC

_expression ==
    LET MCBcastRaft_TEExpression == INSTANCE MCBcastRaft_TEExpression
    IN MCBcastRaft_TEExpression!expression
----

_trace ==
    LET MCBcastRaft_TETrace == INSTANCE MCBcastRaft_TETrace
    IN MCBcastRaft_TETrace!trace
----

_inv ==
    ~(
        TLCGet("level") = Len(_TETrace)
        /\
        oacks = ((s1 :> {} @@ s2 :> {} @@ s3 :> {[type |-> "OA", from |-> s3, to |-> s3, idx |-> 1, eterm |-> 1, dterm |-> 3]}))
        /\
        msgs = ({[term |-> 3, type |-> "AER", from |-> s3, to |-> s1, match |-> 1]})
        /\
        votedFor = ((s1 :> s1 @@ s2 :> s2 @@ s3 :> s1))
        /\
        currentTerm = ((s1 :> 3 @@ s2 :> 2 @@ s3 :> 3))
        /\
        role = ((s1 :> "leader" @@ s2 :> "leader" @@ s3 :> "follower"))
        /\
        log = ((s1 :> <<[term |-> 1, val |-> v1, origin |-> s3]>> @@ s2 :> <<>> @@ s3 :> <<[term |-> 1, val |-> v1, origin |-> s3]>>))
        /\
        votesGranted = ((s1 :> {s1, s3} @@ s2 :> {s2, s3} @@ s3 :> {}))
        /\
        leaderCommitted = ({})
        /\
        matchIndex = ((s1 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0) @@ s2 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0) @@ s3 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0)))
        /\
        written = ({v1})
        /\
        acked = ({[idx |-> 1, entry |-> [term |-> 1, val |-> v1, origin |-> s3]]})
        /\
        commitIndex = ((s1 :> 0 @@ s2 :> 0 @@ s3 :> 1))
    )
----

_init ==
    /\ leaderCommitted = _TETrace[1].leaderCommitted
    /\ matchIndex = _TETrace[1].matchIndex
    /\ log = _TETrace[1].log
    /\ written = _TETrace[1].written
    /\ msgs = _TETrace[1].msgs
    /\ commitIndex = _TETrace[1].commitIndex
    /\ oacks = _TETrace[1].oacks
    /\ currentTerm = _TETrace[1].currentTerm
    /\ votesGranted = _TETrace[1].votesGranted
    /\ acked = _TETrace[1].acked
    /\ role = _TETrace[1].role
    /\ votedFor = _TETrace[1].votedFor
----

_next ==
    /\ \E i,j \in DOMAIN _TETrace:
        /\ \/ /\ j = i + 1
              /\ i = TLCGet("level")
        /\ leaderCommitted  = _TETrace[i].leaderCommitted
        /\ leaderCommitted' = _TETrace[j].leaderCommitted
        /\ matchIndex  = _TETrace[i].matchIndex
        /\ matchIndex' = _TETrace[j].matchIndex
        /\ log  = _TETrace[i].log
        /\ log' = _TETrace[j].log
        /\ written  = _TETrace[i].written
        /\ written' = _TETrace[j].written
        /\ msgs  = _TETrace[i].msgs
        /\ msgs' = _TETrace[j].msgs
        /\ commitIndex  = _TETrace[i].commitIndex
        /\ commitIndex' = _TETrace[j].commitIndex
        /\ oacks  = _TETrace[i].oacks
        /\ oacks' = _TETrace[j].oacks
        /\ currentTerm  = _TETrace[i].currentTerm
        /\ currentTerm' = _TETrace[j].currentTerm
        /\ votesGranted  = _TETrace[i].votesGranted
        /\ votesGranted' = _TETrace[j].votesGranted
        /\ acked  = _TETrace[i].acked
        /\ acked' = _TETrace[j].acked
        /\ role  = _TETrace[i].role
        /\ role' = _TETrace[j].role
        /\ votedFor  = _TETrace[i].votedFor
        /\ votedFor' = _TETrace[j].votedFor

\* Uncomment the ASSUME below to write the states of the error trace
\* to the given file in Json format. Note that you can pass any tuple
\* to `JsonSerialize`. For example, a sub-sequence of _TETrace.
    \* ASSUME
    \*     LET J == INSTANCE Json
    \*         IN J!JsonSerialize("MCBcastRaft_TTrace_1796388562.json", _TETrace)

=============================================================================

 Note that you can extract this module `MCBcastRaft_TEExpression`
  to a dedicated file to reuse `expression` (the module in the 
  dedicated `MCBcastRaft_TEExpression.tla` file takes precedence 
  over the module `MCBcastRaft_TEExpression` below).

---- MODULE MCBcastRaft_TEExpression ----
EXTENDS Sequences, TLCExt, MCBcastRaft_TEConstants, MCBcastRaft, Toolbox, Naturals, TLC

expression == 
    [
        \* To hide variables of the `MCBcastRaft` spec from the error trace,
        \* remove the variables below.  The trace will be written in the order
        \* of the fields of this record.
        leaderCommitted |-> leaderCommitted
        ,matchIndex |-> matchIndex
        ,log |-> log
        ,written |-> written
        ,msgs |-> msgs
        ,commitIndex |-> commitIndex
        ,oacks |-> oacks
        ,currentTerm |-> currentTerm
        ,votesGranted |-> votesGranted
        ,acked |-> acked
        ,role |-> role
        ,votedFor |-> votedFor
        
        \* Put additional constant-, state-, and action-level expressions here:
        \* ,_stateNumber |-> _TEPosition
        \* ,_leaderCommittedUnchanged |-> leaderCommitted = leaderCommitted'
        
        \* Format the `leaderCommitted` variable as Json value.
        \* ,_leaderCommittedJson |->
        \*     LET J == INSTANCE Json
        \*     IN J!ToJson(leaderCommitted)
        
        \* Lastly, you may build expressions over arbitrary sets of states by
        \* leveraging the _TETrace operator.  For example, this is how to
        \* count the number of times a spec variable changed up to the current
        \* state in the trace.
        \* ,_leaderCommittedModCount |->
        \*     LET F[s \in DOMAIN _TETrace] ==
        \*         IF s = 1 THEN 0
        \*         ELSE IF _TETrace[s].leaderCommitted # _TETrace[s-1].leaderCommitted
        \*             THEN 1 + F[s-1] ELSE F[s-1]
        \*     IN F[_TEPosition - 1]
    ]

=============================================================================



Parsing and semantic processing can take forever if the trace below is long.
 In this case, it is advised to uncomment the module below to deserialize the
 trace from a generated binary file.

\*
\*---- MODULE MCBcastRaft_TETrace ----
\*EXTENDS IOUtils, MCBcastRaft_TEConstants, MCBcastRaft, TLC
\*
\*trace == IODeserialize("MCBcastRaft_TTrace_1796388562.bin", TRUE)
\*
\*=============================================================================
\*

---- MODULE MCBcastRaft_TETrace ----
EXTENDS MCBcastRaft_TEConstants, MCBcastRaft, TLC

trace == 
    <<
    ([oacks |-> (s1 :> {} @@ s2 :> {} @@ s3 :> {}),msgs |-> {},votedFor |-> (s1 :> Nil @@ s2 :> Nil @@ s3 :> Nil),currentTerm |-> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0),role |-> (s1 :> "follower" @@ s2 :> "follower" @@ s3 :> "follower"),log |-> (s1 :> <<>> @@ s2 :> <<>> @@ s3 :> <<>>),votesGranted |-> (s1 :> {} @@ s2 :> {} @@ s3 :> {}),leaderCommitted |-> {},matchIndex |-> (s1 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0) @@ s2 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0) @@ s3 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0)),written |-> {},acked |-> {},commitIndex |-> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0)]),
    ([oacks |-> (s1 :> {} @@ s2 :> {} @@ s3 :> {}),msgs |-> {[term |-> 1, type |-> "RV", from |-> s1, to |-> s2, lastIdx |-> 0, lastTerm |-> 0], [term |-> 1, type |-> "RV", from |-> s1, to |-> s3, lastIdx |-> 0, lastTerm |-> 0]},votedFor |-> (s1 :> s1 @@ s2 :> Nil @@ s3 :> Nil),currentTerm |-> (s1 :> 1 @@ s2 :> 0 @@ s3 :> 0),role |-> (s1 :> "candidate" @@ s2 :> "follower" @@ s3 :> "follower"),log |-> (s1 :> <<>> @@ s2 :> <<>> @@ s3 :> <<>>),votesGranted |-> (s1 :> {s1} @@ s2 :> {} @@ s3 :> {}),leaderCommitted |-> {},matchIndex |-> (s1 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0) @@ s2 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0) @@ s3 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0)),written |-> {},acked |-> {},commitIndex |-> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0)]),
    ([oacks |-> (s1 :> {} @@ s2 :> {} @@ s3 :> {}),msgs |-> {[term |-> 1, type |-> "RV", from |-> s1, to |-> s2, lastIdx |-> 0, lastTerm |-> 0], [term |-> 1, type |-> "RV", from |-> s1, to |-> s3, lastIdx |-> 0, lastTerm |-> 0]},votedFor |-> (s1 :> s1 @@ s2 :> Nil @@ s3 :> Nil),currentTerm |-> (s1 :> 1 @@ s2 :> 1 @@ s3 :> 0),role |-> (s1 :> "candidate" @@ s2 :> "follower" @@ s3 :> "follower"),log |-> (s1 :> <<>> @@ s2 :> <<>> @@ s3 :> <<>>),votesGranted |-> (s1 :> {s1} @@ s2 :> {} @@ s3 :> {}),leaderCommitted |-> {},matchIndex |-> (s1 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0) @@ s2 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0) @@ s3 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0)),written |-> {},acked |-> {},commitIndex |-> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0)]),
    ([oacks |-> (s1 :> {} @@ s2 :> {} @@ s3 :> {}),msgs |-> {[term |-> 1, type |-> "RVR", from |-> s2, to |-> s1, granted |-> TRUE], [term |-> 1, type |-> "RV", from |-> s1, to |-> s3, lastIdx |-> 0, lastTerm |-> 0]},votedFor |-> (s1 :> s1 @@ s2 :> s1 @@ s3 :> Nil),currentTerm |-> (s1 :> 1 @@ s2 :> 1 @@ s3 :> 0),role |-> (s1 :> "candidate" @@ s2 :> "follower" @@ s3 :> "follower"),log |-> (s1 :> <<>> @@ s2 :> <<>> @@ s3 :> <<>>),votesGranted |-> (s1 :> {s1} @@ s2 :> {} @@ s3 :> {}),leaderCommitted |-> {},matchIndex |-> (s1 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0) @@ s2 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0) @@ s3 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0)),written |-> {},acked |-> {},commitIndex |-> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0)]),
    ([oacks |-> (s1 :> {} @@ s2 :> {} @@ s3 :> {}),msgs |-> {[term |-> 1, type |-> "RV", from |-> s1, to |-> s3, lastIdx |-> 0, lastTerm |-> 0]},votedFor |-> (s1 :> s1 @@ s2 :> s1 @@ s3 :> Nil),currentTerm |-> (s1 :> 1 @@ s2 :> 1 @@ s3 :> 0),role |-> (s1 :> "candidate" @@ s2 :> "follower" @@ s3 :> "follower"),log |-> (s1 :> <<>> @@ s2 :> <<>> @@ s3 :> <<>>),votesGranted |-> (s1 :> {s1, s2} @@ s2 :> {} @@ s3 :> {}),leaderCommitted |-> {},matchIndex |-> (s1 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0) @@ s2 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0) @@ s3 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0)),written |-> {},acked |-> {},commitIndex |-> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0)]),
    ([oacks |-> (s1 :> {} @@ s2 :> {} @@ s3 :> {}),msgs |-> {[term |-> 1, type |-> "RV", from |-> s1, to |-> s3, lastIdx |-> 0, lastTerm |-> 0]},votedFor |-> (s1 :> s1 @@ s2 :> s1 @@ s3 :> Nil),currentTerm |-> (s1 :> 1 @@ s2 :> 1 @@ s3 :> 0),role |-> (s1 :> "leader" @@ s2 :> "follower" @@ s3 :> "follower"),log |-> (s1 :> <<>> @@ s2 :> <<>> @@ s3 :> <<>>),votesGranted |-> (s1 :> {s1, s2} @@ s2 :> {} @@ s3 :> {}),leaderCommitted |-> {},matchIndex |-> (s1 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0) @@ s2 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0) @@ s3 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0)),written |-> {},acked |-> {},commitIndex |-> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0)]),
    ([oacks |-> (s1 :> {} @@ s2 :> {} @@ s3 :> {}),msgs |-> {},votedFor |-> (s1 :> s1 @@ s2 :> s1 @@ s3 :> Nil),currentTerm |-> (s1 :> 1 @@ s2 :> 1 @@ s3 :> 0),role |-> (s1 :> "leader" @@ s2 :> "follower" @@ s3 :> "follower"),log |-> (s1 :> <<>> @@ s2 :> <<>> @@ s3 :> <<>>),votesGranted |-> (s1 :> {s1, s2} @@ s2 :> {} @@ s3 :> {}),leaderCommitted |-> {},matchIndex |-> (s1 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0) @@ s2 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0) @@ s3 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0)),written |-> {},acked |-> {},commitIndex |-> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0)]),
    ([oacks |-> (s1 :> {} @@ s2 :> {} @@ s3 :> {}),msgs |-> {[term |-> 2, type |-> "RV", from |-> s2, to |-> s1, lastIdx |-> 0, lastTerm |-> 0], [term |-> 2, type |-> "RV", from |-> s2, to |-> s3, lastIdx |-> 0, lastTerm |-> 0]},votedFor |-> (s1 :> s1 @@ s2 :> s2 @@ s3 :> Nil),currentTerm |-> (s1 :> 1 @@ s2 :> 2 @@ s3 :> 0),role |-> (s1 :> "leader" @@ s2 :> "candidate" @@ s3 :> "follower"),log |-> (s1 :> <<>> @@ s2 :> <<>> @@ s3 :> <<>>),votesGranted |-> (s1 :> {s1, s2} @@ s2 :> {s2} @@ s3 :> {}),leaderCommitted |-> {},matchIndex |-> (s1 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0) @@ s2 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0) @@ s3 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0)),written |-> {},acked |-> {},commitIndex |-> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0)]),
    ([oacks |-> (s1 :> {} @@ s2 :> {} @@ s3 :> {}),msgs |-> {[term |-> 2, type |-> "RV", from |-> s2, to |-> s1, lastIdx |-> 0, lastTerm |-> 0], [term |-> 2, type |-> "RV", from |-> s2, to |-> s3, lastIdx |-> 0, lastTerm |-> 0]},votedFor |-> (s1 :> s1 @@ s2 :> s2 @@ s3 :> Nil),currentTerm |-> (s1 :> 1 @@ s2 :> 2 @@ s3 :> 2),role |-> (s1 :> "leader" @@ s2 :> "candidate" @@ s3 :> "follower"),log |-> (s1 :> <<>> @@ s2 :> <<>> @@ s3 :> <<>>),votesGranted |-> (s1 :> {s1, s2} @@ s2 :> {s2} @@ s3 :> {}),leaderCommitted |-> {},matchIndex |-> (s1 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0) @@ s2 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0) @@ s3 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0)),written |-> {},acked |-> {},commitIndex |-> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0)]),
    ([oacks |-> (s1 :> {} @@ s2 :> {} @@ s3 :> {}),msgs |-> {[term |-> 2, type |-> "RVR", from |-> s3, to |-> s2, granted |-> TRUE], [term |-> 2, type |-> "RV", from |-> s2, to |-> s1, lastIdx |-> 0, lastTerm |-> 0]},votedFor |-> (s1 :> s1 @@ s2 :> s2 @@ s3 :> s2),currentTerm |-> (s1 :> 1 @@ s2 :> 2 @@ s3 :> 2),role |-> (s1 :> "leader" @@ s2 :> "candidate" @@ s3 :> "follower"),log |-> (s1 :> <<>> @@ s2 :> <<>> @@ s3 :> <<>>),votesGranted |-> (s1 :> {s1, s2} @@ s2 :> {s2} @@ s3 :> {}),leaderCommitted |-> {},matchIndex |-> (s1 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0) @@ s2 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0) @@ s3 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0)),written |-> {},acked |-> {},commitIndex |-> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0)]),
    ([oacks |-> (s1 :> {} @@ s2 :> {} @@ s3 :> {}),msgs |-> {[term |-> 2, type |-> "RV", from |-> s2, to |-> s1, lastIdx |-> 0, lastTerm |-> 0]},votedFor |-> (s1 :> s1 @@ s2 :> s2 @@ s3 :> s2),currentTerm |-> (s1 :> 1 @@ s2 :> 2 @@ s3 :> 2),role |-> (s1 :> "leader" @@ s2 :> "candidate" @@ s3 :> "follower"),log |-> (s1 :> <<>> @@ s2 :> <<>> @@ s3 :> <<>>),votesGranted |-> (s1 :> {s1, s2} @@ s2 :> {s2, s3} @@ s3 :> {}),leaderCommitted |-> {},matchIndex |-> (s1 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0) @@ s2 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0) @@ s3 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0)),written |-> {},acked |-> {},commitIndex |-> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0)]),
    ([oacks |-> (s1 :> {} @@ s2 :> {} @@ s3 :> {}),msgs |-> {[term |-> 2, type |-> "RV", from |-> s2, to |-> s1, lastIdx |-> 0, lastTerm |-> 0]},votedFor |-> (s1 :> s1 @@ s2 :> s2 @@ s3 :> s2),currentTerm |-> (s1 :> 1 @@ s2 :> 2 @@ s3 :> 2),role |-> (s1 :> "leader" @@ s2 :> "leader" @@ s3 :> "follower"),log |-> (s1 :> <<>> @@ s2 :> <<>> @@ s3 :> <<>>),votesGranted |-> (s1 :> {s1, s2} @@ s2 :> {s2, s3} @@ s3 :> {}),leaderCommitted |-> {},matchIndex |-> (s1 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0) @@ s2 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0) @@ s3 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0)),written |-> {},acked |-> {},commitIndex |-> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0)]),
    ([oacks |-> (s1 :> {} @@ s2 :> {} @@ s3 :> {}),msgs |-> {[type |-> "BC", from |-> s3, val |-> v1], [term |-> 2, type |-> "RV", from |-> s2, to |-> s1, lastIdx |-> 0, lastTerm |-> 0]},votedFor |-> (s1 :> s1 @@ s2 :> s2 @@ s3 :> s2),currentTerm |-> (s1 :> 1 @@ s2 :> 2 @@ s3 :> 2),role |-> (s1 :> "leader" @@ s2 :> "leader" @@ s3 :> "follower"),log |-> (s1 :> <<>> @@ s2 :> <<>> @@ s3 :> <<>>),votesGranted |-> (s1 :> {s1, s2} @@ s2 :> {s2, s3} @@ s3 :> {}),leaderCommitted |-> {},matchIndex |-> (s1 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0) @@ s2 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0) @@ s3 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0)),written |-> {v1},acked |-> {},commitIndex |-> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0)]),
    ([oacks |-> (s1 :> {} @@ s2 :> {} @@ s3 :> {}),msgs |-> {[term |-> 2, type |-> "RV", from |-> s2, to |-> s1, lastIdx |-> 0, lastTerm |-> 0]},votedFor |-> (s1 :> s1 @@ s2 :> s2 @@ s3 :> s2),currentTerm |-> (s1 :> 1 @@ s2 :> 2 @@ s3 :> 2),role |-> (s1 :> "leader" @@ s2 :> "leader" @@ s3 :> "follower"),log |-> (s1 :> <<[term |-> 1, val |-> v1, origin |-> s3]>> @@ s2 :> <<>> @@ s3 :> <<>>),votesGranted |-> (s1 :> {s1, s2} @@ s2 :> {s2, s3} @@ s3 :> {}),leaderCommitted |-> {},matchIndex |-> (s1 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0) @@ s2 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0) @@ s3 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0)),written |-> {v1},acked |-> {},commitIndex |-> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0)]),
    ([oacks |-> (s1 :> {} @@ s2 :> {} @@ s3 :> {}),msgs |-> {[term |-> 2, type |-> "RV", from |-> s2, to |-> s1, lastIdx |-> 0, lastTerm |-> 0]},votedFor |-> (s1 :> Nil @@ s2 :> s2 @@ s3 :> s2),currentTerm |-> (s1 :> 2 @@ s2 :> 2 @@ s3 :> 2),role |-> (s1 :> "follower" @@ s2 :> "leader" @@ s3 :> "follower"),log |-> (s1 :> <<[term |-> 1, val |-> v1, origin |-> s3]>> @@ s2 :> <<>> @@ s3 :> <<>>),votesGranted |-> (s1 :> {s1, s2} @@ s2 :> {s2, s3} @@ s3 :> {}),leaderCommitted |-> {},matchIndex |-> (s1 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0) @@ s2 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0) @@ s3 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0)),written |-> {v1},acked |-> {},commitIndex |-> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0)]),
    ([oacks |-> (s1 :> {} @@ s2 :> {} @@ s3 :> {}),msgs |-> {},votedFor |-> (s1 :> Nil @@ s2 :> s2 @@ s3 :> s2),currentTerm |-> (s1 :> 2 @@ s2 :> 2 @@ s3 :> 2),role |-> (s1 :> "follower" @@ s2 :> "leader" @@ s3 :> "follower"),log |-> (s1 :> <<[term |-> 1, val |-> v1, origin |-> s3]>> @@ s2 :> <<>> @@ s3 :> <<>>),votesGranted |-> (s1 :> {s1, s2} @@ s2 :> {s2, s3} @@ s3 :> {}),leaderCommitted |-> {},matchIndex |-> (s1 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0) @@ s2 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0) @@ s3 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0)),written |-> {v1},acked |-> {},commitIndex |-> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0)]),
    ([oacks |-> (s1 :> {} @@ s2 :> {} @@ s3 :> {}),msgs |-> {[term |-> 3, type |-> "RV", from |-> s1, to |-> s2, lastIdx |-> 1, lastTerm |-> 1], [term |-> 3, type |-> "RV", from |-> s1, to |-> s3, lastIdx |-> 1, lastTerm |-> 1]},votedFor |-> (s1 :> s1 @@ s2 :> s2 @@ s3 :> s2),currentTerm |-> (s1 :> 3 @@ s2 :> 2 @@ s3 :> 2),role |-> (s1 :> "candidate" @@ s2 :> "leader" @@ s3 :> "follower"),log |-> (s1 :> <<[term |-> 1, val |-> v1, origin |-> s3]>> @@ s2 :> <<>> @@ s3 :> <<>>),votesGranted |-> (s1 :> {s1} @@ s2 :> {s2, s3} @@ s3 :> {}),leaderCommitted |-> {},matchIndex |-> (s1 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0) @@ s2 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0) @@ s3 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0)),written |-> {v1},acked |-> {},commitIndex |-> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0)]),
    ([oacks |-> (s1 :> {} @@ s2 :> {} @@ s3 :> {}),msgs |-> {[term |-> 3, type |-> "RV", from |-> s1, to |-> s2, lastIdx |-> 1, lastTerm |-> 1], [term |-> 3, type |-> "RV", from |-> s1, to |-> s3, lastIdx |-> 1, lastTerm |-> 1]},votedFor |-> (s1 :> s1 @@ s2 :> s2 @@ s3 :> Nil),currentTerm |-> (s1 :> 3 @@ s2 :> 2 @@ s3 :> 3),role |-> (s1 :> "candidate" @@ s2 :> "leader" @@ s3 :> "follower"),log |-> (s1 :> <<[term |-> 1, val |-> v1, origin |-> s3]>> @@ s2 :> <<>> @@ s3 :> <<>>),votesGranted |-> (s1 :> {s1} @@ s2 :> {s2, s3} @@ s3 :> {}),leaderCommitted |-> {},matchIndex |-> (s1 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0) @@ s2 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0) @@ s3 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0)),written |-> {v1},acked |-> {},commitIndex |-> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0)]),
    ([oacks |-> (s1 :> {} @@ s2 :> {} @@ s3 :> {}),msgs |-> {[term |-> 3, type |-> "RVR", from |-> s3, to |-> s1, granted |-> TRUE], [term |-> 3, type |-> "RV", from |-> s1, to |-> s2, lastIdx |-> 1, lastTerm |-> 1]},votedFor |-> (s1 :> s1 @@ s2 :> s2 @@ s3 :> s1),currentTerm |-> (s1 :> 3 @@ s2 :> 2 @@ s3 :> 3),role |-> (s1 :> "candidate" @@ s2 :> "leader" @@ s3 :> "follower"),log |-> (s1 :> <<[term |-> 1, val |-> v1, origin |-> s3]>> @@ s2 :> <<>> @@ s3 :> <<>>),votesGranted |-> (s1 :> {s1} @@ s2 :> {s2, s3} @@ s3 :> {}),leaderCommitted |-> {},matchIndex |-> (s1 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0) @@ s2 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0) @@ s3 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0)),written |-> {v1},acked |-> {},commitIndex |-> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0)]),
    ([oacks |-> (s1 :> {} @@ s2 :> {} @@ s3 :> {}),msgs |-> {[term |-> 3, type |-> "RV", from |-> s1, to |-> s2, lastIdx |-> 1, lastTerm |-> 1]},votedFor |-> (s1 :> s1 @@ s2 :> s2 @@ s3 :> s1),currentTerm |-> (s1 :> 3 @@ s2 :> 2 @@ s3 :> 3),role |-> (s1 :> "candidate" @@ s2 :> "leader" @@ s3 :> "follower"),log |-> (s1 :> <<[term |-> 1, val |-> v1, origin |-> s3]>> @@ s2 :> <<>> @@ s3 :> <<>>),votesGranted |-> (s1 :> {s1, s3} @@ s2 :> {s2, s3} @@ s3 :> {}),leaderCommitted |-> {},matchIndex |-> (s1 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0) @@ s2 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0) @@ s3 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0)),written |-> {v1},acked |-> {},commitIndex |-> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0)]),
    ([oacks |-> (s1 :> {} @@ s2 :> {} @@ s3 :> {}),msgs |-> {[term |-> 3, type |-> "RV", from |-> s1, to |-> s2, lastIdx |-> 1, lastTerm |-> 1]},votedFor |-> (s1 :> s1 @@ s2 :> s2 @@ s3 :> s1),currentTerm |-> (s1 :> 3 @@ s2 :> 2 @@ s3 :> 3),role |-> (s1 :> "leader" @@ s2 :> "leader" @@ s3 :> "follower"),log |-> (s1 :> <<[term |-> 1, val |-> v1, origin |-> s3]>> @@ s2 :> <<>> @@ s3 :> <<>>),votesGranted |-> (s1 :> {s1, s3} @@ s2 :> {s2, s3} @@ s3 :> {}),leaderCommitted |-> {},matchIndex |-> (s1 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0) @@ s2 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0) @@ s3 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0)),written |-> {v1},acked |-> {},commitIndex |-> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0)]),
    ([oacks |-> (s1 :> {} @@ s2 :> {} @@ s3 :> {}),msgs |-> {},votedFor |-> (s1 :> s1 @@ s2 :> s2 @@ s3 :> s1),currentTerm |-> (s1 :> 3 @@ s2 :> 2 @@ s3 :> 3),role |-> (s1 :> "leader" @@ s2 :> "leader" @@ s3 :> "follower"),log |-> (s1 :> <<[term |-> 1, val |-> v1, origin |-> s3]>> @@ s2 :> <<>> @@ s3 :> <<>>),votesGranted |-> (s1 :> {s1, s3} @@ s2 :> {s2, s3} @@ s3 :> {}),leaderCommitted |-> {},matchIndex |-> (s1 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0) @@ s2 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0) @@ s3 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0)),written |-> {v1},acked |-> {},commitIndex |-> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0)]),
    ([oacks |-> (s1 :> {} @@ s2 :> {} @@ s3 :> {}),msgs |-> {[term |-> 3, type |-> "AE", from |-> s1, to |-> s3, ents |-> <<[term |-> 1, val |-> v1, origin |-> s3]>>, prevIdx |-> 0, prevTerm |-> 0, commit |-> 0]},votedFor |-> (s1 :> s1 @@ s2 :> s2 @@ s3 :> s1),currentTerm |-> (s1 :> 3 @@ s2 :> 2 @@ s3 :> 3),role |-> (s1 :> "leader" @@ s2 :> "leader" @@ s3 :> "follower"),log |-> (s1 :> <<[term |-> 1, val |-> v1, origin |-> s3]>> @@ s2 :> <<>> @@ s3 :> <<>>),votesGranted |-> (s1 :> {s1, s3} @@ s2 :> {s2, s3} @@ s3 :> {}),leaderCommitted |-> {},matchIndex |-> (s1 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0) @@ s2 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0) @@ s3 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0)),written |-> {v1},acked |-> {},commitIndex |-> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0)]),
    ([oacks |-> (s1 :> {} @@ s2 :> {} @@ s3 :> {}),msgs |-> {[term |-> 3, type |-> "AER", from |-> s3, to |-> s1, match |-> 1], [type |-> "OA", from |-> s3, to |-> s3, idx |-> 1, eterm |-> 1, dterm |-> 3]},votedFor |-> (s1 :> s1 @@ s2 :> s2 @@ s3 :> s1),currentTerm |-> (s1 :> 3 @@ s2 :> 2 @@ s3 :> 3),role |-> (s1 :> "leader" @@ s2 :> "leader" @@ s3 :> "follower"),log |-> (s1 :> <<[term |-> 1, val |-> v1, origin |-> s3]>> @@ s2 :> <<>> @@ s3 :> <<[term |-> 1, val |-> v1, origin |-> s3]>>),votesGranted |-> (s1 :> {s1, s3} @@ s2 :> {s2, s3} @@ s3 :> {}),leaderCommitted |-> {},matchIndex |-> (s1 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0) @@ s2 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0) @@ s3 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0)),written |-> {v1},acked |-> {},commitIndex |-> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0)]),
    ([oacks |-> (s1 :> {} @@ s2 :> {} @@ s3 :> {[type |-> "OA", from |-> s3, to |-> s3, idx |-> 1, eterm |-> 1, dterm |-> 3]}),msgs |-> {[term |-> 3, type |-> "AER", from |-> s3, to |-> s1, match |-> 1]},votedFor |-> (s1 :> s1 @@ s2 :> s2 @@ s3 :> s1),currentTerm |-> (s1 :> 3 @@ s2 :> 2 @@ s3 :> 3),role |-> (s1 :> "leader" @@ s2 :> "leader" @@ s3 :> "follower"),log |-> (s1 :> <<[term |-> 1, val |-> v1, origin |-> s3]>> @@ s2 :> <<>> @@ s3 :> <<[term |-> 1, val |-> v1, origin |-> s3]>>),votesGranted |-> (s1 :> {s1, s3} @@ s2 :> {s2, s3} @@ s3 :> {}),leaderCommitted |-> {},matchIndex |-> (s1 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0) @@ s2 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0) @@ s3 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0)),written |-> {v1},acked |-> {},commitIndex |-> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0)]),
    ([oacks |-> (s1 :> {} @@ s2 :> {} @@ s3 :> {[type |-> "OA", from |-> s3, to |-> s3, idx |-> 1, eterm |-> 1, dterm |-> 3]}),msgs |-> {[term |-> 3, type |-> "AER", from |-> s3, to |-> s1, match |-> 1]},votedFor |-> (s1 :> s1 @@ s2 :> s2 @@ s3 :> s1),currentTerm |-> (s1 :> 3 @@ s2 :> 2 @@ s3 :> 3),role |-> (s1 :> "leader" @@ s2 :> "leader" @@ s3 :> "follower"),log |-> (s1 :> <<[term |-> 1, val |-> v1, origin |-> s3]>> @@ s2 :> <<>> @@ s3 :> <<[term |-> 1, val |-> v1, origin |-> s3]>>),votesGranted |-> (s1 :> {s1, s3} @@ s2 :> {s2, s3} @@ s3 :> {}),leaderCommitted |-> {},matchIndex |-> (s1 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0) @@ s2 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0) @@ s3 :> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0)),written |-> {v1},acked |-> {[idx |-> 1, entry |-> [term |-> 1, val |-> v1, origin |-> s3]]},commitIndex |-> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 1)])
    >>
----


=============================================================================

---- MODULE MCBcastRaft_TEConstants ----
EXTENDS MCBcastRaft

CONSTANTS s1, s2, s3, v1, v2

=============================================================================

---- CONFIG MCBcastRaft_TTrace_1796388562 ----
CONSTANTS
    Server = { s1 , s2 , s3 }
    Value = { v1 , v2 }
    Nil = Nil
    MaxTerm = 4
    MaxLogLen = 1
    MaxMsgs = 2
    CheckDeliveredTerm = FALSE
    v2 = v2
    s1 = s1
    s3 = s3
    v1 = v1
    Nil = Nil
    s2 = s2

INVARIANT
    _inv

CHECK_DEADLOCK
    \* CHECK_DEADLOCK off because of PROPERTY or INVARIANT above.
    FALSE

INIT
    _init

NEXT
    _next

CONSTANT
    _TETrace <- _trace

ALIAS
    _expression
=============================================================================
\* Generated on Fri Dec 04 12:51:09 WET 2026