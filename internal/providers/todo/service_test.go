package todo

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

func (p *fakeProvider) GetToday(ctx context.Context, date time.Time) ([]Project, error) {
	p.calls++
	if p.err != nil {
		return nil, p.err
	}
	return []Project{{ID: "p1", Name: "Personal", Tasks: []Task{{ID: "t1", Title: "Laundry"}}}}, nil
}

func TestGetTasksCache(t *testing.T) {
	p := &fakeProvider{}
	s := NewService(p)
	ctx := context.Background()

	first, err := s.GetTasks(ctx)
	if err != nil {
		t.Fatal(err)
	}
	second, err := s.GetTasks(ctx)
	if err != nil || p.calls != 1 || first != second {
		t.Fatalf("expected cached snapshot: calls=%d, err=%v", p.calls, err)
	}

	s.cache.fetchedAt = time.Now().Add(-2 * s.ttl)
	p.err = errors.New("database unavailable")
	stale, err := s.GetTasks(ctx)
	if err != nil || stale == nil || !stale.Stale || first.Stale || !stale.FetchedAt.Equal(first.FetchedAt) {
		t.Fatalf("expected stale copy of original snapshot, got %+v, err=%v", stale, err)
	}

	s.cache.date = "2000-01-01"
	if _, err := s.GetTasks(ctx); err == nil {
		t.Fatal("expected error rather than yesterday's tasks")
	}
}
