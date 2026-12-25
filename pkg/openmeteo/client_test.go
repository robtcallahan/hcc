package openmeteo

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestUnmarshalResponse(t *testing.T) {
	data, err := os.ReadFile("testdata/weather-response.json")
	if err != nil {
		t.Fatalf("Unable to read fixture: %v", err)
	}

	var resp Response

	if err := json.Unmarshal(data, &resp); err != nil {
		t.Fatalf("Unable to unmarshal response: %v", err)
	}

	if resp.Timezone != "America/New_York" {
		t.Errorf("Timezone = %q; want %q", resp.Timezone, "America/New_York")
	}
	if *resp.Current.Temperature2m != 31.4 {
		t.Errorf("Current temperature = %f, want %f", *resp.Current.Temperature2m, 31.4)
	}
	if len(resp.Daily.Time) != 7 {
		t.Errorf("Daily time array length = %d, want  %d", len(resp.Daily.Time), 7)
	}
	n := len(resp.Hourly.Time)

	if len(resp.Hourly.Temperature2m) != n ||
		len(resp.Hourly.PrecipitationProbability) != n ||
		len(resp.Hourly.Precipitation) != n {
		t.Errorf(
			"Hourly array lengths differ: time=%d, temperature=%d, probability=%d, precipitation=%d",
			len(resp.Hourly.Time),
			len(resp.Hourly.Temperature2m),
			len(resp.Hourly.PrecipitationProbability),
			len(resp.Hourly.Precipitation),
		)
	}
}

func TestFetch(t *testing.T) {
	data, err := os.ReadFile("testdata/weather-response.json")
	if err != nil {
		t.Fatal(err)
	}

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(data)
		},
	))

	defer server.Close()

	client := New(server.URL)

	resp, err := client.GetForecast(context.Background(), ForecastRequest{Latitude: 39.1857, Longitude: -78.1633})
	if err != nil {
		t.Fatal(err)
	}

	if *resp.Current.Temperature2m != 31.4 {
		t.Errorf("Temperature = %v; want 31.4",
			resp.Current.Temperature2m)
	}
}

func TestGetForecastHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
	}))
	defer server.Close()

	client := New(server.URL)
	if _, err := client.GetForecast(context.Background(), ForecastRequest{}); err == nil {
		t.Fatal("expected an error for an unsuccessful HTTP response")
	}
}
