// Package sqlite is a minimal cgo binding to the system libsqlite3: enough for the
// prototype (queries, read-only detection, application-defined functions).
package sqlite

/*
#cgo LDFLAGS: -lsqlite3
#include <sqlite3.h>
#include <stdlib.h>
#include <stdint.h>
#include <string.h>

extern void goFunc(sqlite3_context*, int, sqlite3_value**);

static int create_fn(sqlite3 *db, const char *name, int nargs, uintptr_t id) {
	return sqlite3_create_function_v2(db, name, nargs, SQLITE_UTF8, (void*)id, goFunc, 0, 0, 0);
}
// Restrict the public SQL surface; internal Raft bookkeeping uses no authorizer.
static int user_auth(void *unused, int action, const char *a, const char *b,
                     const char *db, const char *trigger) {
    switch (action) {
    case SQLITE_TRANSACTION: case SQLITE_SAVEPOINT: case SQLITE_PRAGMA:
    case SQLITE_ATTACH: case SQLITE_DETACH: case SQLITE_CREATE_VTABLE:
    case SQLITE_DROP_VTABLE: case SQLITE_CREATE_TEMP_TABLE:
    case SQLITE_CREATE_TEMP_INDEX: case SQLITE_CREATE_TEMP_TRIGGER:
    case SQLITE_CREATE_TEMP_VIEW:
        return SQLITE_DENY;
    case SQLITE_FUNCTION:
        if (b && (!sqlite3_stricmp(b, "last_insert_rowid") ||
                  !sqlite3_stricmp(b, "changes") || !sqlite3_stricmp(b, "total_changes") ||
                  !sqlite3_stricmp(b, "load_extension"))) return SQLITE_DENY;
        break;
    }
    if (a && (!sqlite3_stricmp(a, "_raft") || !sqlite3_strnicmp(a, "_dg_", 4)))
        return SQLITE_DENY;
    return SQLITE_OK;
}
static void user_policy(sqlite3 *db, int enabled) {
    sqlite3_set_authorizer(db, enabled ? user_auth : 0, 0);
}
static uintptr_t user_data(sqlite3_context *c) { return (uintptr_t)sqlite3_user_data(c); }
static sqlite3_value *arg_at(sqlite3_value **v, int i) { return v[i]; }
static void res_text(sqlite3_context *c, const char *p, int n) { sqlite3_result_text(c, p, n, SQLITE_TRANSIENT); }
static void res_blob(sqlite3_context *c, const void *p, int n) { sqlite3_result_blob(c, p, n, SQLITE_TRANSIENT); }
static int bind_text(sqlite3_stmt *s, int i, const char *p, int n) { return sqlite3_bind_text(s, i, p, n, SQLITE_TRANSIENT); }
static int bind_blob(sqlite3_stmt *s, int i, const void *p, int n) { return sqlite3_bind_blob(s, i, p, n, SQLITE_TRANSIENT); }
*/
import "C"

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"unsafe"
)

type DB struct{ db *C.sqlite3 }

type Func func(args []any) any

var (
	fnMu   sync.RWMutex
	fns            = map[uintptr]Func{}
	fnNext uintptr = 1
)

func Open(path string) (*DB, error) {
	cp := C.CString(path)
	defer C.free(unsafe.Pointer(cp))
	var db *C.sqlite3
	flags := C.SQLITE_OPEN_READWRITE | C.SQLITE_OPEN_CREATE | C.SQLITE_OPEN_NOMUTEX | C.SQLITE_OPEN_URI
	if rc := C.sqlite3_open_v2(cp, &db, C.int(flags), nil); rc != C.SQLITE_OK {
		return nil, fmt.Errorf("open %s: rc=%d", path, rc)
	}
	C.sqlite3_busy_timeout(db, 5000)
	return &DB{db}, nil
}

func (d *DB) Close() { C.sqlite3_close_v2(d.db) }

func (d *DB) err() error { return errors.New(C.GoString(C.sqlite3_errmsg(d.db))) }

// Exec runs one or more statements without results.
func (d *DB) Exec(sql string) error {
	cs := C.CString(sql)
	defer C.free(unsafe.Pointer(cs))
	var msg *C.char
	if rc := C.sqlite3_exec(d.db, cs, nil, nil, &msg); rc != C.SQLITE_OK {
		e := C.GoString(msg)
		C.sqlite3_free(unsafe.Pointer(msg))
		return errors.New(e)
	}
	return nil
}

func (d *DB) prepare(sql string) (*C.sqlite3_stmt, error) {
	cs := C.CString(sql)
	defer C.free(unsafe.Pointer(cs))
	var st *C.sqlite3_stmt
	var tail *C.char
	if rc := C.sqlite3_prepare_v2(d.db, cs, -1, &st, &tail); rc != C.SQLITE_OK {
		return nil, d.err()
	}
	if st == nil {
		return nil, errors.New("empty statement")
	}
	if rest := strings.TrimSpace(strings.TrimRight(C.GoString(tail), "; \t\n")); rest != "" {
		C.sqlite3_finalize(st)
		return nil, errors.New("only one statement per request is supported")
	}
	return st, nil
}

// IsReadOnly reports whether the single statement sql leaves the database unchanged.
func (d *DB) IsReadOnly(sql string) (bool, error) {
	st, err := d.prepare(sql)
	if err != nil {
		return false, err
	}
	defer C.sqlite3_finalize(st)
	return C.sqlite3_stmt_readonly(st) != 0, nil
}

// Query runs one statement and returns all result rows.
func (d *DB) Query(sql string, args ...any) ([][]any, error) {
	st, err := d.prepare(sql)
	if err != nil {
		return nil, err
	}
	defer C.sqlite3_finalize(st)
	for i, a := range args {
		idx := C.int(i + 1)
		switch v := a.(type) {
		case nil:
			C.sqlite3_bind_null(st, idx)
		case int:
			C.sqlite3_bind_int64(st, idx, C.sqlite3_int64(v))
		case int64:
			C.sqlite3_bind_int64(st, idx, C.sqlite3_int64(v))
		case float64:
			C.sqlite3_bind_double(st, idx, C.double(v))
		case string:
			cs := C.CString(v)
			C.bind_text(st, idx, cs, C.int(len(v)))
			C.free(unsafe.Pointer(cs))
		case []byte:
			if len(v) == 0 {
				C.bind_blob(st, idx, nil, 0)
			} else {
				C.bind_blob(st, idx, unsafe.Pointer(&v[0]), C.int(len(v)))
			}
		default:
			return nil, fmt.Errorf("unsupported arg type %T", a)
		}
	}
	var rows [][]any
	for {
		rc := C.sqlite3_step(st)
		if rc == C.SQLITE_DONE {
			return rows, nil
		}
		if rc != C.SQLITE_ROW {
			return nil, d.err()
		}
		n := int(C.sqlite3_column_count(st))
		row := make([]any, n)
		for i := 0; i < n; i++ {
			ci := C.int(i)
			switch C.sqlite3_column_type(st, ci) {
			case C.SQLITE_INTEGER:
				row[i] = int64(C.sqlite3_column_int64(st, ci))
			case C.SQLITE_FLOAT:
				row[i] = float64(C.sqlite3_column_double(st, ci))
			case C.SQLITE_TEXT:
				row[i] = C.GoStringN((*C.char)(unsafe.Pointer(C.sqlite3_column_text(st, ci))), C.sqlite3_column_bytes(st, ci))
			case C.SQLITE_BLOB:
				row[i] = C.GoBytes(C.sqlite3_column_blob(st, ci), C.sqlite3_column_bytes(st, ci))
			default:
				row[i] = nil
			}
		}
		rows = append(rows, row)
	}
}

func (d *DB) Changes() int64 { return int64(C.sqlite3_changes64(d.db)) }

func (d *DB) InTxn() bool { return C.sqlite3_get_autocommit(d.db) == 0 }

// RegisterFunc defines (or overrides a built-in) SQL function on this connection.
func (d *DB) RegisterFunc(name string, nargs int, f Func) error {
	fnMu.Lock()
	id := fnNext
	fnNext++
	fns[id] = f
	fnMu.Unlock()
	cn := C.CString(name)
	defer C.free(unsafe.Pointer(cn))
	if rc := C.create_fn(d.db, cn, C.int(nargs), C.uintptr_t(id)); rc != C.SQLITE_OK {
		return d.err()
	}
	return nil
}

//export goFunc
func goFunc(ctx *C.sqlite3_context, argc C.int, argv **C.sqlite3_value) {
	fnMu.RLock()
	f := fns[uintptr(C.user_data(ctx))]
	fnMu.RUnlock()
	args := make([]any, int(argc))
	for i := range args {
		v := C.arg_at(argv, C.int(i))
		switch C.sqlite3_value_type(v) {
		case C.SQLITE_INTEGER:
			args[i] = int64(C.sqlite3_value_int64(v))
		case C.SQLITE_FLOAT:
			args[i] = float64(C.sqlite3_value_double(v))
		case C.SQLITE_TEXT:
			args[i] = C.GoStringN((*C.char)(unsafe.Pointer(C.sqlite3_value_text(v))), C.sqlite3_value_bytes(v))
		case C.SQLITE_BLOB:
			args[i] = C.GoBytes(C.sqlite3_value_blob(v), C.sqlite3_value_bytes(v))
		default:
			args[i] = nil
		}
	}
	switch r := f(args).(type) {
	case nil:
		C.sqlite3_result_null(ctx)
	case int64:
		C.sqlite3_result_int64(ctx, C.sqlite3_int64(r))
	case float64:
		C.sqlite3_result_double(ctx, C.double(r))
	case string:
		cs := C.CString(r)
		C.res_text(ctx, cs, C.int(len(r)))
		C.free(unsafe.Pointer(cs))
	case []byte:
		if len(r) == 0 {
			C.res_blob(ctx, nil, 0)
		} else {
			C.res_blob(ctx, unsafe.Pointer(&r[0]), C.int(len(r)))
		}
	case error:
		ce := C.CString(r.Error())
		C.sqlite3_result_error(ctx, ce, -1)
		C.free(unsafe.Pointer(ce))
	}
}

// UserQuery and UserReadOnly apply the same policy during preparation and execution.
func (d *DB) UserQuery(sql string) ([][]any, error) {
	C.user_policy(d.db, 1)
	defer C.user_policy(d.db, 0)
	return d.Query(sql)
}

func (d *DB) UserReadOnly(sql string) (bool, error) {
	C.user_policy(d.db, 1)
	defer C.user_policy(d.db, 0)
	return d.IsReadOnly(sql)
}
