package calendar

import (
	"context"
	"fmt"
	"sync"
	"time"
)

type cacheKey struct {
	start time.Time
	end   time.Time
}

type cacheEntry struct {
	snapshot  *Snapshot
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
		ttl:      time.Minute * 5,
	}
}

func (s *Service) GetCalendars(ctx context.Context, start, end time.Time) (*Snapshot, error) {
	key := cacheKey{start: start, end: end}

	s.mu.Lock()
	entry, ok := s.cache[key]
	defer s.mu.Unlock()

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if ok && time.Since(entry.fetchedAt) < s.ttl {
		return entry.snapshot, nil
	}

	snapshot, err := s.fetch(ctx, start, end)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}

		if !ok {
			return nil, err
		}

		stale := *entry.snapshot
		stale.Stale = true
		return &stale, nil
	}

	fetchedAt := time.Now()
	snapshot.FetchedAt = fetchedAt
	snapshot.Stale = false

	s.cache[key] = cacheEntry{
		snapshot:  snapshot,
		fetchedAt: fetchedAt,
	}

	return snapshot, nil
}

func (s *Service) fetch(ctx context.Context, start, end time.Time) (*Snapshot, error) {
	calendars, err := s.provider.GetCalendars(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch calendars: %w", err)
	}

	for i := range calendars {
		events, err := s.provider.GetEvents(ctx, calendars[i].ID, start, end)
		if err != nil {
			return nil, fmt.Errorf("failed to fetch events for %q: %w", calendars[i].Name, err)
		}
		calendars[i].Events = events
	}

	return &Snapshot{
		Calendars: calendars,
	}, nil
}
