package main

import (
	"golabs/lab08/api"
	"log"
	"net/http"
)

func main() {
	s, e := api.Open("users.db")
	if e != nil {
		log.Fatal(e)
	}
	defer s.Close()
	log.Fatal(http.ListenAndServe(":8082", s.Handler()))
}
