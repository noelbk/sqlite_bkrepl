package proto

// Peer messages on the wire: protobuf (proto/wire/msg.proto, vtprotobuf marshalling), each
// frame a uvarint length followed by the message. The replica keeps its own Msg and Entry
// structs (copied by value throughout the log) and converts at the connection.

import (
	"bufio"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"

	"dqbench/proto/wire"
)

var wireType = map[string]wire.Type{
	"readReq": wire.Type_READ_REQ, "readRes": wire.Type_READ_RES, "vote": wire.Type_VOTE,
	"voteR": wire.Type_VOTE_R, "app": wire.Type_APP, "appR": wire.Type_APP_R, "prop": wire.Type_PROP,
	"bcast": wire.Type_BCAST, "oacks": wire.Type_OACKS, "cmt": wire.Type_CMT,
}

var msgType = func() map[wire.Type]string {
	m := map[wire.Type]string{}
	for k, v := range wireType {
		m[v] = k
	}
	return m
}()

const maxFrame = 1 << 26

func entryToWire(e *Entry) *wire.Entry {
	return &wire.Entry{Term: e.Term, Sql: e.SQL, Req: e.Req, Origin: e.Origin, Seed: e.Seed, Ts: e.TS, Ref: e.Ref}
}

func entryFromWire(w *wire.Entry) Entry {
	return Entry{Term: w.Term, SQL: w.Sql, Req: w.Req, Origin: w.Origin, Seed: w.Seed, TS: w.Ts, Ref: w.Ref}
}

// encodeFrame turns m into one length-prefixed protobuf frame.
func encodeFrame(m *Msg) []byte {
	w := &wire.Msg{
		T: wireType[m.T], From: m.From, Term: m.Term, LastIdx: m.LastIdx, LastTerm: m.LastTerm,
		Granted: m.Granted, Prev: m.Prev, PrevTerm: m.PrevTerm, Commit: m.Commit, Digests: m.Digests,
		Ok: m.OK, Match: m.Match, Hint: m.Hint, NeedFull: m.NeedFull, Idx: m.Idx, Eterm: m.ETerm,
		Sent: m.Sent, Lease: m.Lease, ReadId: m.ReadID, ReadSql: m.ReadSQL,
	}
	if len(m.Entries) > 0 {
		w.Entries = make([]*wire.Entry, len(m.Entries))
		for i := range m.Entries {
			w.Entries[i] = entryToWire(&m.Entries[i])
		}
	}
	if m.E != nil {
		w.E = entryToWire(m.E)
	}
	if len(m.Acks) > 0 {
		w.Acks = make([]*wire.Ack, len(m.Acks))
		for i, a := range m.Acks {
			w.Acks[i] = &wire.Ack{Idx: a.Idx, Eterm: a.ETerm, Term: a.Term}
		}
	}
	if m.ReadResult != nil {
		w.ReadResult, _ = json.Marshal(m.ReadResult)
	}
	size := w.SizeVT()
	buf := make([]byte, binary.MaxVarintLen64+size)
	k := binary.PutUvarint(buf, uint64(size))
	if _, err := w.MarshalToSizedBufferVT(buf[k : k+size]); err != nil {
		panic(err) // only on a programming error: every field is encodable
	}
	return buf[:k+size]
}

// readFrame reads one frame from r into a new Msg; buf is reused between calls.
func readFrame(r *bufio.Reader, buf *[]byte) (*Msg, error) {
	size, err := binary.ReadUvarint(r)
	if err != nil {
		return nil, err
	}
	if size > maxFrame {
		return nil, fmt.Errorf("frame of %d bytes", size)
	}
	if uint64(cap(*buf)) < size {
		*buf = make([]byte, size)
	}
	b := (*buf)[:size]
	if _, err := io.ReadFull(r, b); err != nil {
		return nil, err
	}
	var w wire.Msg
	if err := w.UnmarshalVT(b); err != nil { // copies strings and bytes out of b
		return nil, err
	}
	m := &Msg{
		T: msgType[w.T], From: w.From, Term: w.Term, LastIdx: w.LastIdx, LastTerm: w.LastTerm,
		Granted: w.Granted, Prev: w.Prev, PrevTerm: w.PrevTerm, Commit: w.Commit, Digests: w.Digests,
		OK: w.Ok, Match: w.Match, Hint: w.Hint, NeedFull: w.NeedFull, Idx: w.Idx, ETerm: w.Eterm,
		Sent: w.Sent, Lease: w.Lease, ReadID: w.ReadId, ReadSQL: w.ReadSql,
	}
	if len(w.Entries) > 0 {
		m.Entries = make([]Entry, len(w.Entries))
		for i, e := range w.Entries {
			m.Entries[i] = entryFromWire(e)
		}
	}
	if w.E != nil {
		e := entryFromWire(w.E)
		m.E = &e
	}
	if len(w.Acks) > 0 {
		m.Acks = make([]Ack, len(w.Acks))
		for i, a := range w.Acks {
			m.Acks[i] = Ack{Idx: a.Idx, ETerm: a.Eterm, Term: a.Term}
		}
	}
	if len(w.ReadResult) > 0 {
		m.ReadResult = &Result{}
		if err := json.Unmarshal(w.ReadResult, m.ReadResult); err != nil {
			return nil, err
		}
	}
	return m, nil
}
