package weather

import (
	"context"
	"sync"
	"time"
)

type cacheKey struct {
	lat float64
	lon float64
}

type cacheEntry struct {
	forecast  *Forecast
	fetchedAt time.Time
}

type Service struct {
	provider Provider
	cache    map[cacheKey]cacheEntry
	ttl      time.Duration
	mu       sync.Mutex
}

func NewService(provider Provider) *Service {
	return &Service{
		provider: provider,
		cache:    make(map[cacheKey]cacheEntry),
		ttl:      time.Minute * 10,
	}
}

func (s *Service) GetForecast(ctx context.Context, lat, lon float64) (*Forecast, error) {
	key := cacheKey{lat: lat, lon: lon}

	s.mu.Lock()
	entry, ok := s.cache[key]
	s.mu.Unlock()

	if ok && time.Since(entry.fetchedAt) < s.ttl {
		return entry.forecast, nil
	}

	forecast, err := s.fetchWithRetry(ctx, lat, lon)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}

		if !ok {
			return nil, err
		}

		stale := *entry.forecast
		stale.Stale = true
		return &stale, nil
	}

	fetchedAt := time.Now()
	forecast.FetchedAt = fetchedAt
	forecast.Stale = false

	s.mu.Lock()
	s.cache[key] = cacheEntry{
		forecast:  forecast,
		fetchedAt: fetchedAt,
	}
	s.mu.Unlock()

	return forecast, nil
}

func (s *Service) fetchWithRetry(ctx context.Context, lat, lon float64) (*Forecast, error) {
	forecast, err := s.provider.GetWeather(ctx, lat, lon)
	if err == nil {
		return forecast, nil
	}
	select {
	case <-time.After(3 * time.Second):
		return s.provider.GetWeather(ctx, lat, lon)
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}
