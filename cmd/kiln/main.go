package main

import (
	"log"
	"net/http"
	"os"
)

func main() {
	config := LoadConfig(os.Args[1:])
	system := Build(config.Dir, config)
	server := NewServer(system, config.Dir)
	log.Printf("kiln offgas treatment listening on %s", config.Addr)
	if err := http.ListenAndServe(config.Addr, server.Handler()); err != nil {
		log.Fatal(err)
	}
}
