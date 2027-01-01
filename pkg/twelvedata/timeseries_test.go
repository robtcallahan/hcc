package twelvedata

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"testing"
	"time"
)

func TestGetTimeSeries(t *testing.T) {
	data, err := os.ReadFile("testdata/timeseries-response.json")
	if err != nil {
		t.Fatal(err)
	}

	params := []struct {
		name string
		want any
	}{
		{
			name: "symbol",
			want: "CRWD",
		},
		{
			name: "apikey",
			want: "secret_api_key_so_very_secret",
		},
		{
			name: "interval",
			want: FiveMinutes.String(),
		},
		{
			name: "outputsize",
			want: "24",
		},
		{
			name: "start_date",
			want: "2026-12-11T09:30:00",
		},
		{
			name: "end_date",
			want: "2026-12-11T16:00:00",
		},
	}

	httpServer := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/time_series" {
				t.Errorf("Unexpected path: %s", r.URL.Path)
			}
			q := r.URL.Query()

			for _, p := range params {
				if q.Get(p.name) != p.want {
					t.Errorf("Unexpected %s value: %v (%T), want: %v (%T)",
						p.name, q.Get(p.name), q.Get(p.name), p.want, p.want)
				}
			}

			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(data)
		},
	))
	defer httpServer.Close()

	u, _ := url.Parse(httpServer.URL)
	client := New(u, "secret_api_key_so_very_secret")

	loc, _ := time.LoadLocation("America/New_York")
	startDate, _ := time.ParseInLocation("2006-01-02T15:04:05", "2026-12-11T09:30:00", loc)
	endDate, _ := time.ParseInLocation("2006-01-02T15:04:05", "2026-12-11T16:00:00", loc)

	req := TimeSeriesRequest{
		Symbol:     "CRWD",
		Interval:   FiveMinutes,
		OutputSize: 24,
		StartDate:  startDate,
		EndDate:    endDate,
	}

	resp, err := client.GetTimeSeries(context.Background(), req)
	if err != nil {
		t.Fatalf("GetTimeSeries returned error: %v", err)
	}

	if len(resp.Values) != 10 {
		t.Fatalf("GetTimeSeries returned %d values, want %d", len(resp.Values), 10)
	}

	wants := []struct {
		name string
		got  any
		want any
	}{
		{
			name: "Meta.Symbol",
			got:  resp.Meta.Symbol,
			want: "CRWD",
		},
		{
			name: "Meta.Interval",
			got:  resp.Meta.Interval,
			want: "5min",
		},
		{
			name: "Values[0].DateTime",
			got:  resp.Values[0].DateTime,
			want: "2026-12-29 15:55:00",
		},
		{
			name: "Values[0].High",
			got:  resp.Values[0].High,
			want: 263.26001,
		},
		{
			name: "Values[0].Volume",
			got:  resp.Values[0].Volume,
			want: float64(254843),
		},
	}

	for _, w := range wants {
		if w.got != w.want {
			t.Errorf("GetTimeSeries '%s' returned %v (%T), want %v (%T)",
				w.name, w.got, w.got, w.want, w.want)
		}
	}
}

func TestGetTimeSeriesHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
	}))
	defer server.Close()

	u, _ := url.Parse(server.URL)
	client := New(u, "secret_api_key_so_very_secret")

	loc, _ := time.LoadLocation("America/New_York")
	startDate, _ := time.ParseInLocation("2006-01-02T15:04:05", "2026-12-29 15:55:00", loc)
	endDate, _ := time.ParseInLocation("2006-01-02T15:04:05", "2026-12-29 15:10:00", loc)

	req := TimeSeriesRequest{
		Symbol:     "CRWD",
		Interval:   FiveMinutes,
		OutputSize: 24,
		StartDate:  startDate,
		EndDate:    endDate,
	}

	if _, err := client.GetTimeSeries(context.Background(), req); err == nil {
		t.Fatal("expected an error for an unsuccessful HTTP response")
	}
}

func TestGetTimeSeriesDecodeError(t *testing.T) {
	data, err := os.ReadFile("testdata/timeseries-response-bad.json")
	if err != nil {
		t.Fatal(err)
	}

	loc, _ := time.LoadLocation("America/New_York")
	startDate, _ := time.ParseInLocation("2006-01-02T15:04:05", "2026-12-29 15:55:00", loc)
	endDate, _ := time.ParseInLocation("2006-01-02T15:04:05", "2026-12-29 15:10:00", loc)

	req := TimeSeriesRequest{
		Symbol:     "CRWD",
		Interval:   FiveMinutes,
		OutputSize: 24,
		StartDate:  startDate,
		EndDate:    endDate,
	}

	httpServer := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(data)
		},
	))
	defer httpServer.Close()

	u, _ := url.Parse(httpServer.URL)
	client := New(u, "secret_api_key_so_very_secret")

	_, err = client.GetTimeSeries(context.Background(), req)
	if err == nil {
		t.Fatalf("GetTimeSeries error expected. Got nil")
	}

	//var gotErr *fmt.wrapError
	var gotErr *json.SyntaxError
	if !errors.As(err, &gotErr) {
		t.Fatalf("expected *json.SyntaxError, got %T", errors.Unwrap(err))
	}
}
