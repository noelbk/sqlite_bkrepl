package proto

import (
	"bufio"
	"bytes"
	"reflect"
	"testing"
)

// Every field of Msg must survive encodeFrame/readFrame, frames must be readable back to back
// from one stream, and an empty message must stay empty.
func TestFrameRoundTrip(t *testing.T) {
	e := Entry{Term: 3, SQL: "UPDATE kv SET v = v + 1 WHERE k = 7", Req: "r1", Origin: "n2", Seed: -5, TS: 1.5, Ref: true}
	msgs := []*Msg{
		{T: "app", From: "n0", Term: 9, Prev: 41, PrevTerm: 8, Entries: []Entry{e, {Term: 9, Req: "r2", Origin: "n0"}},
			Commit: 40, Digests: map[uint64]string{40: "abc"}, Sent: -1 << 40, Lease: true},
		{T: "appR", From: "n1", Term: 9, OK: true, Match: 42, Hint: 7, NeedFull: true, Sent: 12345},
		{T: "vote", From: "n1", Term: 10, LastIdx: 42, LastTerm: 9},
		{T: "voteR", From: "n2", Term: 10, Granted: true},
		{T: "bcast", From: "n3", E: &e},
		{T: "oacks", From: "n4", Acks: []Ack{{Idx: 5, ETerm: 2, Term: 3}, {Idx: 6, ETerm: 3, Term: 3}}},
		{T: "cmt", From: "n3", Term: 9, Idx: 42, ETerm: 9},
		{T: "readReq", From: "n1", ReadID: "q1", ReadSQL: "SELECT 1"},
		{T: "readRes", From: "n0", ReadID: "q1", ReadResult: &Result{OK: true, Rows: [][]any{{float64(1), "x", nil}}, Idx: 4}},
		{T: "prop", From: "n2"},
	}
	var stream bytes.Buffer
	for _, m := range msgs {
		stream.Write(encodeFrame(m))
	}
	r := bufio.NewReader(&stream)
	var buf []byte
	for _, want := range msgs {
		got, err := readFrame(r, &buf)
		if err != nil {
			t.Fatalf("%s: %v", want.T, err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: got %+v, want %+v", want.T, got, want)
		}
	}
	if _, err := readFrame(r, &buf); err == nil {
		t.Error("read past the last frame")
	}
}
