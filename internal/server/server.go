package server

import (
	"net/http"

	"github.com/robtcallahan/hcc/internal/providers/weather"
)

type Dependencies struct {
	Weather *weather.Service
}

func New(deps Dependencies) http.Handler {
	mux := http.NewServeMux()

	mux.Handle("/", http.FileServer(http.Dir("web")))

	mux.HandleFunc("/api/dashboard", func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		w.Header().Set("Content-Type", "application/json")
		http.ServeFile(w, r, "config/dashboard.json")
	})

	mux.HandleFunc("GET /api/weather", weatherHandler(deps.Weather))

	return mux
}
