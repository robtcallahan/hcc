package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/robtcallahan/hcc/pkg/caldav"
)

const BaseURL = "https://caldav.icloud.com/.well-known/caldav/"

func main() {
	username := os.Getenv("CALDAV_USERNAME")
	password := os.Getenv("CALDAV_PASSWORD")

	client, err := caldav.New(BaseURL, username, password)
	if err != nil {
		log.Fatal(err)
	}

	err = client.DiscoverPrincipal()
	if err != nil {
		log.Fatal(err)
	}

	err = client.DiscoverCalendarHome()
	if err != nil {
		log.Fatal(err)
	}

	calendars, err := client.DiscoverCalendars()
	if err != nil {
		log.Fatal(err)
	}

	start, err := time.Parse("20060102", "20261201")
	if err != nil {
		log.Fatal(err)
	}
	end, err := time.Parse("20060102", "20261223")
	if err != nil {
		log.Fatal(err)
	}

	for _, calendar := range calendars {
		if calendar.Name == "Work" {
			events, err := client.GetEvents(calendar.URL, start, end)
			if err != nil {
				log.Fatal(err)
			}
			for _, event := range events {
				fmt.Println(event.Title)
			}
		}
	}

}
