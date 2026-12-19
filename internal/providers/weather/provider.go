package weather

import "context"

type Provider interface {
	GetWeather(ctx context.Context, lat, lon float64) (*Forecast, error)
}
