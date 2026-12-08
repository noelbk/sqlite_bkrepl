package proto

// State machine: the replicated SQLite database and the rules that make re-executing a
// write's SQL produce the same result on every replica.

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math/rand"
	"regexp"
	"strings"
	"time"
	"unicode"

	"dqbench/sqlite"
)

type ExecResult struct {
	OK     bool    `json:"ok"`
	Err    string  `json:"err,omitempty"`
	Rows   [][]any `json:"rows,omitempty"`
	Digest string  `json:"digest,omitempty"`
}

type SM struct {
	db      *sqlite.DB
	rng     *rand.Rand
	now     string
	rowsum  uint64
	applied uint64
}

var timeFuncs = []string{"date", "time", "datetime", "julianday", "strftime", "unixepoch"}

func OpenSM(path string) (*SM, error) {
	db, err := sqlite.Open(path)
	if err != nil {
		return nil, err
	}
	if err := db.Exec("PRAGMA journal_mode=WAL; PRAGMA synchronous=NORMAL; CREATE TABLE IF NOT EXISTS _raft(k PRIMARY KEY, v)"); err != nil {
		return nil, err
	}
	sm := &SM{db: db, rng: rand.New(rand.NewSource(0)), now: "1970-01-01 00:00:00.000"}
	if rows, _ := db.Query("SELECT v FROM _raft WHERE k='applied'"); len(rows) == 1 {
		sm.applied = uint64(rows[0][0].(int64))
	}
	// Deterministic replacements, driven by the log entry's seed and timestamp.
	db.RegisterFunc("random", 0, func([]any) any { return int64(sm.rng.Uint64()) })
	db.RegisterFunc("randomblob", 1, func(a []any) any {
		n, _ := a[0].(int64)
		if n < 1 {
			n = 1
		}
		b := make([]byte, n)
		sm.rng.Read(b)
		return b
	})
	helper, err := sqlite.Open(":memory:") // keeps the real built-ins
	if err != nil {
		return nil, err
	}
	for _, name := range timeFuncs {
		name := name
		db.RegisterFunc(name, -1, func(a []any) any {
			if (name == "strftime" && len(a) == 1) || (name != "strftime" && len(a) == 0) {
				a = append(a, "now")
			}
			for i, v := range a {
				if s, ok := v.(string); ok && strings.EqualFold(s, "now") {
					a[i] = sm.now
				}
			}
			ph := strings.TrimSuffix(strings.Repeat("?,", len(a)), ",")
			rows, err := helper.Query("SELECT "+name+"("+ph+")", a...)
			if err != nil {
				return err
			}
			return rows[0][0]
		})
	}
	db.RegisterFunc("_rec", -1, func(a []any) any {
		h := sha256.Sum256([]byte(fmt.Sprintf("%#v", a)))
		sm.rowsum += binary.BigEndian.Uint64(h[:8]) // order-independent multiset hash
		return nil
	})
	return sm, nil
}

func quoteIdent(s string) string { return `"` + strings.ReplaceAll(s, `"`, `""`) + `"` }

// rebuildTriggers installs, on every user table, triggers that feed each changed row
// (old and new values) into the current write's checksum.
func (sm *SM) rebuildTriggers() error {
	trig, err := sm.db.Query(`SELECT name FROM sqlite_master WHERE type='trigger' AND name LIKE '\_dg\_%' ESCAPE '\'`)
	if err != nil {
		return err
	}
	for _, r := range trig {
		if err := sm.db.Exec("DROP TRIGGER " + quoteIdent(r[0].(string))); err != nil {
			return err
		}
	}
	tables, err := sm.db.Query(`SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%' AND name != '_raft' ORDER BY name`)
	if err != nil {
		return err
	}
	for _, t := range tables {
		name := t[0].(string)
		cols, err := sm.db.Query("SELECT name FROM pragma_table_info(?)", name)
		if err != nil {
			return err
		}
		var nw, old []string
		for _, c := range cols {
			nw = append(nw, "NEW."+quoteIdent(c[0].(string)))
			old = append(old, "OLD."+quoteIdent(c[0].(string)))
		}
		lit := "'" + strings.ReplaceAll(name, "'", "''") + "'"
		for _, k := range []struct{ kind, ev, vals string }{
			{"i", "INSERT", strings.Join(nw, ",")},
			{"u", "UPDATE", strings.Join(old, ",") + "," + strings.Join(nw, ",")},
			{"d", "DELETE", strings.Join(old, ",")},
		} {
			q := fmt.Sprintf("CREATE TRIGGER %s AFTER %s ON %s BEGIN SELECT _rec(%s,'%s',%s); END",
				quoteIdent("_dg_"+name+"_"+k.kind), k.ev, quoteIdent(name), lit, k.kind, k.vals)
			if err := sm.db.Exec(q); err != nil {
				return err
			}
		}
	}
	return nil
}

func mustExec(db *sqlite.DB, sql string) {
	if err := db.Exec(sql); err != nil {
		panic(err)
	}
}

func schemaVersion(db *sqlite.DB) int64 {
	r, err := db.Query("PRAGMA schema_version")
	if err != nil {
		panic(err)
	}
	return r[0][0].(int64)
}

// Exec runs one write inside the caller's open transaction.
func (sm *SM) Exec(sql string, seed int64, ts float64) ExecResult {
	sm.rng = rand.New(rand.NewSource(seed))
	sec := int64(ts)
	sm.now = time.Unix(sec, int64((ts-float64(sec))*1e9)).UTC().Format("2006-01-02 15:04:05.000")
	sm.rowsum = 0
	sv := schemaVersion(sm.db)
	mustExec(sm.db, "SAVEPOINT s")
	rows, err := sm.db.UserQuery(RewriteCurrent(sql, ts))
	var res ExecResult
	if err != nil { // deterministic: every replica gets the same error
		mustExec(sm.db, "ROLLBACK TO s")
		sm.rowsum = 0
		res = ExecResult{OK: false, Err: err.Error()}
	} else {
		res = ExecResult{OK: true, Rows: rows}
	}
	mustExec(sm.db, "RELEASE s")
	if schemaVersion(sm.db) != sv {
		if err := sm.rebuildTriggers(); err != nil {
			panic(err)
		}
	}
	h := sha256.Sum256([]byte(fmt.Sprintf("%d|%#v|%s", sm.rowsum, res.Rows, res.Err)))
	res.Digest = hex.EncodeToString(h[:8])
	return res
}

func (sm *SM) Begin() error { return sm.db.Exec("BEGIN IMMEDIATE") }
func (sm *SM) Rollback()    { sm.db.Exec("ROLLBACK") }
func (sm *SM) CommitAt(idx uint64) error {
	if _, err := sm.db.Query("INSERT OR REPLACE INTO _raft VALUES('applied', ?)", int64(idx)); err != nil {
		return err
	}
	if err := sm.db.Exec("COMMIT"); err != nil {
		return err
	}
	sm.applied = idx
	return nil
}

var ddlRe = regexp.MustCompile(`(?i)^\s*(CREATE|ALTER)\b`)

var currentKW = map[string][2]string{
	"CURRENT_TIMESTAMP": {"2006-01-02 15:04:05", "datetime"},
	"CURRENT_DATE":      {"2006-01-02", "date"},
	"CURRENT_TIME":      {"15:04:05", "time"},
}

// RewriteCurrent replaces CURRENT_TIMESTAMP/DATE/TIME keywords (outside strings, quoted
// identifiers and comments) with literals for time ts. In DDL they are column DEFAULTs,
// evaluated at insert time, so there they become (datetime('now')) etc. instead, which
// the replicas evaluate deterministically from each insert's own timestamp.
func RewriteCurrent(sql string, ts float64) string {
	sec := int64(ts)
	when := time.Unix(sec, int64((ts-float64(sec))*1e9)).UTC()
	ddl := ddlRe.MatchString(sql)
	var out strings.Builder
	r := []rune(sql)
	L := len(r)
	for i := 0; i < L; {
		c := r[i]
		switch {
		case c == '\'' || c == '"' || c == '`' || c == '[':
			cl := c
			if c == '[' {
				cl = ']'
			}
			j := i + 1
			for j < L {
				if r[j] == cl {
					if cl != ']' && j+1 < L && r[j+1] == cl {
						j += 2
						continue
					}
					break
				}
				j++
			}
			if j >= L {
				j = L - 1
			}
			out.WriteString(string(r[i : j+1]))
			i = j + 1
		case c == '-' && i+1 < L && r[i+1] == '-':
			j := i
			for j < L && r[j] != '\n' {
				j++
			}
			out.WriteString(string(r[i:j]))
			i = j
		case c == '/' && i+1 < L && r[i+1] == '*':
			j := i + 2
			for j+1 < L && !(r[j] == '*' && r[j+1] == '/') {
				j++
			}
			j = min(j+2, L)
			out.WriteString(string(r[i:j]))
			i = j
		case unicode.IsLetter(c) || c == '_':
			j := i
			for j < L && (unicode.IsLetter(r[j]) || unicode.IsDigit(r[j]) || r[j] == '_' || r[j] == '$') {
				j++
			}
			word := string(r[i:j])
			prevDot := out.Len() > 0 && strings.HasSuffix(out.String(), ".")
			if kw, ok := currentKW[strings.ToUpper(word)]; ok && !prevDot {
				if ddl {
					out.WriteString("(" + kw[1] + "('now'))")
				} else {
					out.WriteString("'" + when.Format(kw[0]) + "'")
				}
			} else {
				out.WriteString(word)
			}
			i = j
		default:
			out.WriteRune(c)
			i++
		}
	}
	return out.String()
}
