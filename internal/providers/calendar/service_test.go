package calendar

import (
	"context"
	"errors"
	"testing"
	"time"
)

type testProvider struct {
	calendarContext context.Context
	eventContext    context.Context
}

func (p *testProvider) GetCalendars(ctx context.Context) ([]Calendar, error) {
	p.calendarContext = ctx
	return []Calendar{{ID: "calendar-1", Name: "Personal"}}, nil
}

func (p *testProvider) GetEvents(ctx context.Context, calendarID string, start, end time.Time) ([]Event, error) {
	p.eventContext = ctx
	return []Event{{ID: "event-1", Title: "Test event"}}, nil
}

func TestGetCalendarsPropagatesContext(t *testing.T) {
	provider := &testProvider{}
	service := NewService(provider)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	start := time.Now()
	end := start.AddDate(0, 1, 0)
	snapshot, err := service.GetCalendars(ctx, start, end)
	if err != nil {
		t.Fatal(err)
	}
	if provider.calendarContext != ctx || provider.eventContext != ctx {
		t.Fatal("request context was not propagated to the provider")
	}
	if len(snapshot.Calendars) != 1 || len(snapshot.Calendars[0].Events) != 1 {
		t.Fatalf("unexpected snapshot: %+v", snapshot)
	}

	cancel()
	if _, err := service.GetCalendars(ctx, start, end); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}
