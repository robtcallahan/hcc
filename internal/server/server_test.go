package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/robtcallahan/hcc/internal/providers/calendar"
	"github.com/robtcallahan/hcc/internal/providers/news"
	"github.com/robtcallahan/hcc/internal/providers/quote_of_the_day"
	"github.com/robtcallahan/hcc/internal/providers/todo"
	"github.com/robtcallahan/hcc/internal/providers/weather"
)

type weatherProviderFunc func(context.Context, float64, float64) (*weather.Forecast, error)

func (f weatherProviderFunc) GetWeather(ctx context.Context, lat, lon float64) (*weather.Forecast, error) {
	return f(ctx, lat, lon)
}

type calendarProvider struct {
	calendars func(context.Context) ([]calendar.Calendar, error)
	events    func(context.Context, string, time.Time, time.Time) ([]calendar.Event, error)
}

func (p calendarProvider) GetCalendars(ctx context.Context) ([]calendar.Calendar, error) {
	return p.calendars(ctx)
}

func (p calendarProvider) GetEvents(ctx context.Context, id string, start, end time.Time) ([]calendar.Event, error) {
	return p.events(ctx, id, start, end)
}

type todoProviderFunc func(context.Context, time.Time) ([]todo.Project, error)

func (f todoProviderFunc) GetToday(ctx context.Context, date time.Time) ([]todo.Project, error) {
	return f(ctx, date)
}

type quoteProviderFunc func(context.Context) (*quote_of_the_day.Quote, error)

func (f quoteProviderFunc) GetQuoteOfTheDay(ctx context.Context) (*quote_of_the_day.Quote, error) {
	return f(ctx)
}

type newsProviderFunc func(context.Context) ([]news.Article, error)

func (f newsProviderFunc) GetNews(ctx context.Context) ([]news.Article, error) {
	return f(ctx)
}

func request(t *testing.T, handler http.Handler, path string, status int) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	if rec.Code != status {
		t.Fatalf("GET %s: status = %d; want %d; body: %s", path, rec.Code, status, rec.Body)
	}
	return rec
}

func decodeJSON[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q; want application/json", got)
	}
	var got T
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	return got
}

func TestWeatherHandler(t *testing.T) {
	calls := 0
	service := weather.NewService(weatherProviderFunc(func(_ context.Context, lat, lon float64) (*weather.Forecast, error) {
		calls++
		if lat != 39.2 || lon != -78.1 {
			t.Errorf("coordinates = %v, %v", lat, lon)
		}
		return &weather.Forecast{Timezone: "UTC", Location: weather.Location{Latitude: lat, Longitude: lon}}, nil
	}))
	handler := New(Dependencies{Weather: service})
	rec := request(t, handler, "/api/weather?lat=39.2&lon=-78.1", http.StatusOK)
	got := decodeJSON[weather.Forecast](t, rec)
	if got.Timezone != "UTC" || got.Location.Latitude != 39.2 || got.Location.Longitude != -78.1 || got.FetchedAt.IsZero() || got.Stale || calls != 1 {
		t.Errorf("unexpected forecast: %+v; calls = %d", got, calls)
	}
}

func TestWeatherHandlerInvalidCoordinates(t *testing.T) {
	handler := New(Dependencies{})
	for _, tc := range []struct {
		query string
		want  string
	}{
		{"", "Invalid latitude"},
		{"lat=abc&lon=0", "Invalid latitude"},
		{"lat=NaN&lon=0", "Invalid latitude"},
		{"lat=91&lon=0", "Invalid latitude"},
		{"lat=-91&lon=0", "Invalid latitude"},
		{"lat=0", "Invalid longitude"},
		{"lat=0&lon=NaN", "Invalid longitude"},
		{"lat=0&lon=181", "Invalid longitude"},
		{"lat=0&lon=-181", "Invalid longitude"},
	} {
		t.Run(tc.query, func(t *testing.T) {
			rec := request(t, handler, "/api/weather?"+tc.query, http.StatusBadRequest)
			if !strings.Contains(rec.Body.String(), tc.want) {
				t.Errorf("body = %q; want %q", rec.Body, tc.want)
			}
		})
	}
}

func TestWeatherHandlerUnavailable(t *testing.T) {
	// Cancel during the failing provider call to avoid waiting for the retry timer.
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	service := weather.NewService(weatherProviderFunc(func(context.Context, float64, float64) (*weather.Forecast, error) {
		cancel()
		return nil, errors.New("weather unavailable")
	}))
	req := httptest.NewRequest(http.MethodGet, "/api/weather?lat=0&lon=0", nil).WithContext(ctx)
	rec := httptest.NewRecorder()
	New(Dependencies{Weather: service}).ServeHTTP(rec, req)
	if rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), "Weather temporarily unavailable") {
		t.Fatalf("status = %d; body = %s", rec.Code, rec.Body)
	}
}

func TestCalendarHandler(t *testing.T) {
	events := []calendar.Event{{ID: "event-1", Title: "Meeting"}}
	eventCalls := 0
	provider := calendarProvider{
		calendars: func(context.Context) ([]calendar.Calendar, error) {
			return []calendar.Calendar{{ID: "cal-1", Name: "Personal", Color: "#123456"}}, nil
		},
		events: func(_ context.Context, id string, start, end time.Time) ([]calendar.Event, error) {
			eventCalls++
			if id != "cal-1" || start.Day() != 1 || start.Hour() != 0 || start.Minute() != 0 || start.Second() != 0 || !end.Equal(start.AddDate(0, 1, 0)) {
				t.Errorf("unexpected calendar query: %s %v to %v", id, start, end)
			}
			return events, nil
		},
	}
	rec := request(t, New(Dependencies{Calendar: calendar.NewService(provider)}), "/api/calendar", http.StatusOK)
	got := decodeJSON[calendar.Snapshot](t, rec)
	want := []calendar.Calendar{{ID: "cal-1", Name: "Personal", Color: "#123456", Events: events}}
	if !reflect.DeepEqual(got.Calendars, want) || got.FetchedAt.IsZero() || got.Stale || eventCalls != 1 {
		t.Errorf("unexpected snapshot: %+v; event calls = %d", got, eventCalls)
	}
}

func TestTodoHandler(t *testing.T) {
	projects := []todo.Project{{ID: "p", Name: "Personal", Tasks: []todo.Task{{ID: "t", Title: "Task"}}}}
	provider := todoProviderFunc(func(_ context.Context, date time.Time) ([]todo.Project, error) {
		if date.IsZero() {
			t.Error("expected date")
		}
		return projects, nil
	})
	rec := request(t, New(Dependencies{Todo: todo.NewService(provider)}), "/api/todos", http.StatusOK)
	got := decodeJSON[todo.Snapshot](t, rec)
	if !reflect.DeepEqual(got.Projects, projects) || got.FetchedAt.IsZero() || got.Stale {
		t.Errorf("unexpected snapshot: %+v", got)
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q; want no-store", got)
	}
}

func TestQuoteHandler(t *testing.T) {
	want := &quote_of_the_day.Quote{Quoted: "Example", Author: "Author", Image: []byte{1, 2, 3}}
	provider := quoteProviderFunc(func(context.Context) (*quote_of_the_day.Quote, error) {
		return want, nil
	})
	rec := request(t, New(Dependencies{QOTD: quote_of_the_day.NewService(provider)}), "/api/qotd", http.StatusOK)
	if got := decodeJSON[quote_of_the_day.Quote](t, rec); !reflect.DeepEqual(&got, want) {
		t.Errorf("quote = %+v; want %+v", got, want)
	}
}

func TestNewsHandler(t *testing.T) {
	want := []news.Article{{ID: "a", Title: "Article", Categories: []string{"Science"}}}
	provider := newsProviderFunc(func(context.Context) ([]news.Article, error) {
		return want, nil
	})
	rec := request(t, New(Dependencies{News: news.NewService(provider)}), "/api/news", http.StatusOK)
	if got := decodeJSON[[]news.Article](t, rec); !reflect.DeepEqual(got, want) {
		t.Errorf("articles = %+v; want %+v", got, want)
	}
}

func TestHandlersUnavailable(t *testing.T) {
	upstream := errors.New("upstream failure")
	deps := Dependencies{
		Calendar: calendar.NewService(calendarProvider{
			calendars: func(context.Context) ([]calendar.Calendar, error) { return nil, upstream },
		}),
		Todo: todo.NewService(todoProviderFunc(func(context.Context, time.Time) ([]todo.Project, error) {
			return nil, upstream
		})),
		QOTD: quote_of_the_day.NewService(quoteProviderFunc(func(context.Context) (*quote_of_the_day.Quote, error) {
			return nil, upstream
		})),
		News: news.NewService(newsProviderFunc(func(context.Context) ([]news.Article, error) {
			return nil, upstream
		})),
	}
	handler := New(deps)
	for _, tc := range []struct {
		path string
		want string
	}{
		{"/api/calendar", "Calendar temporarily unavailable"},
		{"/api/todos", "Tasks temporarily unavailable"},
		{"/api/qotd", "Quote of the day temporarily unavailable"},
		{"/api/news", "News temporarily unavailable"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			rec := request(t, handler, tc.path, http.StatusServiceUnavailable)
			if !strings.Contains(rec.Body.String(), tc.want) || strings.Contains(rec.Body.String(), upstream.Error()) {
				t.Errorf("unexpected error body: %s", rec.Body)
			}
		})
	}
	rec := request(t, New(Dependencies{}), "/api/todos", http.StatusServiceUnavailable)
	if !strings.Contains(rec.Body.String(), "Things database unavailable") || rec.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("unexpected nil-todo response: %s", rec.Body)
	}
}

func TestStaticAndDashboardRoutes(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, dir := range []string{"web", "config"} {
		if err := os.Mkdir(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join("web", "index.html"), []byte("HCC test page"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join("config", "dashboard.json"), []byte(`{"widgets":[]}`), 0644); err != nil {
		t.Fatal(err)
	}
	handler := New(Dependencies{})
	if got := request(t, handler, "/", http.StatusOK).Body.String(); got != "HCC test page" {
		t.Errorf("static body = %q", got)
	}
	rec := request(t, handler, "/api/dashboard", http.StatusOK)
	if got := decodeJSON[map[string][]any](t, rec); !reflect.DeepEqual(got, map[string][]any{"widgets": {}}) {
		t.Errorf("dashboard = %#v", got)
	}
}
