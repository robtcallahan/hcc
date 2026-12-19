package server

import (
	"encoding/json"
	"log"
	"math"
	"net/http"
	"strconv"

	"github.com/robtcallahan/hcc/internal/providers/weather"
)

func weatherHandler(service *weather.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		lat, err := strconv.ParseFloat(r.URL.Query().Get("lat"), 64)
		if err != nil || math.IsNaN(lat) || lat < -90 || lat > 90 {
			http.Error(w, "Invalid latitude", http.StatusBadRequest)
			return
		}

		lon, err := strconv.ParseFloat(r.URL.Query().Get("lon"), 64)
		if err != nil || math.IsNaN(lon) || lon < -180 || lon > 180 {
			http.Error(w, "Invalid longitude", http.StatusBadRequest)
			return
		}

		forecast, err := service.GetForecast(r.Context(), lat, lon)
		if err != nil {
			log.Printf("Weather service: %v", err)
			http.Error(w, "Weather temporarily unavailable", http.StatusServiceUnavailable)
			return
		}

		w.Header().Set("Content-Type", "application/json")

		if err := json.NewEncoder(w).Encode(forecast); err != nil {
			log.Printf("Encoding forecast: %v", err)
		}
	}
}
