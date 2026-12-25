package openmeteo

import (
	"context"

	"github.com/robtcallahan/hcc/internal/providers/weather"
	openmeteoclient "github.com/robtcallahan/hcc/pkg/openmeteo"
)

var _ weather.Provider = (*Provider)(nil)

type Provider struct {
	client *openmeteoclient.Client
}

func New() *Provider {
	return &Provider{
		client: openmeteoclient.New(openmeteoclient.ForecastURL),
	}
}

func (p *Provider) GetWeather(ctx context.Context, lat, lon float64) (*weather.Forecast, error) {
	request := openmeteoclient.ForecastRequest{
		Latitude:          lat,
		Longitude:         lon,
		Current:           []string{"temperature_2m", "relative_humidity_2m", "weather_code", "wind_speed_10m", "wind_direction_10m", "is_day"},
		Hourly:            []string{"temperature_2m", "precipitation_probability", "precipitation"},
		Daily:             []string{"temperature_2m_max", "temperature_2m_min", "weather_code", "sunrise", "sunset", "precipitation_sum"},
		Timezone:          "America/New_York",
		ForecastDays:      7,
		TemperatureUnit:   "fahrenheit",
		WindSpeedUnit:     "mph",
		PrecipitationUnit: "inch",
	}

	resp, err := p.client.GetForecast(ctx, request)
	if err != nil {
		return nil, err
	}

	return normalizeResponse(resp)
}
