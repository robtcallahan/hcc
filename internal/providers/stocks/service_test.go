package stocks

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"
)

type fakeProvider struct {
	quoteCalls  []string
	seriesCalls []TimeSeriesRequest
	quoteErr    error
	seriesErr   error
	noData      bool
	cancel      context.CancelFunc
}

func (p *fakeProvider) GetQuote(ctx context.Context, symbol string) (*Quote, error) {
	p.quoteCalls = append(p.quoteCalls, symbol)
	if p.cancel != nil {
		p.cancel()
	}
	if p.quoteErr != nil || p.noData {
		return nil, p.quoteErr
	}
	return &Quote{Symbol: symbol}, nil
}

func (p *fakeProvider) GetTimeSeries(ctx context.Context, request TimeSeriesRequest) (*TimeSeries, error) {
	p.seriesCalls = append(p.seriesCalls, request)
	if p.cancel != nil {
		p.cancel()
	}
	if p.seriesErr != nil || p.noData {
		return nil, p.seriesErr
	}
	return &TimeSeries{
		Symbol:   request.Symbol,
		Interval: request.Interval,
	}, nil
}

func TestServiceQuoteCache(t *testing.T) {
	provider := &fakeProvider{}
	service := NewService(provider)
	ctx := context.Background()

	first, err := service.GetQuote(ctx, " crwd ")
	if err != nil {
		t.Fatal(err)
	}
	second, err := service.GetQuote(ctx, "CRWD")
	if err != nil {
		t.Fatal(err)
	}

	if len(provider.quoteCalls) != 1 || provider.quoteCalls[0] != "CRWD" {
		t.Errorf("Quote calls = %v; want [CRWD]", provider.quoteCalls)
	}
	if first.Quote.Symbol != "CRWD" || first.Stale || first.FetchedAt.IsZero() {
		t.Errorf("Unexpected snapshot: %+v", first)
	}
	if second.Quote != first.Quote || !second.FetchedAt.Equal(first.FetchedAt) || second.Stale {
		t.Error("Expected the original, fresh cached quote")
	}

	_, err = service.GetQuote(ctx, "DIA")
	if err != nil {
		t.Fatal(err)
	}
	if len(provider.quoteCalls) != 2 {
		t.Errorf("Quote calls = %d; want 2", len(provider.quoteCalls))
	}
}

func TestServiceTimeSeriesCache(t *testing.T) {
	provider := &fakeProvider{}
	service := NewService(provider)
	ctx := context.Background()

	start := time.Date(2026, 12, 29, 14, 30, 0, 0, time.UTC)
	end := start.Add(6*time.Hour + 30*time.Minute)
	request := TimeSeriesRequest{
		Symbol:     "CRWD",
		Interval:   FiveMinutes,
		OutputSize: 78,
		StartDate:  start,
		EndDate:    end,
	}

	first, err := service.GetTimeSeries(ctx, request)
	if err != nil {
		t.Fatal(err)
	}
	equivalent := request
	loc := time.FixedZone("ET", -5*60*60)
	equivalent.StartDate = start.In(loc)
	equivalent.EndDate = end.In(loc)
	second, err := service.GetTimeSeries(ctx, equivalent)
	if err != nil {
		t.Fatal(err)
	}

	if len(provider.seriesCalls) != 1 {
		t.Errorf("Time series calls = %d; want 1", len(provider.seriesCalls))
	}
	if second.TimeSeries != first.TimeSeries || !second.FetchedAt.Equal(first.FetchedAt) || second.Stale {
		t.Error("Equivalent requests should share a fresh cache entry")
	}
	if first.TimeSeries.Symbol != "CRWD" || first.TimeSeries.Interval != FiveMinutes {
		t.Errorf("Unexpected time series: %+v", first.TimeSeries)
	}

	// Every request field must be represented in the cache key.
	variants := []TimeSeriesRequest{request, request, request, request, request}
	variants[0].Symbol = "DIA"
	variants[1].Interval = OneDay
	variants[2].OutputSize = 24
	variants[3].StartDate = start.Add(-time.Hour)
	variants[4].EndDate = end.Add(time.Hour)

	for _, variant := range variants {
		if _, err := service.GetTimeSeries(ctx, variant); err != nil {
			t.Fatal(err)
		}
	}
	if len(provider.seriesCalls) != 6 {
		t.Errorf("Time series calls = %d; want 6", len(provider.seriesCalls))
	}
	// A quote for the same symbol uses a separate cache.
	if _, err := service.GetQuote(ctx, request.Symbol); err != nil {
		t.Fatal(err)
	}
	if len(provider.quoteCalls) != 1 {
		t.Error("A time series should not satisfy a quote request")
	}
}

func TestServiceTimeSeriesDefaults(t *testing.T) {
	provider := &fakeProvider{}
	service := NewService(provider)

	_, err := service.GetTimeSeries(context.Background(), TimeSeriesRequest{Symbol: " crwd "})
	if err != nil {
		t.Fatal(err)
	}
	want := TimeSeriesRequest{
		Symbol:     "CRWD",
		Interval:   FiveMinutes,
		OutputSize: 78,
	}
	if len(provider.seriesCalls) != 1 || provider.seriesCalls[0] != want {
		t.Errorf("Provider requests = %v; want [%+v]", provider.seriesCalls, want)
	}

	if _, err := service.GetTimeSeries(context.Background(), want); err != nil {
		t.Fatal(err)
	}
	if len(provider.seriesCalls) != 1 {
		t.Error("Explicit defaults should share the same cache key")
	}
}

func TestServiceExpiredCache(t *testing.T) {
	provider := &fakeProvider{}
	service := NewService(provider)
	ctx := context.Background()
	request := TimeSeriesRequest{Symbol: "CRWD"}

	firstQuote, err := service.GetQuote(ctx, "CRWD")
	if err != nil {
		t.Fatal(err)
	}
	firstSeries, err := service.GetTimeSeries(ctx, request)
	if err != nil {
		t.Fatal(err)
	}

	// Force expiry without sleeping or modifying the original fetch time.
	service.quotes.ttl = 0
	service.timeSeries.ttl = 0
	quote, err := service.GetQuote(ctx, "CRWD")
	if err != nil {
		t.Fatal(err)
	}
	series, err := service.GetTimeSeries(ctx, request)
	if err != nil {
		t.Fatal(err)
	}

	if len(provider.quoteCalls) != 2 || len(provider.seriesCalls) != 2 {
		t.Error("Expected both expired entries to be refreshed")
	}
	if quote.Stale || quote.Quote == firstQuote.Quote || quote.FetchedAt.Before(firstQuote.FetchedAt) {
		t.Error("Expected a newly fetched quote")
	}
	if series.Stale || series.TimeSeries == firstSeries.TimeSeries || series.FetchedAt.Before(firstSeries.FetchedAt) {
		t.Error("Expected a newly fetched time series")
	}
}

func TestServiceStaleSnapshots(t *testing.T) {
	provider := &fakeProvider{}
	service := NewService(provider)
	ctx := context.Background()
	request := TimeSeriesRequest{Symbol: "CRWD"}

	firstQuote, err := service.GetQuote(ctx, "CRWD")
	if err != nil {
		t.Fatal(err)
	}
	firstSeries, err := service.GetTimeSeries(ctx, request)
	if err != nil {
		t.Fatal(err)
	}

	service.quotes.ttl = 0
	service.timeSeries.ttl = 0
	provider.quoteErr = errors.New("quote unavailable")
	provider.seriesErr = errors.New("series unavailable")

	quote, err := service.GetQuote(ctx, "CRWD")
	if err != nil {
		t.Fatal(err)
	}
	series, err := service.GetTimeSeries(ctx, request)
	if err != nil {
		t.Fatal(err)
	}

	if !quote.Stale || quote.Quote != firstQuote.Quote || !quote.FetchedAt.Equal(firstQuote.FetchedAt) {
		t.Error("Expected stale quote with original data and fetch time")
	}
	if !series.Stale || series.TimeSeries != firstSeries.TimeSeries || !series.FetchedAt.Equal(firstSeries.FetchedAt) {
		t.Error("Expected stale time series with original data and fetch time")
	}
	if firstQuote.Stale || firstSeries.Stale {
		t.Error("Original snapshots should not be modified")
	}

	// Stale data for one symbol must never be returned for another.
	if got, err := service.GetQuote(ctx, "DIA"); got != nil || !errors.Is(err, provider.quoteErr) {
		t.Errorf("Uncached quote = %v, %v; want nil and provider error", got, err)
	}
	if got, err := service.GetTimeSeries(ctx, TimeSeriesRequest{Symbol: "DIA"}); got != nil || !errors.Is(err, provider.seriesErr) {
		t.Errorf("Uncached series = %v, %v; want nil and provider error", got, err)
	}

	// A subsequent successful refresh clears the stale flag.
	provider.quoteErr = nil
	provider.seriesErr = nil
	quote, err = service.GetQuote(ctx, "CRWD")
	if err != nil || quote == nil || quote.Stale {
		t.Fatalf("Expected fresh quote after recovery: %v, %v", quote, err)
	}
	series, err = service.GetTimeSeries(ctx, request)
	if err != nil || series == nil || series.Stale {
		t.Fatalf("Expected fresh series after recovery: %v, %v", series, err)
	}
}

func TestServiceInvalidRequests(t *testing.T) {
	provider := &fakeProvider{}
	service := NewService(provider)
	ctx := context.Background()

	if got, err := service.GetQuote(ctx, " "); got != nil || err == nil {
		t.Error("Expected empty quote symbol to be rejected")
	}

	tests := []TimeSeriesRequest{
		{},
		{Symbol: "CRWD", OutputSize: -1},
		{
			Symbol:    "CRWD",
			StartDate: time.Date(2026, 12, 29, 0, 0, 0, 0, time.UTC),
			EndDate:   time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC),
		},
	}
	for _, request := range tests {
		if got, err := service.GetTimeSeries(ctx, request); got != nil || err == nil {
			t.Errorf("Invalid request accepted: %+v", request)
		}
	}
	if len(provider.quoteCalls) != 0 || len(provider.seriesCalls) != 0 {
		t.Error("Invalid requests should not reach the provider")
	}
}

func TestServiceNilProviderResponses(t *testing.T) {
	service := NewService(&fakeProvider{noData: true})
	ctx := context.Background()

	if got, err := service.GetQuote(ctx, "CRWD"); got != nil || err == nil {
		t.Error("Expected an error for a nil quote")
	}
	if got, err := service.GetTimeSeries(ctx, TimeSeriesRequest{Symbol: "CRWD"}); got != nil || err == nil {
		t.Error("Expected an error for a nil time series")
	}
}

func TestServiceCancelledContext(t *testing.T) {
	provider := &fakeProvider{}
	service := NewService(provider)
	request := TimeSeriesRequest{Symbol: "CRWD"}

	if _, err := service.GetQuote(context.Background(), "CRWD"); err != nil {
		t.Fatal(err)
	}
	if _, err := service.GetTimeSeries(context.Background(), request); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if got, err := service.GetQuote(ctx, "CRWD"); got != nil || !errors.Is(err, context.Canceled) {
		t.Errorf("Expected cancellation instead of cached quote: %v, %v", got, err)
	}
	if got, err := service.GetTimeSeries(ctx, request); got != nil || !errors.Is(err, context.Canceled) {
		t.Errorf("Expected cancellation instead of cached series: %v, %v", got, err)
	}
	if len(provider.quoteCalls) != 1 || len(provider.seriesCalls) != 1 {
		t.Error("Cancelled requests should not reach the provider")
	}

	// Cancellation during a refresh must not be masked by stale data.
	service.quotes.ttl = 0
	ctx, cancel = context.WithCancel(context.Background())
	defer cancel()
	provider.cancel = cancel

	if got, err := service.GetQuote(ctx, "CRWD"); got != nil || !errors.Is(err, context.Canceled) {
		t.Errorf("Expected cancellation during refresh: %v, %v", got, err)
	}
}

func TestServiceConcurrentQuoteRequests(t *testing.T) {
	provider := &fakeProvider{}
	service := NewService(provider)

	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got, err := service.GetQuote(context.Background(), "CRWD")
			if err != nil || got == nil || got.Quote.Symbol != "CRWD" {
				t.Errorf("Unexpected concurrent result: %v, %v", got, err)
			}
		}()
	}
	wg.Wait()

	if len(provider.quoteCalls) != 1 {
		t.Errorf("Concurrent requests produced %d provider calls; want 1", len(provider.quoteCalls))
	}
}

func TestServiceCacheBound(t *testing.T) {
	provider := &fakeProvider{}
	service := NewService(provider)
	ctx := context.Background()

	if _, err := service.GetQuote(ctx, "OLDEST"); err != nil {
		t.Fatal(err)
	}
	entry := service.quotes.entries["OLDEST"]
	entry.fetchedAt = time.Now().Add(-time.Hour)
	service.quotes.entries["OLDEST"] = entry

	for i := 0; i < maxCacheEntries; i++ {
		if _, err := service.GetQuote(ctx, fmt.Sprintf("SYM%d", i)); err != nil {
			t.Fatal(err)
		}
	}
	if len(service.quotes.entries) != maxCacheEntries {
		t.Errorf("Cache size = %d; want %d", len(service.quotes.entries), maxCacheEntries)
	}
	if _, ok := service.quotes.entries["OLDEST"]; ok {
		t.Error("Expected oldest cache entry to be evicted")
	}
}
