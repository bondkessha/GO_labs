package main

import (
	"golabs/lab08/api"
	"golabs/lab09/auth"
	"log"
	"net/http"
)

func main() {
	s, e := api.Open("users.db")
	if e != nil {
		log.Fatal(e)
	}
	defer s.Close()
	log.Fatal(http.ListenAndServe("localhost:8083", auth.Wrap(s.Handler())))
}
