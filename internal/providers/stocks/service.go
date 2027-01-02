package stocks

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"
)

const (
	defaultQuoteTTL      = 15 * time.Minute
	defaultTimeSeriesTTL = 15 * time.Minute
	defaultOutputSize    = 78 // Five-minute intervals in a regular US trading session.
	maxCacheEntries      = 128
)

type QuoteSnapshot struct {
	Quote     *Quote    `json:"quote"`
	FetchedAt time.Time `json:"fetchedAt"`
	Stale     bool      `json:"stale"`
}

type TimeSeriesSnapshot struct {
	TimeSeries *TimeSeries `json:"timeSeries"`
	FetchedAt  time.Time   `json:"fetchedAt"`
	Stale      bool        `json:"stale"`
}

type Service struct {
	provider   Provider
	quotes     cache[string, Quote]
	timeSeries cache[TimeSeriesRequest, TimeSeries]
}

func NewService(provider Provider) *Service {
	return &Service{
		provider: provider,
		quotes: cache[string, Quote]{
			entries: make(map[string]cacheEntry[Quote]),
			ttl:     defaultQuoteTTL,
		},
		timeSeries: cache[TimeSeriesRequest, TimeSeries]{
			entries: make(map[TimeSeriesRequest]cacheEntry[TimeSeries]),
			ttl:     defaultTimeSeriesTTL,
		},
	}
}

func (s *Service) GetQuote(ctx context.Context, symbol string) (*QuoteSnapshot, error) {
	symbol = strings.ToUpper(strings.TrimSpace(symbol))
	if symbol == "" {
		return nil, fmt.Errorf("stock symbol is required")
	}

	entry, stale, err := s.quotes.get(ctx, symbol, func() (*Quote, error) {
		return s.provider.GetQuote(ctx, symbol)
	})
	if err != nil {
		return nil, fmt.Errorf("fetch quote for %q: %w", symbol, err)
	}

	return &QuoteSnapshot{
		Quote:     entry.value,
		FetchedAt: entry.fetchedAt,
		Stale:     stale,
	}, nil
}

func (s *Service) GetTimeSeries(ctx context.Context, request TimeSeriesRequest) (*TimeSeriesSnapshot, error) {
	request.Symbol = strings.ToUpper(strings.TrimSpace(request.Symbol))
	if request.Symbol == "" {
		return nil, fmt.Errorf("stock symbol is required")
	}
	if request.Interval == "" {
		request.Interval = FiveMinutes
	}
	if request.OutputSize < 0 {
		return nil, fmt.Errorf("output size cannot be negative")
	}
	if request.OutputSize == 0 {
		request.OutputSize = defaultOutputSize
	}
	if !request.StartDate.IsZero() && !request.EndDate.IsZero() &&
		request.EndDate.Before(request.StartDate) {
		return nil, fmt.Errorf("end date cannot precede start date")
	}

	// Canonicalize instants so equivalent dates in different timezones share a key.
	key := request
	key.StartDate = key.StartDate.UTC()
	key.EndDate = key.EndDate.UTC()

	entry, stale, err := s.timeSeries.get(ctx, key, func() (*TimeSeries, error) {
		return s.provider.GetTimeSeries(ctx, request)
	})
	if err != nil {
		return nil, fmt.Errorf("fetch time series for %q: %w", request.Symbol, err)
	}

	return &TimeSeriesSnapshot{
		TimeSeries: entry.value,
		FetchedAt:  entry.fetchedAt,
		Stale:      stale,
	}, nil
}

// Both stock operations use the same caching policy, but have distinct
// key and response types. K must be comparable because it is a map key.
type cacheEntry[T any] struct {
	value     *T
	fetchedAt time.Time
}

type cache[K comparable, T any] struct {
	mu      sync.Mutex
	entries map[K]cacheEntry[T]
	ttl     time.Duration
}

// Cache data is read-only after retrieval. Serialize refreshes within each
// cache to avoid duplicate requests when several widgets refresh together.
func (c *cache[K, T]) get(ctx context.Context, key K, fetch func() (*T, error)) (cacheEntry[T], bool, error) {
	if err := ctx.Err(); err != nil {
		return cacheEntry[T]{}, false, err
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if err := ctx.Err(); err != nil {
		return cacheEntry[T]{}, false, err
	}

	entry, ok := c.entries[key]
	if ok && time.Since(entry.fetchedAt) < c.ttl {
		return entry, false, nil
	}

	value, err := fetch()
	if ctx.Err() != nil {
		return cacheEntry[T]{}, false, ctx.Err()
	}
	if err == nil && value == nil {
		err = fmt.Errorf("provider returned no data")
	}
	if err != nil {
		if ok {
			// A failed refresh must not change the original fetch time.
			return entry, true, nil
		}
		return cacheEntry[T]{}, false, err
	}

	// Requests can include a moving date range; bound the number of keys.
	if !ok && len(c.entries) >= maxCacheEntries {
		c.evictOldest()
	}

	entry = cacheEntry[T]{
		value:     value,
		fetchedAt: time.Now(),
	}
	c.entries[key] = entry

	return entry, false, nil
}

// Caller must hold c.mu.
func (c *cache[K, T]) evictOldest() {
	var oldest K
	var oldestTime time.Time
	found := false
	for key, entry := range c.entries {
		if !found || entry.fetchedAt.Before(oldestTime) {
			oldest = key
			oldestTime = entry.fetchedAt
			found = true
		}
	}
	if found {
		delete(c.entries, oldest)
	}
}
