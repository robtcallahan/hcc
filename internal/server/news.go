package server

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/robtcallahan/hcc/internal/providers/news"
)

func newsHandler(service *news.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		quote, err := service.GetNews(r.Context())
		if err != nil {
			log.Printf("News service: %v", err)
			http.Error(w, "News temporarily unavailable", http.StatusServiceUnavailable)
			return
		}

		w.Header().Set("Content-Type", "application/json")

		if err := json.NewEncoder(w).Encode(quote); err != nil {
			log.Printf("Encoding news: %v", err)
		}
	}
}
