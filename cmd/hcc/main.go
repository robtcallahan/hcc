package main

import (
	"flag"
	"log"
	"net/http"
	"time"

	"github.com/robtcallahan/hcc/internal/server"
)

func main() {
	addr := flag.String("addr", ":8081", "HTTP listen address")
	flag.Parse()

	srv := &http.Server{
		Addr:              *addr,
		Handler:           server.New(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("HCC listening on %s", *addr)
	log.Fatal(srv.ListenAndServe())
}
