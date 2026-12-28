package server

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/robtcallahan/hcc/internal/providers/calendar"
)

func calendarHandler(service *calendar.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		now := time.Now()

		firstDay := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
		firstDayNextMonth := firstDay.AddDate(0, 1, 0)

		snapshot, err := service.GetCalendars(r.Context(), firstDay, firstDayNextMonth)
		if err != nil {
			log.Printf("Calendar service: %v", err)
			http.Error(w, "Calendar temporarily unavailable", http.StatusServiceUnavailable)
			return
		}

		w.Header().Set("Content-Type", "application/json")

		if err := json.NewEncoder(w).Encode(snapshot); err != nil {
			log.Printf("Encoding calendars: %v", err)
		}
	}
}
