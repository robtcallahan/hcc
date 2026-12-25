package openmeteo

import (
	"encoding/json"
	"os"
	"testing"
	"time"

	openmeteoclient "github.com/robtcallahan/hcc/pkg/openmeteo"
)

func TestNormalizeResponse(t *testing.T) {
	resp := loadResponse(t)
	got, err := normalizeResponse(resp)
	if err != nil {
		t.Fatalf("normalizeResponse: %v", err)
	}
	if got == nil {
		t.Fatalf("normalizeResponse returned nil")
	}
	if len(got.Warnings) > 0 {
		t.Fatalf("normalizeResponse got.Warningsings: %v", got.Warnings)
	}

	if got.Timezone != "America/New_York" {
		t.Errorf("Timezone = %q; want %q", got.Timezone, "America/New_York")
	}
	if got.Location.Latitude != resp.Latitude {
		t.Errorf("Location.Latitude = %v; want %v", got.Location.Latitude, resp.Latitude)
	}
	if got.Location.Longitude != resp.Longitude {
		t.Errorf("Longitude = %v; want %v", got.Location.Longitude, resp.Longitude)
	}
	if got.Current == nil {
		t.Fatalf("Current returned nil")
	}

	if len(got.Daily) != 7 {
		t.Errorf("len(Daily) = %v; want %v", len(got.Daily), 7)
	}
	if len(got.Hourly) != 7*24 {
		t.Errorf("len(Hourly) = %v; want %v", len(got.Hourly), 7*24)
	}
	if len(got.Warnings) != 0 {
		t.Errorf("len(got.Warningsings) = %v; want %v", len(got.Warnings), 0)
	}
}

func TestNormalizeCurrent(t *testing.T) {
	resp := loadResponse(t)
	got, err := normalizeResponse(resp)
	if err != nil {
		t.Fatalf("normalizeResponse: %v", err)
	}
	if got == nil {
		t.Fatalf("normalizeResponse returned nil")
	}
	if len(got.Warnings) > 0 {
		t.Fatalf("normalizeResponse got.Warningsings: %v", got.Warnings)
	}

	tz, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatalf("time.LoadLocation: %v", err)
	}

	if got.Current.Time.IsZero() {
		t.Fatal("Current Time is empty")
	}
	wantTime := time.Date(2026, time.December, 16, 23, 15, 0, 0, tz)
	if !got.Current.Time.Equal(wantTime) {
		t.Errorf("Current time = %v, want %v", got.Current.Time, wantTime)
	}

	if *got.Current.Temperature != *resp.Current.Temperature2m {
		t.Errorf("Current Temperature = %v; want %v", *got.Current.Temperature, resp.Current.Temperature2m)
	}
	if *got.Current.WeatherCondition != "clear_sky" {
		t.Errorf("Current Weather Condition = %v; want %v", *got.Current.WeatherCondition, "clear_sky")
	}
	if *got.Current.TimeOfDay != "Night" {
		t.Errorf("TimeOfDay = %v; want %v", *got.Current.TimeOfDay, "Night")
	}

}

func TestNormalizeDaily(t *testing.T) {
	resp := loadResponse(t)
	got, err := normalizeResponse(resp)
	if err != nil {
		t.Fatalf("normalizeResponse: %v", err)
	}
	if got == nil {
		t.Fatalf("normalizeResponse returned nil")
	}
	if len(got.Warnings) > 0 {
		t.Fatalf("normalizeResponse got.Warningsings: %v", got.Warnings)
	}

	tz, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatalf("time.LoadLocation: %v", err)
	}

	if len(got.Daily) != 7 {
		t.Errorf("len(Daily) = %v; want %v", len(got.Daily), 7)
	}

	// first day
	day := got.Daily[0]
	wantTime := time.Date(2026, time.December, 16, 0, 0, 0, 0, tz)
	if !day.Date.Equal(wantTime) {
		t.Errorf("Daily[0] Date = %v, want %v", day.Date, wantTime)
	}

	if day.WeatherCondition == nil {
		t.Error("Daily[0] WeatherCondition is empty")
	}
	if *day.WeatherCondition != "overcast" {
		t.Errorf("Daily[0] Weather Condition = %v; want %v", *day.WeatherCondition, "overcast")
	}

	if day.Sunrise == nil {
		t.Fatal("Daily[0] Sunrise is nil")
	}
	sunrise := time.Date(2026, time.December, 16, 7, 25, 0, 0, tz)
	if !day.Sunrise.Equal(sunrise) {
		t.Errorf("Daily[0] Sunrise = %v; want %v", day.Sunrise, sunrise)
	}

	if day.Sunset == nil {
		t.Fatal("Daily[0] Sunset is nil")
	}
	sunset := time.Date(2026, time.December, 16, 16, 51, 0, 0, tz)
	if !day.Sunset.Equal(sunset) {
		t.Errorf("Daily[0] Sunset = %v; want %v", day.Sunset, sunset)
	}

	// seventh day
	day = got.Daily[6]
	wantTime = time.Date(2026, time.December, 22, 0, 0, 0, 0, tz)
	if !day.Date.Equal(wantTime) {
		t.Errorf("Daily[6] Date = %v, want %v", day.Date, wantTime)
	}

	if day.WeatherCondition == nil {
		t.Error("Daily[6] WeatherCondition is empty")
	}
	if *day.WeatherCondition != "light_drizzle" {
		t.Errorf("Daily[6] Weather Condition = %v; want %v", *day.WeatherCondition, "light_drizzle")
	}

	if day.Sunrise == nil {
		t.Fatal("Daily[6] Sunrise is nil")
	}
	sunrise = time.Date(2026, time.December, 22, 7, 28, 0, 0, tz)
	if !day.Sunrise.Equal(sunrise) {
		t.Errorf("Daily[6] Sunrise = %v; want %v", day.Sunrise, sunrise)
	}

	if day.Sunset == nil {
		t.Fatal("Daily[6] Sunset is nil")
	}
	sunset = time.Date(2026, time.December, 22, 16, 53, 0, 0, tz)
	if !day.Sunset.Equal(sunset) {
		t.Errorf("Daily[6] Sunset = %v; want %v", day.Sunset, sunset)
	}
}

func TestNormalizeHourly(t *testing.T) {
	resp := loadResponse(t)
	got, err := normalizeResponse(resp)
	if err != nil {
		t.Fatalf("normalizeResponse: %v", err)
	}
	if got == nil {
		t.Fatalf("normalizeResponse returned nil")
	}
	if len(got.Warnings) > 0 {
		t.Fatalf("normalizeResponse got.Warningsings: %v", got.Warnings)
	}

	tz, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatalf("time.LoadLocation: %v", err)
	}

	if len(got.Hourly) != 7*24 {
		t.Errorf("len(Hourly) = %v; want %v", len(got.Hourly), 7*24)
	}

	// first hour
	hour := got.Hourly[0]
	wantTime := time.Date(2026, time.December, 16, 0, 0, 0, 0, tz)
	if !hour.Time.Equal(wantTime) {
		t.Errorf("Hourly[0] Time = %v, want %v", hour.Time, wantTime)
	}

	if hour.Temperature == nil {
		t.Fatal("Hourly[0] Temperature is nil")
	}
	if *hour.Temperature != 38.4 {
		t.Errorf("Hourly[0] Temperature = %v; want %v", *hour.Temperature, 38.4)
	}

	if hour.PrecipitationProbability == nil {
		t.Fatal("Hourly[0] PrecipitationProbability is nil")
	}
	if *hour.PrecipitationProbability != 4 {
		t.Errorf("Hourly[0] PrecipitationProbability = %v; want %v", *hour.PrecipitationProbability, 4)
	}

	if hour.PrecipitationAccumulation == nil {
		t.Fatal("Hourly[0] PrecipitationAccumulation is nil")
	}
	if *hour.PrecipitationAccumulation != 0 {
		t.Errorf("Hourly[0] PrecipitationAccumulation = %v; want %v", *hour.PrecipitationAccumulation, 0)
	}

	// last hour
	hour = got.Hourly[7*24-1]
	wantTime = time.Date(2026, time.December, 22, 23, 0, 0, 0, tz)
	if !hour.Time.Equal(wantTime) {
		t.Errorf("Hourly[7*24 - 1] Time = %v, want %v", hour.Time, wantTime)
	}

	if hour.Temperature == nil {
		t.Fatal("Hourly[7*24 - 1] Temperature is nil")
	}
	if *hour.Temperature != 46.4 {
		t.Errorf("Hourly[7*24 - 1] Temperature = %v; want %v", *hour.Temperature, 46.4)
	}

	if hour.PrecipitationProbability == nil {
		t.Fatal("Hourly[7*24 - 1] PrecipitationProbability is nil")
	}
	if *hour.PrecipitationProbability != 11 {
		t.Errorf("Hourly[7*24 - 1] PrecipitationProbability = %v; want %v", *hour.PrecipitationProbability, 11)
	}

	if hour.PrecipitationAccumulation == nil {
		t.Fatal("Hourly[7*24 - 1] PrecipitationAccumulation is nil")
	}
	if *hour.PrecipitationAccumulation != 0.008 {
		t.Errorf("Hourly[7*24 - 1] PrecipitationAccumulation = %v; want %v", *hour.PrecipitationAccumulation, 8)
	}
}

func TestNormalizeInvalidCurrentTime(t *testing.T) {
	resp := loadResponse(t)

	resp.Current.Time = "2026-12-16T01:"

	got, err := normalizeResponse(resp)

	if err == nil {
		t.Fatal("Expected error for invalid current time")
	}
	if got != nil {
		t.Errorf("Expected a nil forecast")
	}
}

func TestNormalizeInvalidHourlyTime(t *testing.T) {
	resp := loadResponse(t)

	resp.Hourly.Time[1] = "2026-12-16T01:"

	got, err := normalizeResponse(resp)

	if err != nil {
		t.Errorf("Expected no error for invalid hourly time: %v", err)
	}
	if got == nil {
		t.Error("Expected a non-nil forecast")
	}
	if len(got.Hourly) != 7*24-1 {
		t.Errorf("len(Hourly) = %v; want %v", len(got.Hourly), 7*24-1)
	}
	if *got.Hourly[1].Temperature != 36.8 {
		t.Errorf("Hourly[1].Temperature = %v; want %v", *got.Hourly[1].Temperature, 36.8)
	}
	if len(got.Warnings) != 1 {
		t.Errorf("len(got.Warnings) = %v; want %v", len(got.Warnings), 1)
		t.Logf("got.Warnings = %v", got.Warnings)
		t.Logf("got.Warnings = %v", got.Warnings)
	}
}

func TestNormalizeOptionalTime(t *testing.T) {
	tz, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatalf("time.LoadLocation: %v", err)
	}

	valid := "2026-12-16T07:25"
	invalid := "2026-12-16T07:"
	expected := time.Date(2026, time.December, 16, 7, 25, 0, 0, tz)

	tests := []struct {
		name    string
		input   *string
		want    *time.Time
		wantErr bool
	}{
		{
			name:  "valid timestamp",
			input: &valid,
			want:  &expected,
		},
		{
			name: "missing timestamp",
		},
		{
			name:    "malformed timestamp",
			input:   &invalid,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := normalizeOptionalTime(tt.input, tz)

			if (err != nil) != tt.wantErr {
				t.Errorf("error = %v; wantErr = %v", err, tt.wantErr)
			}

			if tt.want == nil {
				if got != nil {
					t.Errorf("got %v; want nil", got)
				}
				return
			}

			if got == nil {
				t.Fatal("Expected a non-nil timestamp")
			}

			if !got.Equal(*tt.want) {
				t.Errorf("got %v; want %v", got, tt.want)
			}
		})
	}
}

func TestNormalizeInvalidTimezone(t *testing.T) {
	resp := loadResponse(t)

	resp.Timezone = "Invalid/Timezone"

	got, err := normalizeResponse(resp)

	if err == nil {
		t.Error("Expected error for invalid timezone")
	}

	if got != nil {
		t.Error("Expected a nil forecast")
	}
}

func TestNormalizeMismatchedHourlyLengths(t *testing.T) {
	resp := loadResponse(t)

	resp.Hourly.Temperature2m =
		resp.Hourly.Temperature2m[:10]

	got, err := normalizeResponse(resp)

	if err == nil {
		t.Error("Expected error for mismatched hourly array lengths")
	}

	if got != nil {
		t.Error("Expected a nil forecast")
	}
}

func loadResponse(t *testing.T) openmeteoclient.Response {
	t.Helper()

	data, err := os.ReadFile("testdata/weather-response.json")
	if err != nil {
		t.Fatalf("Unable to read fixture: %v", err)
	}

	var resp openmeteoclient.Response

	if err := json.Unmarshal(data, &resp); err != nil {
		t.Fatalf("Unable to unmarshal response: %v", err)
	}

	return resp
}
