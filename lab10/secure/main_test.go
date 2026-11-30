package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSecurity(t *testing.T) {
	h := handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
	}))
	for _, c := range []struct {
		method, token string
		status        int
	}{{"GET", "bad", 401}, {"GET", token("user"), 200}, {"POST", token("user"), 403}, {"POST", token("admin"), 200}} {
		r := httptest.NewRequest(c.method, "/users", nil)
		r.Header.Set("Authorization", "Bearer "+c.token)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != c.status {
			t.Errorf("got %d want %d", w.Code, c.status)
		}
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("POST", "/login", strings.NewReader(`{"username":"admin","password":"demo-password"}`)))
	var v map[string]string
	json.Unmarshal(w.Body.Bytes(), &v)
	cookies := w.Result().Cookies()
	if len(cookies) == 0 {
		t.Fatal("missing cookie")
	}
	for _, csrf := range []string{"", v["csrf"]} {
		r := httptest.NewRequest("POST", "/users", nil)
		r.AddCookie(cookies[0])
		r.Header.Set("X-CSRF-Token", csrf)
		w = httptest.NewRecorder()
		h.ServeHTTP(w, r)
		want := 403
		if csrf != "" {
			want = 200
		}
		if w.Code != want {
			t.Errorf("CSRF got %d want %d", w.Code, want)
		}
	}
}
