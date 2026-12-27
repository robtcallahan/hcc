package server

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/robtcallahan/hcc/internal/providers/quote_of_the_day"
)

func qotdHandler(service *quote_of_the_day.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		quote, err := service.GetQuoteOfTheDay(r.Context())
		if err != nil {
			log.Printf("Quote of the day service: %v", err)
			http.Error(w, "Quote of the day temporarily unavailable", http.StatusServiceUnavailable)
			return
		}

		w.Header().Set("Content-Type", "application/json")

		if err := json.NewEncoder(w).Encode(quote); err != nil {
			log.Printf("Quote of the day forecast: %v", err)
		}
	}
}
