package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/robtcallahan/hcc/internal/providers/calendar"
	"github.com/robtcallahan/hcc/internal/providers/calendar/icloud"
	"github.com/robtcallahan/hcc/internal/providers/news"
	"github.com/robtcallahan/hcc/internal/providers/news/rss"
	"github.com/robtcallahan/hcc/internal/providers/quote_of_the_day"
	"github.com/robtcallahan/hcc/internal/providers/quote_of_the_day/zenquotes"
	"github.com/robtcallahan/hcc/internal/providers/todo"
	thingsprovider "github.com/robtcallahan/hcc/internal/providers/todo/things"
	"github.com/robtcallahan/hcc/internal/providers/weather"
	"github.com/robtcallahan/hcc/internal/providers/weather/openmeteo"
	"github.com/robtcallahan/hcc/internal/server"
	"github.com/robtcallahan/hcc/pkg/things"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	addr := flag.String("addr", ":8081", "HTTP listen address")
	thingsDB := flag.String("things-db", "", "Optional path to Things SQLite database")
	flag.Parse()

	weatherProvider := openmeteo.New()
	weatherService := weather.NewService(weatherProvider)

	calendarProvider, err := icloud.New(os.Getenv("CALDAV_USERNAME"), os.Getenv("CALDAV_PASSWORD"))
	if err != nil {
		return err
	}
	calendarService := calendar.NewService(calendarProvider)

	qotdProvider := zenquotes.New()
	qotdService := quote_of_the_day.NewService(qotdProvider)

	newsProvider := rss.New()
	newsService := news.NewService(newsProvider)

	// Things is optional: a missing database must not prevent other widgets from working.
	var todoService *todo.Service
	dbPath := *thingsDB
	if dbPath == "" {
		dbPath, err = things.FindDatabase()
	}
	if err != nil {
		log.Printf("Things database unavailable: %v", err)
	} else {
		todoProvider, err := thingsprovider.New(dbPath)
		if err != nil {
			log.Printf("Things provider unavailable: %v", err)
		} else {
			defer todoProvider.Close()
			todoService = todo.NewService(todoProvider)
		}
	}

	deps := server.Dependencies{
		Weather:  weatherService,
		Calendar: calendarService,
		Todo:     todoService,
		QOTD:     qotdService,
		News:     newsService,
	}

	srv := &http.Server{
		Addr:              *addr,
		Handler:           server.New(deps),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("HCC listening on %s", *addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}
