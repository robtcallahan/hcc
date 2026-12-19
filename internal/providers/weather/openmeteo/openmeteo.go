package openmeteo

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/robtcallahan/hcc/internal/providers/weather"
)

const forecastURL = "https://api.open-meteo.com/v1/forecast"

var _ weather.Provider = (*Provider)(nil)

type Provider struct {
	client   *http.Client
	endpoint string
}

func New() *Provider {
	return &Provider{
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
		endpoint: forecastURL,
	}
}

func (p *Provider) GetWeather(ctx context.Context, lat, lon float64) (*weather.Forecast, error) {
	resp, err := p.fetch(ctx, lat, lon)
	if err != nil {
		return nil, err
	}

	return normalizeResponse(resp)
}

func (p *Provider) buildURL(latitude, longitude float64) (string, error) {
	u, err := url.Parse(p.endpoint)
	if err != nil {
		return "", err
	}

	q := u.Query()

	q.Set("latitude", strconv.FormatFloat(latitude, 'f', -1, 64))
	q.Set("longitude", strconv.FormatFloat(longitude, 'f', -1, 64))

	q.Set("current", "temperature_2m,relative_humidity_2m,weather_code,wind_speed_10m,wind_direction_10m,is_day")
	q.Set("hourly", "temperature_2m,precipitation_probability,precipitation")
	q.Set("daily", "temperature_2m_max,temperature_2m_min,weather_code,sunrise,sunset,precipitation_sum")

	q.Set("timezone", "America/New_York")
	q.Set("forecast_days", "7")
	q.Set("temperature_unit", "fahrenheit")
	q.Set("wind_speed_unit", "mph")
	q.Set("precipitation_unit", "inch")

	u.RawQuery = q.Encode()

	return u.String(), nil
}

func (p *Provider) fetch(ctx context.Context, latitude, longitude float64) (response, error) {
	var result response

	endpoint, err := p.buildURL(latitude, longitude)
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

	resp, err := p.client.Do(req)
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
