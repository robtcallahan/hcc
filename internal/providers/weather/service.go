package weather

import "context"

type Service struct {
	provider Provider
}

func NewService(provider Provider) *Service {
	return &Service{
		provider: provider,
	}
}

func (s *Service) GetForecast(ctx context.Context, lat, lon float64) (*Forecast, error) {
	return s.provider.GetWeather(ctx, lat, lon)
}
