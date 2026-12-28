package server

import (
	"net/http"

	"github.com/robtcallahan/hcc/internal/providers/calendar"
	"github.com/robtcallahan/hcc/internal/providers/news"
	"github.com/robtcallahan/hcc/internal/providers/quote_of_the_day"
	"github.com/robtcallahan/hcc/internal/providers/todo"
	"github.com/robtcallahan/hcc/internal/providers/weather"
)

type Dependencies struct {
	Weather  *weather.Service
	Calendar *calendar.Service
	Todo     *todo.Service
	QOTD     *quote_of_the_day.Service
	News     *news.Service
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
	mux.HandleFunc("GET /api/calendar", calendarHandler(deps.Calendar))
	mux.HandleFunc("GET /api/todos", todoHandler(deps.Todo))
	mux.HandleFunc("GET /api/qotd", qotdHandler(deps.QOTD))
	mux.HandleFunc("GET /api/news", newsHandler(deps.News))

	return mux
}
