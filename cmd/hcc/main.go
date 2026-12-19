package main

import (
	"flag"
	"log"
	"net/http"
	"time"

	"github.com/robtcallahan/hcc/internal/providers/weather"
	"github.com/robtcallahan/hcc/internal/providers/weather/openmeteo"
	"github.com/robtcallahan/hcc/internal/server"
)

func main() {
	addr := flag.String("addr", ":8081", "HTTP listen address")
	flag.Parse()

	provider := openmeteo.New()
	weatherService := weather.NewService(provider)

	deps := server.Dependencies{
		Weather: weatherService,
	}

	srv := &http.Server{
		Addr:              *addr,
		Handler:           server.New(deps),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("HCC listening on %s", *addr)
	log.Fatal(srv.ListenAndServe())
}
