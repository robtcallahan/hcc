package server

import (
	"net/http"
)

func New() http.Handler {
	mux := http.NewServeMux()

	mux.Handle("/", http.FileServer(http.Dir("web")))

	mux.HandleFunc("/api/dashboard", func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		w.Header().Set("Content-Type", "application/json")
		http.ServeFile(w, r, "config/dashboard.json")
	})

	return mux
}
