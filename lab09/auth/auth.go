package auth

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"
)

func Wrap(next http.Handler) http.Handler {
	var mu sync.Mutex
	tokens := map[string]time.Time{}
	m := http.NewServeMux()
	m.HandleFunc("POST /login", func(w http.ResponseWriter, r *http.Request) {
		var v struct{ Username, Password string }
		if json.NewDecoder(r.Body).Decode(&v) != nil || v.Username != "student" || v.Password != "demo-password" {
			http.Error(w, "unauthorized", 401)
			return
		}
		b := make([]byte, 32)
		if _, e := rand.Read(b); e != nil {
			http.Error(w, "random error", 500)
			return
		}
		token := hex.EncodeToString(b)
		mu.Lock()
		tokens[token] = time.Now().Add(time.Hour)
		mu.Unlock()
		json.NewEncoder(w).Encode(map[string]string{"token": token})
	})
	m.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		expiry := tokens[strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")]
		mu.Unlock()
		if time.Now().After(expiry) {
			http.Error(w, "unauthorized", 401)
			return
		}
		next.ServeHTTP(w, r)
	})
	return m
}
