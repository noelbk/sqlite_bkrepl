---- MODULE MCLease_TTrace_1796375041 ----
EXTENDS Sequences, TLCExt, MCLease_TEConstants, MCLease, Toolbox, Naturals, TLC

_expression ==
    LET MCLease_TEExpression == INSTANCE MCLease_TEExpression
    IN MCLease_TEExpression!expression
----

_trace ==
    LET MCLease_TETrace == INSTANCE MCLease_TETrace
    IN MCLease_TETrace!trace
----

_inv ==
    ~(
        TLCGet("level") = Len(_TETrace)
        /\
        leaseTerm = ((s1 :> 0 @@ s2 :> 0 @@ s3 :> 1))
        /\
        msgs = ({[term |-> 2, sent |-> 10, type |-> "RV", from |-> s2, to |-> s3], [term |-> 1, sent |-> 10, type |-> "AER", from |-> s3, to |-> s1, echo |-> 9]})
        /\
        votedFor = ((s1 :> s2 @@ s2 :> s2 @@ s3 :> Nil))
        /\
        role = ((s1 :> "follower" @@ s2 :> "leader" @@ s3 :> "follower"))
        /\
        leaseRecv = ((s1 :> -1000 @@ s2 :> -1000 @@ s3 :> 10))
        /\
        lastHeard = ((s1 :> 10 @@ s2 :> 10 @@ s3 :> 10))
        /\
        ackSent = ((s1 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> 8) @@ s2 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000) @@ s3 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000)))
        /\
        now = (10)
        /\
        term = ((s1 :> 2 @@ s2 :> 2 @@ s3 :> 1))
        /\
        votes = ((s1 :> {s1, s2} @@ s2 :> {s1, s2} @@ s3 :> {}))
    )
----

_init ==
    /\ msgs = _TETrace[1].msgs
    /\ now = _TETrace[1].now
    /\ term = _TETrace[1].term
    /\ leaseRecv = _TETrace[1].leaseRecv
    /\ lastHeard = _TETrace[1].lastHeard
    /\ ackSent = _TETrace[1].ackSent
    /\ role = _TETrace[1].role
    /\ leaseTerm = _TETrace[1].leaseTerm
    /\ votedFor = _TETrace[1].votedFor
    /\ votes = _TETrace[1].votes
----

_next ==
    /\ \E i,j \in DOMAIN _TETrace:
        /\ \/ /\ j = i + 1
              /\ i = TLCGet("level")
        /\ msgs  = _TETrace[i].msgs
        /\ msgs' = _TETrace[j].msgs
        /\ now  = _TETrace[i].now
        /\ now' = _TETrace[j].now
        /\ term  = _TETrace[i].term
        /\ term' = _TETrace[j].term
        /\ leaseRecv  = _TETrace[i].leaseRecv
        /\ leaseRecv' = _TETrace[j].leaseRecv
        /\ lastHeard  = _TETrace[i].lastHeard
        /\ lastHeard' = _TETrace[j].lastHeard
        /\ ackSent  = _TETrace[i].ackSent
        /\ ackSent' = _TETrace[j].ackSent
        /\ role  = _TETrace[i].role
        /\ role' = _TETrace[j].role
        /\ leaseTerm  = _TETrace[i].leaseTerm
        /\ leaseTerm' = _TETrace[j].leaseTerm
        /\ votedFor  = _TETrace[i].votedFor
        /\ votedFor' = _TETrace[j].votedFor
        /\ votes  = _TETrace[i].votes
        /\ votes' = _TETrace[j].votes

\* Uncomment the ASSUME below to write the states of the error trace
\* to the given file in Json format. Note that you can pass any tuple
\* to `JsonSerialize`. For example, a sub-sequence of _TETrace.
    \* ASSUME
    \*     LET J == INSTANCE Json
    \*         IN J!JsonSerialize("MCLease_TTrace_1796375041.json", _TETrace)

=============================================================================

 Note that you can extract this module `MCLease_TEExpression`
  to a dedicated file to reuse `expression` (the module in the 
  dedicated `MCLease_TEExpression.tla` file takes precedence 
  over the module `MCLease_TEExpression` below).

---- MODULE MCLease_TEExpression ----
EXTENDS Sequences, TLCExt, MCLease_TEConstants, MCLease, Toolbox, Naturals, TLC

expression == 
    [
        \* To hide variables of the `MCLease` spec from the error trace,
        \* remove the variables below.  The trace will be written in the order
        \* of the fields of this record.
        msgs |-> msgs
        ,now |-> now
        ,term |-> term
        ,leaseRecv |-> leaseRecv
        ,lastHeard |-> lastHeard
        ,ackSent |-> ackSent
        ,role |-> role
        ,leaseTerm |-> leaseTerm
        ,votedFor |-> votedFor
        ,votes |-> votes
        
        \* Put additional constant-, state-, and action-level expressions here:
        \* ,_stateNumber |-> _TEPosition
        \* ,_msgsUnchanged |-> msgs = msgs'
        
        \* Format the `msgs` variable as Json value.
        \* ,_msgsJson |->
        \*     LET J == INSTANCE Json
        \*     IN J!ToJson(msgs)
        
        \* Lastly, you may build expressions over arbitrary sets of states by
        \* leveraging the _TETrace operator.  For example, this is how to
        \* count the number of times a spec variable changed up to the current
        \* state in the trace.
        \* ,_msgsModCount |->
        \*     LET F[s \in DOMAIN _TETrace] ==
        \*         IF s = 1 THEN 0
        \*         ELSE IF _TETrace[s].msgs # _TETrace[s-1].msgs
        \*             THEN 1 + F[s-1] ELSE F[s-1]
        \*     IN F[_TEPosition - 1]
    ]

=============================================================================



Parsing and semantic processing can take forever if the trace below is long.
 In this case, it is advised to uncomment the module below to deserialize the
 trace from a generated binary file.

\*
\*---- MODULE MCLease_TETrace ----
\*EXTENDS IOUtils, MCLease_TEConstants, MCLease, TLC
\*
\*trace == IODeserialize("MCLease_TTrace_1796375041.bin", TRUE)
\*
\*=============================================================================
\*

---- MODULE MCLease_TETrace ----
EXTENDS MCLease_TEConstants, MCLease, TLC

trace == 
    <<
    ([leaseTerm |-> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0),msgs |-> {},votedFor |-> (s1 :> Nil @@ s2 :> Nil @@ s3 :> Nil),role |-> (s1 :> "follower" @@ s2 :> "follower" @@ s3 :> "follower"),leaseRecv |-> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000),lastHeard |-> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0),ackSent |-> (s1 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000) @@ s2 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000) @@ s3 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000)),now |-> 0,term |-> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0),votes |-> (s1 :> {} @@ s2 :> {} @@ s3 :> {})]),
    ([leaseTerm |-> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0),msgs |-> {},votedFor |-> (s1 :> Nil @@ s2 :> Nil @@ s3 :> Nil),role |-> (s1 :> "follower" @@ s2 :> "follower" @@ s3 :> "follower"),leaseRecv |-> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000),lastHeard |-> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0),ackSent |-> (s1 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000) @@ s2 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000) @@ s3 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000)),now |-> 1,term |-> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0),votes |-> (s1 :> {} @@ s2 :> {} @@ s3 :> {})]),
    ([leaseTerm |-> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0),msgs |-> {},votedFor |-> (s1 :> Nil @@ s2 :> Nil @@ s3 :> Nil),role |-> (s1 :> "follower" @@ s2 :> "follower" @@ s3 :> "follower"),leaseRecv |-> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000),lastHeard |-> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0),ackSent |-> (s1 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000) @@ s2 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000) @@ s3 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000)),now |-> 2,term |-> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0),votes |-> (s1 :> {} @@ s2 :> {} @@ s3 :> {})]),
    ([leaseTerm |-> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0),msgs |-> {},votedFor |-> (s1 :> Nil @@ s2 :> Nil @@ s3 :> Nil),role |-> (s1 :> "follower" @@ s2 :> "follower" @@ s3 :> "follower"),leaseRecv |-> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000),lastHeard |-> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0),ackSent |-> (s1 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000) @@ s2 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000) @@ s3 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000)),now |-> 3,term |-> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0),votes |-> (s1 :> {} @@ s2 :> {} @@ s3 :> {})]),
    ([leaseTerm |-> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0),msgs |-> {},votedFor |-> (s1 :> Nil @@ s2 :> Nil @@ s3 :> Nil),role |-> (s1 :> "follower" @@ s2 :> "follower" @@ s3 :> "follower"),leaseRecv |-> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000),lastHeard |-> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0),ackSent |-> (s1 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000) @@ s2 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000) @@ s3 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000)),now |-> 4,term |-> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0),votes |-> (s1 :> {} @@ s2 :> {} @@ s3 :> {})]),
    ([leaseTerm |-> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0),msgs |-> {},votedFor |-> (s1 :> Nil @@ s2 :> Nil @@ s3 :> Nil),role |-> (s1 :> "follower" @@ s2 :> "follower" @@ s3 :> "follower"),leaseRecv |-> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000),lastHeard |-> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0),ackSent |-> (s1 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000) @@ s2 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000) @@ s3 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000)),now |-> 5,term |-> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0),votes |-> (s1 :> {} @@ s2 :> {} @@ s3 :> {})]),
    ([leaseTerm |-> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0),msgs |-> {[term |-> 1, sent |-> 5, type |-> "RV", from |-> s1, to |-> s2], [term |-> 1, sent |-> 5, type |-> "RV", from |-> s1, to |-> s3]},votedFor |-> (s1 :> s1 @@ s2 :> Nil @@ s3 :> Nil),role |-> (s1 :> "candidate" @@ s2 :> "follower" @@ s3 :> "follower"),leaseRecv |-> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000),lastHeard |-> (s1 :> 5 @@ s2 :> 0 @@ s3 :> 0),ackSent |-> (s1 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000) @@ s2 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000) @@ s3 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000)),now |-> 5,term |-> (s1 :> 1 @@ s2 :> 0 @@ s3 :> 0),votes |-> (s1 :> {s1} @@ s2 :> {} @@ s3 :> {})]),
    ([leaseTerm |-> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0),msgs |-> {[term |-> 1, sent |-> 5, type |-> "RV", from |-> s1, to |-> s3], [term |-> 1, sent |-> 5, type |-> "RVR", from |-> s2, to |-> s1]},votedFor |-> (s1 :> s1 @@ s2 :> s1 @@ s3 :> Nil),role |-> (s1 :> "candidate" @@ s2 :> "follower" @@ s3 :> "follower"),leaseRecv |-> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000),lastHeard |-> (s1 :> 5 @@ s2 :> 5 @@ s3 :> 0),ackSent |-> (s1 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000) @@ s2 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000) @@ s3 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000)),now |-> 5,term |-> (s1 :> 1 @@ s2 :> 1 @@ s3 :> 0),votes |-> (s1 :> {s1} @@ s2 :> {} @@ s3 :> {})]),
    ([leaseTerm |-> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0),msgs |-> {[term |-> 1, sent |-> 5, type |-> "RV", from |-> s1, to |-> s3], [term |-> 1, sent |-> 5, type |-> "RVR", from |-> s2, to |-> s1]},votedFor |-> (s1 :> s1 @@ s2 :> s1 @@ s3 :> Nil),role |-> (s1 :> "candidate" @@ s2 :> "follower" @@ s3 :> "follower"),leaseRecv |-> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000),lastHeard |-> (s1 :> 5 @@ s2 :> 5 @@ s3 :> 0),ackSent |-> (s1 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000) @@ s2 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000) @@ s3 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000)),now |-> 6,term |-> (s1 :> 1 @@ s2 :> 1 @@ s3 :> 0),votes |-> (s1 :> {s1} @@ s2 :> {} @@ s3 :> {})]),
    ([leaseTerm |-> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0),msgs |-> {[term |-> 1, sent |-> 5, type |-> "RV", from |-> s1, to |-> s3]},votedFor |-> (s1 :> s1 @@ s2 :> s1 @@ s3 :> Nil),role |-> (s1 :> "leader" @@ s2 :> "follower" @@ s3 :> "follower"),leaseRecv |-> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000),lastHeard |-> (s1 :> 5 @@ s2 :> 5 @@ s3 :> 0),ackSent |-> (s1 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000) @@ s2 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000) @@ s3 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000)),now |-> 6,term |-> (s1 :> 1 @@ s2 :> 1 @@ s3 :> 0),votes |-> (s1 :> {s1, s2} @@ s2 :> {} @@ s3 :> {})]),
    ([leaseTerm |-> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0),msgs |-> {},votedFor |-> (s1 :> s1 @@ s2 :> s1 @@ s3 :> Nil),role |-> (s1 :> "leader" @@ s2 :> "follower" @@ s3 :> "follower"),leaseRecv |-> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000),lastHeard |-> (s1 :> 5 @@ s2 :> 5 @@ s3 :> 0),ackSent |-> (s1 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000) @@ s2 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000) @@ s3 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000)),now |-> 7,term |-> (s1 :> 1 @@ s2 :> 1 @@ s3 :> 0),votes |-> (s1 :> {s1, s2} @@ s2 :> {} @@ s3 :> {})]),
    ([leaseTerm |-> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0),msgs |-> {},votedFor |-> (s1 :> s1 @@ s2 :> s1 @@ s3 :> Nil),role |-> (s1 :> "leader" @@ s2 :> "follower" @@ s3 :> "follower"),leaseRecv |-> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000),lastHeard |-> (s1 :> 5 @@ s2 :> 5 @@ s3 :> 0),ackSent |-> (s1 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000) @@ s2 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000) @@ s3 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000)),now |-> 8,term |-> (s1 :> 1 @@ s2 :> 1 @@ s3 :> 0),votes |-> (s1 :> {s1, s2} @@ s2 :> {} @@ s3 :> {})]),
    ([leaseTerm |-> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0),msgs |-> {[term |-> 1, sent |-> 8, type |-> "AE", from |-> s1, to |-> s3, lease |-> FALSE]},votedFor |-> (s1 :> s1 @@ s2 :> s1 @@ s3 :> Nil),role |-> (s1 :> "leader" @@ s2 :> "follower" @@ s3 :> "follower"),leaseRecv |-> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000),lastHeard |-> (s1 :> 5 @@ s2 :> 5 @@ s3 :> 0),ackSent |-> (s1 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000) @@ s2 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000) @@ s3 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000)),now |-> 8,term |-> (s1 :> 1 @@ s2 :> 1 @@ s3 :> 0),votes |-> (s1 :> {s1, s2} @@ s2 :> {} @@ s3 :> {})]),
    ([leaseTerm |-> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0),msgs |-> {[term |-> 1, sent |-> 8, type |-> "AE", from |-> s1, to |-> s3, lease |-> FALSE]},votedFor |-> (s1 :> s1 @@ s2 :> s1 @@ s3 :> Nil),role |-> (s1 :> "leader" @@ s2 :> "follower" @@ s3 :> "follower"),leaseRecv |-> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000),lastHeard |-> (s1 :> 5 @@ s2 :> 5 @@ s3 :> 0),ackSent |-> (s1 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000) @@ s2 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000) @@ s3 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000)),now |-> 9,term |-> (s1 :> 1 @@ s2 :> 1 @@ s3 :> 0),votes |-> (s1 :> {s1, s2} @@ s2 :> {} @@ s3 :> {})]),
    ([leaseTerm |-> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0),msgs |-> {[term |-> 1, sent |-> 9, type |-> "AER", from |-> s3, to |-> s1, echo |-> 8]},votedFor |-> (s1 :> s1 @@ s2 :> s1 @@ s3 :> Nil),role |-> (s1 :> "leader" @@ s2 :> "follower" @@ s3 :> "follower"),leaseRecv |-> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000),lastHeard |-> (s1 :> 5 @@ s2 :> 5 @@ s3 :> 9),ackSent |-> (s1 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000) @@ s2 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000) @@ s3 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000)),now |-> 9,term |-> (s1 :> 1 @@ s2 :> 1 @@ s3 :> 1),votes |-> (s1 :> {s1, s2} @@ s2 :> {} @@ s3 :> {})]),
    ([leaseTerm |-> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0),msgs |-> {},votedFor |-> (s1 :> s1 @@ s2 :> s1 @@ s3 :> Nil),role |-> (s1 :> "leader" @@ s2 :> "follower" @@ s3 :> "follower"),leaseRecv |-> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000),lastHeard |-> (s1 :> 5 @@ s2 :> 5 @@ s3 :> 9),ackSent |-> (s1 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> 8) @@ s2 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000) @@ s3 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000)),now |-> 9,term |-> (s1 :> 1 @@ s2 :> 1 @@ s3 :> 1),votes |-> (s1 :> {s1, s2} @@ s2 :> {} @@ s3 :> {})]),
    ([leaseTerm |-> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0),msgs |-> {[term |-> 1, sent |-> 9, type |-> "AE", from |-> s1, to |-> s3, lease |-> TRUE]},votedFor |-> (s1 :> s1 @@ s2 :> s1 @@ s3 :> Nil),role |-> (s1 :> "leader" @@ s2 :> "follower" @@ s3 :> "follower"),leaseRecv |-> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000),lastHeard |-> (s1 :> 5 @@ s2 :> 5 @@ s3 :> 9),ackSent |-> (s1 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> 8) @@ s2 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000) @@ s3 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000)),now |-> 9,term |-> (s1 :> 1 @@ s2 :> 1 @@ s3 :> 1),votes |-> (s1 :> {s1, s2} @@ s2 :> {} @@ s3 :> {})]),
    ([leaseTerm |-> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0),msgs |-> {[term |-> 1, sent |-> 9, type |-> "AE", from |-> s1, to |-> s3, lease |-> TRUE]},votedFor |-> (s1 :> s1 @@ s2 :> s1 @@ s3 :> Nil),role |-> (s1 :> "leader" @@ s2 :> "follower" @@ s3 :> "follower"),leaseRecv |-> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000),lastHeard |-> (s1 :> 5 @@ s2 :> 5 @@ s3 :> 9),ackSent |-> (s1 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> 8) @@ s2 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000) @@ s3 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000)),now |-> 10,term |-> (s1 :> 1 @@ s2 :> 1 @@ s3 :> 1),votes |-> (s1 :> {s1, s2} @@ s2 :> {} @@ s3 :> {})]),
    ([leaseTerm |-> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0),msgs |-> {[term |-> 2, sent |-> 10, type |-> "RV", from |-> s2, to |-> s1], [term |-> 2, sent |-> 10, type |-> "RV", from |-> s2, to |-> s3], [term |-> 1, sent |-> 9, type |-> "AE", from |-> s1, to |-> s3, lease |-> TRUE]},votedFor |-> (s1 :> s1 @@ s2 :> s2 @@ s3 :> Nil),role |-> (s1 :> "leader" @@ s2 :> "candidate" @@ s3 :> "follower"),leaseRecv |-> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000),lastHeard |-> (s1 :> 5 @@ s2 :> 10 @@ s3 :> 9),ackSent |-> (s1 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> 8) @@ s2 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000) @@ s3 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000)),now |-> 10,term |-> (s1 :> 1 @@ s2 :> 2 @@ s3 :> 1),votes |-> (s1 :> {s1, s2} @@ s2 :> {s2} @@ s3 :> {})]),
    ([leaseTerm |-> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0),msgs |-> {[term |-> 2, sent |-> 10, type |-> "RV", from |-> s2, to |-> s3], [term |-> 2, sent |-> 10, type |-> "RVR", from |-> s1, to |-> s2], [term |-> 1, sent |-> 9, type |-> "AE", from |-> s1, to |-> s3, lease |-> TRUE]},votedFor |-> (s1 :> s2 @@ s2 :> s2 @@ s3 :> Nil),role |-> (s1 :> "follower" @@ s2 :> "candidate" @@ s3 :> "follower"),leaseRecv |-> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000),lastHeard |-> (s1 :> 10 @@ s2 :> 10 @@ s3 :> 9),ackSent |-> (s1 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> 8) @@ s2 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000) @@ s3 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000)),now |-> 10,term |-> (s1 :> 2 @@ s2 :> 2 @@ s3 :> 1),votes |-> (s1 :> {s1, s2} @@ s2 :> {s2} @@ s3 :> {})]),
    ([leaseTerm |-> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 0),msgs |-> {[term |-> 2, sent |-> 10, type |-> "RV", from |-> s2, to |-> s3], [term |-> 1, sent |-> 9, type |-> "AE", from |-> s1, to |-> s3, lease |-> TRUE]},votedFor |-> (s1 :> s2 @@ s2 :> s2 @@ s3 :> Nil),role |-> (s1 :> "follower" @@ s2 :> "leader" @@ s3 :> "follower"),leaseRecv |-> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000),lastHeard |-> (s1 :> 10 @@ s2 :> 10 @@ s3 :> 9),ackSent |-> (s1 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> 8) @@ s2 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000) @@ s3 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000)),now |-> 10,term |-> (s1 :> 2 @@ s2 :> 2 @@ s3 :> 1),votes |-> (s1 :> {s1, s2} @@ s2 :> {s1, s2} @@ s3 :> {})]),
    ([leaseTerm |-> (s1 :> 0 @@ s2 :> 0 @@ s3 :> 1),msgs |-> {[term |-> 2, sent |-> 10, type |-> "RV", from |-> s2, to |-> s3], [term |-> 1, sent |-> 10, type |-> "AER", from |-> s3, to |-> s1, echo |-> 9]},votedFor |-> (s1 :> s2 @@ s2 :> s2 @@ s3 :> Nil),role |-> (s1 :> "follower" @@ s2 :> "leader" @@ s3 :> "follower"),leaseRecv |-> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> 10),lastHeard |-> (s1 :> 10 @@ s2 :> 10 @@ s3 :> 10),ackSent |-> (s1 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> 8) @@ s2 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000) @@ s3 :> (s1 :> -1000 @@ s2 :> -1000 @@ s3 :> -1000)),now |-> 10,term |-> (s1 :> 2 @@ s2 :> 2 @@ s3 :> 1),votes |-> (s1 :> {s1, s2} @@ s2 :> {s1, s2} @@ s3 :> {})])
    >>
----


=============================================================================

---- MODULE MCLease_TEConstants ----
EXTENDS MCLease

CONSTANTS s1, s2, s3

=============================================================================

---- CONFIG MCLease_TTrace_1796375041 ----
CONSTANTS
    Server = { s1 , s2 , s3 }
    Nil = Nil
    MaxTerm = 2
    MaxTime = 12
    L = 2
    D = 1
    ET = 5
    LeaderWindow = 2
    Sticky = TRUE
    s2 = s2
    s1 = s1
    Nil = Nil
    s3 = s3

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
\* Generated on Fri Dec 04 09:04:31 WET 2026