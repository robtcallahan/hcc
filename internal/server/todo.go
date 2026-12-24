package server

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/robtcallahan/hcc/internal/providers/todo"
)

func todoHandler(service *todo.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")

		if service == nil {
			http.Error(w, "Things database unavailable", http.StatusServiceUnavailable)
			return
		}

		snapshot, err := service.GetTasks(r.Context())
		if err != nil {
			log.Printf("Todo service: %v", err)
			http.Error(w, "Tasks temporarily unavailable", http.StatusServiceUnavailable)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(snapshot); err != nil {
			log.Printf("Encoding tasks: %v", err)
		}
	}
}
