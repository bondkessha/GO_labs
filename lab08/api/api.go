package api

/*
#cgo LDFLAGS: -lsqlite3
#include <sqlite3.h>
#include <stdlib.h>
static int bindtext(sqlite3_stmt *s,int i,const char *v){return sqlite3_bind_text(s,i,v,-1,SQLITE_TRANSIENT);}
*/
import "C"
import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"unsafe"
)

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Age  int    `json:"age"`
}
type Store struct {
	db *C.sqlite3
	mu sync.Mutex
}

func Open(path string) (*Store, error) {
	p := C.CString(path)
	defer C.free(unsafe.Pointer(p))
	s := &Store{}
	if C.sqlite3_open(p, &s.db) != 0 {
		return nil, fmt.Errorf("database open failed")
	}
	_, e := s.query("CREATE TABLE IF NOT EXISTS users(id INTEGER PRIMARY KEY, name TEXT NOT NULL, age INTEGER NOT NULL)")
	return s, e
}
func (s *Store) Close() {
	C.sqlite3_close(s.db)
}
func (s *Store) query(sql string, args ...any) ([]User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	q := C.CString(sql)
	defer C.free(unsafe.Pointer(q))
	var st *C.sqlite3_stmt
	if C.sqlite3_prepare_v2(s.db, q, -1, &st, nil) != 0 {
		return nil, fmt.Errorf("prepare failed")
	}
	defer C.sqlite3_finalize(st)
	for i, a := range args {
		switch v := a.(type) {
		case int:
			C.sqlite3_bind_int64(st, C.int(i+1), C.sqlite3_int64(v))
		case string:
			p := C.CString(v)
			C.bindtext(st, C.int(i+1), p)
			C.free(unsafe.Pointer(p))
		}
	}
	out := []User{}
	for {
		switch C.sqlite3_step(st) {
		case C.SQLITE_DONE:
			return out, nil
		case C.SQLITE_ROW:
			out = append(out, User{int(C.sqlite3_column_int(st, 0)), C.GoString((*C.char)(unsafe.Pointer(C.sqlite3_column_text(st, 1)))), int(C.sqlite3_column_int(st, 2))})
		default:
			return nil, fmt.Errorf("database error")
		}
	}
}
func reply(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
func fail(w http.ResponseWriter, status int, msg string) {
	reply(w, status, map[string]string{"error": msg})
}
func (s *Store) Handler() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("/users", s.handle)
	m.HandleFunc("/users/{id}", s.handle)
	return m
}
func (s *Store) handle(w http.ResponseWriter, r *http.Request) {
	id := 0
	var e error
	if r.PathValue("id") != "" {
		id, e = strconv.Atoi(r.PathValue("id"))
		if e != nil || id < 1 {
			fail(w, 400, "invalid id")
			return
		}
	}
	var rows []User
	status := 200
	switch r.Method {
	case "GET":
		if id > 0 {
			rows, e = s.query("SELECT id,name,age FROM users WHERE id=?", id)
		} else {
			q := r.URL.Query()
			limit, offset := 20, 0
			if q.Has("limit") {
				limit, e = strconv.Atoi(q.Get("limit"))
			}
			if e == nil && q.Has("offset") {
				offset, e = strconv.Atoi(q.Get("offset"))
			}
			if e != nil || limit < 1 || limit > 100 || offset < 0 {
				fail(w, 400, "invalid pagination")
				return
			}
			age := -1
			if q.Has("age") {
				age, e = strconv.Atoi(q.Get("age"))
				if e != nil || age < 0 {
					fail(w, 400, "invalid age")
					return
				}
			}
			rows, e = s.query("SELECT id,name,age FROM users WHERE name LIKE ? AND (?=-1 OR age=?) ORDER BY id LIMIT ? OFFSET ?", "%"+q.Get("name")+"%", age, age, limit, offset)
		}
	case "POST", "PUT":
		if (r.Method == "POST") != (id == 0) {
			fail(w, 405, "invalid method")
			return
		}
		var u User
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&u) != nil || strings.TrimSpace(u.Name) == "" || u.Age < 0 || u.Age > 150 {
			fail(w, 400, "invalid user")
			return
		}
		if id == 0 {
			status = 201
			rows, e = s.query("INSERT INTO users(name,age) VALUES(?,?) RETURNING id,name,age", u.Name, u.Age)
		} else {
			rows, e = s.query("UPDATE users SET name=?,age=? WHERE id=? RETURNING id,name,age", u.Name, u.Age, id)
		}
	case "DELETE":
		if id == 0 {
			fail(w, 405, "id required")
			return
		}
		rows, e = s.query("DELETE FROM users WHERE id=? RETURNING id,name,age", id)
	default:
		fail(w, 405, "method not allowed")
		return
	}
	if e != nil {
		fail(w, 500, "database error")
		return
	}
	if id > 0 || r.Method == "POST" {
		if len(rows) == 0 {
			fail(w, 404, "not found")
			return
		}
		reply(w, status, rows[0])
		return
	}
	reply(w, status, rows)
}
