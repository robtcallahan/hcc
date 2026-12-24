package todo

import (
	"context"
	"fmt"
	"sync"
	"time"
)

type cacheEntry struct {
	snapshot  *Snapshot
	date      string
	fetchedAt time.Time
}

type Snapshot struct {
	Projects  []Project `json:"projects"`
	FetchedAt time.Time `json:"fetchedAt"`
	Stale     bool      `json:"stale"`
}

type Service struct {
	provider Provider
	cache    cacheEntry
	ttl      time.Duration
	mu       sync.Mutex
}

func NewService(provider Provider) *Service {
	return &Service{
		provider: provider,
		ttl:      time.Minute * 5,
	}
}

func (s *Service) GetTasks(ctx context.Context) (*Snapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	now := time.Now()
	today := now.Format("2006-01-02")

	if s.cache.snapshot != nil && s.cache.date == today && time.Since(s.cache.fetchedAt) < s.ttl {
		return s.cache.snapshot, nil
	}

	projects, err := s.provider.GetToday(ctx, now)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}

		if s.cache.snapshot == nil || s.cache.date != today {
			return nil, fmt.Errorf("failed to fetch tasks: %w", err)
		}

		stale := *s.cache.snapshot
		stale.Stale = true
		return &stale, nil
	}

	fetchedAt := time.Now()

	snapshot := &Snapshot{
		Projects:  projects,
		FetchedAt: fetchedAt,
		Stale:     false,
	}

	s.cache = cacheEntry{
		snapshot:  snapshot,
		date:      today,
		fetchedAt: fetchedAt,
	}

	return snapshot, nil
}
