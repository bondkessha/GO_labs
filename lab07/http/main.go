package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		defer func() {
			log.Println(r.Method, r.URL, time.Since(start))
		}()
		next.ServeHTTP(w, r)
	})
}
func main() {
	m := http.NewServeMux()
	m.HandleFunc("GET /hello", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Hello!")
	})
	m.HandleFunc("POST /data", func(w http.ResponseWriter, r *http.Request) {
		var v any
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&v) != nil {
			http.Error(w, "Invalid JSON", 400)
			return
		}
		log.Println(v)
		w.WriteHeader(201)
	})
	log.Fatal(http.ListenAndServe("localhost:8080", logging(m)))
}
