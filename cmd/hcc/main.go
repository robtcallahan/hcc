package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/robtcallahan/hcc/internal/providers/calendar"
	"github.com/robtcallahan/hcc/internal/providers/calendar/icloud"
	"github.com/robtcallahan/hcc/internal/providers/weather"
	"github.com/robtcallahan/hcc/internal/providers/weather/openmeteo"
	"github.com/robtcallahan/hcc/internal/server"
)

func main() {
	addr := flag.String("addr", ":8081", "HTTP listen address")
	flag.Parse()

	weatherProvider := openmeteo.New()
	weatherService := weather.NewService(weatherProvider)

	calendarProvider, err := icloud.New(os.Getenv("CALDAV_USERNAME"), os.Getenv("CALDAV_PASSWORD"))
	if err != nil {
		log.Fatal(err)
	}
	calendarService := calendar.NewService(calendarProvider)

	deps := server.Dependencies{
		Weather:  weatherService,
		Calendar: calendarService,
	}

	srv := &http.Server{
		Addr:              *addr,
		Handler:           server.New(deps),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("HCC listening on %s", *addr)
	log.Fatal(srv.ListenAndServe())
}
