package main

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"golabs/lab08/api"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"
)

var key = random()

func random() []byte {
	b := make([]byte, 32)
	if _, e := rand.Read(b); e != nil {
		panic(e)
	}
	return b
}

var enc = base64.RawURLEncoding

type Claims struct {
	Role string `json:"role"`
	Exp  int64  `json:"exp"`
}

func sign(s string) string {
	h := hmac.New(sha256.New, key)
	h.Write([]byte(s))
	return enc.EncodeToString(h.Sum(nil))
}
func token(role string) string {
	b, _ := json.Marshal(Claims{role, time.Now().Add(time.Hour).Unix()})
	s := enc.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`)) + "." + enc.EncodeToString(b)
	return s + "." + sign(s)
}
func verify(t string) (Claims, bool) {
	var c Claims
	p := strings.Split(t, ".")
	if len(p) != 3 || !hmac.Equal([]byte(sign(p[0]+"."+p[1])), []byte(p[2])) {
		return c, false
	}
	b, e := enc.DecodeString(p[1])
	if e != nil || json.Unmarshal(b, &c) != nil {
		return c, false
	}
	return c, c.Exp > time.Now().Unix() && (c.Role == "admin" || c.Role == "user")
}

type Session struct{ Token, CSRF string }

func handler(next http.Handler) http.Handler {
	var mu sync.Mutex
	sessions := map[string]Session{}
	m := http.NewServeMux()
	m.HandleFunc("POST /login", func(w http.ResponseWriter, r *http.Request) {
		var v struct{ Username, Password string }
		if json.NewDecoder(r.Body).Decode(&v) != nil || v.Password != "demo-password" || (v.Username != "admin" && v.Username != "user") {
			http.Error(w, "Unauthorized", 401)
			return
		}
		id := enc.EncodeToString(random())
		s := Session{token(v.Username), enc.EncodeToString(random())}
		mu.Lock()
		sessions[id] = s
		mu.Unlock()
		http.SetCookie(w, &http.Cookie{Name: "session", Value: id, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode, MaxAge: 3600})
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"token": s.Token, "csrf": s.CSRF})
	})
	m.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		t := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if t == "" {
			cookie, e := r.Cookie("session")
			if e != nil {
				http.Error(w, "Unauthorized", 401)
				return
			}
			mu.Lock()
			s := sessions[cookie.Value]
			mu.Unlock()
			t = s.Token
			if r.Method != "GET" && r.Method != "HEAD" && (s.CSRF == "" || !hmac.Equal([]byte(s.CSRF), []byte(r.Header.Get("X-CSRF-Token")))) {
				http.Error(w, "CSRF rejected", 403)
				return
			}
		}
		c, ok := verify(t)
		if !ok {
			http.Error(w, "Unauthorized", 401)
			return
		}
		if r.Method != "GET" && r.Method != "HEAD" && c.Role != "admin" {
			http.Error(w, "Forbidden", 403)
			return
		}
		next.ServeHTTP(w, r)
	})
	return m
}
func main() {
	s, e := api.Open("secure.db")
	if e != nil {
		log.Fatal(e)
	}
	defer s.Close()
	log.Fatal(http.ListenAndServe("localhost:8084", handler(s.Handler())))
}
