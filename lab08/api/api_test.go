package api

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCRUD(t *testing.T) {
	s, e := Open(":memory:")
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	h := s.Handler()
	for _, c := range []struct {
		method, path, body string
		status             int
	}{{"POST", "/users", `{"name":"Anna","age":20}`, 201}, {"GET", "/users", "", 200}, {"GET", "/users/1", "", 200}, {"PUT", "/users/1", `{"name":"Bob","age":21}`, 200}, {"GET", "/users?name=Bob&age=21&limit=1", "", 200}, {"POST", "/users", `{"name":"","age":-1}`, 400}, {"DELETE", "/users/1", "", 200}, {"GET", "/users/1", "", 404}} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(c.method, c.path, strings.NewReader(c.body)))
		if w.Code != c.status {
			t.Errorf("%s %s: %d %s", c.method, c.path, w.Code, w.Body.String())
		}
	}
}
