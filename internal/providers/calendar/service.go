package calendar

import (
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

type Snapshot struct {
	Calendars []Calendar `json:"calendars"`
	FetchedAt time.Time  `json:"fetchedAt"`
	Stale     bool       `json:"stale"`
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

func (s *Service) GetCalendars(start, end time.Time) (*Snapshot, error) {
	key := cacheKey{start: start, end: end}

	s.mu.Lock()
	entry, ok := s.cache[key]
	defer s.mu.Unlock()

	if ok && time.Since(entry.fetchedAt) < s.ttl {
		return entry.snapshot, nil
	}

	snapshot, err := s.fetch(start, end)
	if err != nil {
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

func (s *Service) fetch(start, end time.Time) (*Snapshot, error) {
	calendars, err := s.provider.GetCalendars()
	if err != nil {
		return nil, fmt.Errorf("failed to fetch calendars: %w", err)
	}

	for i := range calendars {
		events, err := s.provider.GetEvents(calendars[i].ID, start, end)
		if err != nil {
			return nil, fmt.Errorf("failed to fetch events for %q: %w", calendars[i].Name, err)
		}
		calendars[i].Events = events
	}

	return &Snapshot{
		Calendars: calendars,
	}, nil
}
