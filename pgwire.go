package main

// A minimal PostgreSQL wire-protocol client (protocol 3.0, trust auth, simple query), enough
// for the benchmark and fault tests without pulling in a driver dependency.

import (
	"bufio"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"strconv"
	"time"
)

type pgConn struct {
	c      net.Conn
	r      *bufio.Reader
	broken bool // connection unusable after an I/O error
}

const pgTimeout = 10 * time.Second

func pgConnect(c net.Conn, app string) (*pgConn, error) {
	p := &pgConn{c: c, r: bufio.NewReaderSize(c, 1<<16)}
	var body []byte
	body = binary.BigEndian.AppendUint32(body, 196608) // protocol 3.0
	for _, kv := range [][2]string{{"user", "postgres"}, {"database", "postgres"}, {"application_name", app}} {
		body = append(append(body, kv[0]...), 0)
		body = append(append(body, kv[1]...), 0)
	}
	body = append(body, 0)
	msg := binary.BigEndian.AppendUint32(nil, uint32(len(body)+4))
	c.SetDeadline(time.Now().Add(pgTimeout))
	if _, err := c.Write(append(msg, body...)); err != nil {
		c.Close()
		return nil, err
	}
	for {
		t, b, err := p.read()
		if err != nil {
			c.Close()
			return nil, err
		}
		switch t {
		case 'R':
			if binary.BigEndian.Uint32(b) != 0 {
				c.Close()
				return nil, errors.New("pg: unsupported auth method")
			}
		case 'E':
			c.Close()
			return nil, pgErr(b)
		case 'Z':
			return p, nil
		}
	}
}

func (p *pgConn) read() (byte, []byte, error) {
	var hdr [5]byte
	if _, err := io.ReadFull(p.r, hdr[:]); err != nil {
		p.broken = true
		return 0, nil, err
	}
	n := binary.BigEndian.Uint32(hdr[1:]) - 4
	b := make([]byte, n)
	if _, err := io.ReadFull(p.r, b); err != nil {
		p.broken = true
		return 0, nil, err
	}
	return hdr[0], b, nil
}

func pgErr(b []byte) error {
	var msg, code string
	for len(b) > 1 {
		f := b[0]
		i := 1
		for i < len(b) && b[i] != 0 {
			i++
		}
		v := string(b[1:i])
		b = b[i+1:]
		switch f {
		case 'M':
			msg = v
		case 'C':
			code = v
		}
	}
	return fmt.Errorf("pg %s: %s", code, msg)
}

// query runs a simple query and returns the first column of every row as text (NULL -> "").
func (p *pgConn) query(q string) ([]string, error) {
	msg := []byte{'Q'}
	msg = binary.BigEndian.AppendUint32(msg, uint32(len(q)+5))
	msg = append(append(msg, q...), 0)
	p.c.SetDeadline(time.Now().Add(pgTimeout))
	if _, err := p.c.Write(msg); err != nil {
		p.broken = true
		return nil, err
	}
	var rows []string
	var qerr error
	for {
		t, b, err := p.read()
		if err != nil {
			return nil, err
		}
		switch t {
		case 'D':
			if binary.BigEndian.Uint16(b) > 0 {
				l := int32(binary.BigEndian.Uint32(b[2:]))
				if l < 0 {
					rows = append(rows, "")
				} else {
					rows = append(rows, string(b[6:6+l]))
				}
			}
		case 'E':
			qerr = pgErr(b)
		case 'Z':
			return rows, qerr
		}
	}
}

func (p *pgConn) Exec(q string) error { _, err := p.query(q); return err }
func (p *pgConn) QueryInt(q string) (int64, error) {
	rows, err := p.query(q)
	if err != nil {
		return 0, err
	}
	if len(rows) == 0 {
		return 0, errors.New("no rows")
	}
	return strconv.ParseInt(rows[0], 10, 64)
}
func (p *pgConn) QueryStrings(q string) ([]string, error) { return p.query(q) }
func (p *pgConn) Close()                                  { p.c.Close() }
