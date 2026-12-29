package main

import (
	"log"
	"net/http"
)

// DefaultPort is the port the server listens on (documented in README).
const DefaultPort = ":8080"

func main() {
	log.Printf("starting todo app on http://localhost%s", DefaultPort)
	if err := http.ListenAndServe(DefaultPort, NewServer(NewStore()).Mux()); err != nil {
		log.Fatal(err)
	}
}
