package openmeteo

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	openmeteoclient "github.com/robtcallahan/hcc/pkg/openmeteo"
)

func TestGetWeather(t *testing.T) {
	data, err := os.ReadFile("testdata/weather-response.json")
	if err != nil {
		t.Fatal(err)
	}

	wantQuery := map[string]string{
		"latitude":           "39.1857",
		"longitude":          "-78.1633",
		"current":            "temperature_2m,relative_humidity_2m,weather_code,wind_speed_10m,wind_direction_10m,is_day",
		"hourly":             "temperature_2m,precipitation_probability,precipitation",
		"daily":              "temperature_2m_max,temperature_2m_min,weather_code,sunrise,sunset,precipitation_sum",
		"timezone":           "America/New_York",
		"forecast_days":      "7",
		"temperature_unit":   "fahrenheit",
		"wind_speed_unit":    "mph",
		"precipitation_unit": "inch",
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("Method = %q; want GET", r.Method)
		}
		for key, want := range wantQuery {
			if got := r.URL.Query().Get(key); got != want {
				t.Errorf("Query %s = %q; want %q", key, got, want)
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(data)
	}))
	defer server.Close()

	provider := &Provider{client: openmeteoclient.New(server.URL)}
	forecast, err := provider.GetWeather(context.Background(), 39.1857, -78.1633)
	if err != nil {
		t.Fatal(err)
	}
	if forecast.Current == nil || forecast.Current.Temperature == nil || *forecast.Current.Temperature != 31.4 {
		t.Fatalf("Unexpected current forecast: %+v", forecast.Current)
	}
	if len(forecast.Daily) != 7 || len(forecast.Hourly) != 7*24 {
		t.Errorf("Unexpected forecast lengths: daily=%d, hourly=%d", len(forecast.Daily), len(forecast.Hourly))
	}
}
