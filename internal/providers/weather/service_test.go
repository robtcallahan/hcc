package weather

import (
	"context"
	"errors"
	"testing"
	"time"
)

type fakeProvider struct {
	calls int
	err   error
}

func (p *fakeProvider) GetWeather(ctx context.Context, lat, lon float64) (*Forecast, error) {
	p.calls++

	if p.err != nil {
		return nil, p.err
	}

	return &Forecast{}, nil
}

func TestServiceCache(t *testing.T) {
	provider := &fakeProvider{}
	service := NewService(provider)
	ctx := context.Background()

	first, err := service.GetForecast(ctx, 39, -78)
	if err != nil {
		t.Fatal(err)
	}

	second, err := service.GetForecast(ctx, 39, -78)
	if err != nil {
		t.Fatal(err)
	}

	if provider.calls != 1 {
		t.Errorf("Provider calls = %d; want 1", provider.calls)
	}

	if first != second {
		t.Error("Expected the cached forecast")
	}

	// A different location requires another forecast.
	_, err = service.GetForecast(ctx, 40, -79)
	if err != nil {
		t.Fatal(err)
	}

	if provider.calls != 2 {
		t.Errorf("Provider calls = %d; want 2", provider.calls)
	}
}

func TestServiceExpiredCache(t *testing.T) {
	provider := &fakeProvider{}
	service := NewService(provider)
	ctx := context.Background()

	_, err := service.GetForecast(ctx, 39, -78)
	if err != nil {
		t.Fatal(err)
	}

	key := cacheKey{lat: 39, lon: -78}
	entry := service.cache[key]
	entry.fetchedAt = time.Now().Add(-11 * time.Minute)
	service.cache[key] = entry

	_, err = service.GetForecast(ctx, 39, -78)
	if err != nil {
		t.Fatal(err)
	}

	if provider.calls != 2 {
		t.Errorf("Provider calls = %d; want 2", provider.calls)
	}
}

func TestServiceStaleForecast(t *testing.T) {
	provider := &fakeProvider{}
	service := NewService(provider)
	ctx := context.Background()

	original, err := service.GetForecast(ctx, 39, -78)
	if err != nil {
		t.Fatal(err)
	}

	key := cacheKey{lat: 39, lon: -78}
	entry := service.cache[key]
	entry.fetchedAt = time.Now().Add(-11 * time.Minute)
	service.cache[key] = entry

	provider.err = errors.New("provider unavailable")

	got, err := service.GetForecast(ctx, 39, -78)
	if err != nil {
		t.Fatal(err)
	}

	if got == nil {
		t.Fatal("Expected a stale forecast")
	}

	if !got.Stale {
		t.Error("Expected forecast to be marked stale")
	}

	if !got.FetchedAt.Equal(original.FetchedAt) {
		t.Error("Expected original retrieval time")
	}

	if original.Stale {
		t.Error("Original cached forecast was modified")
	}

	if provider.calls != 3 {
		t.Errorf("Provider calls = %d; want 3", provider.calls)
	}
}

func TestServiceUnavailable(t *testing.T) {
	provider := &fakeProvider{
		err: errors.New("provider unavailable"),
	}

	service := NewService(provider)

	got, err := service.GetForecast(context.Background(), 39, -78)

	if err == nil {
		t.Error("Expected provider error")
	}

	if got != nil {
		t.Error("Expected nil forecast")
	}

	if provider.calls != 2 {
		t.Errorf("Provider calls = %d; want 2", provider.calls)
	}
}
