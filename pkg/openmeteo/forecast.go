package openmeteo

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// ForecastRequest describes the Open-Meteo forecast parameters.
// Optional fields may be omitted to use the API's defaults.
type ForecastRequest struct {
	Latitude          float64
	Longitude         float64
	Current           []string
	Hourly            []string
	Daily             []string
	Timezone          string
	ForecastDays      int
	TemperatureUnit   string
	WindSpeedUnit     string
	PrecipitationUnit string
}

func (c *Client) buildURL(request ForecastRequest) (string, error) {
	u, err := url.Parse(c.endpoint)
	if err != nil {
		return "", err
	}

	q := u.Query()
	q.Set("latitude", strconv.FormatFloat(request.Latitude, 'f', -1, 64))
	q.Set("longitude", strconv.FormatFloat(request.Longitude, 'f', -1, 64))

	if len(request.Current) > 0 {
		q.Set("current", strings.Join(request.Current, ","))
	}
	if len(request.Hourly) > 0 {
		q.Set("hourly", strings.Join(request.Hourly, ","))
	}
	if len(request.Daily) > 0 {
		q.Set("daily", strings.Join(request.Daily, ","))
	}
	if request.Timezone != "" {
		q.Set("timezone", request.Timezone)
	}
	if request.ForecastDays > 0 {
		q.Set("forecast_days", strconv.Itoa(request.ForecastDays))
	}
	if request.TemperatureUnit != "" {
		q.Set("temperature_unit", request.TemperatureUnit)
	}
	if request.WindSpeedUnit != "" {
		q.Set("wind_speed_unit", request.WindSpeedUnit)
	}
	if request.PrecipitationUnit != "" {
		q.Set("precipitation_unit", request.PrecipitationUnit)
	}

	u.RawQuery = q.Encode()
	return u.String(), nil
}

func (c *Client) GetForecast(ctx context.Context, request ForecastRequest) (Response, error) {
	var result Response

	endpoint, err := c.buildURL(request)
	if err != nil {
		return result, fmt.Errorf("build weather URL: %w", err)
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		endpoint,
		nil,
	)
	if err != nil {
		return result, fmt.Errorf("create weather request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return result, fmt.Errorf("fetch weather: %w", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return result, fmt.Errorf(
			"Open-Meteo returned HTTP %d",
			resp.StatusCode,
		)
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return result, fmt.Errorf("decode weather response: %w", err)
	}

	return result, nil
}
