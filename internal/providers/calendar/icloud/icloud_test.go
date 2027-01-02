package icloud

import (
	"context"
	"errors"
	"net/url"
	"reflect"
	"testing"
	"time"

	"github.com/robtcallahan/hcc/internal/providers/calendar"
	"github.com/robtcallahan/hcc/pkg/caldav"
)

func TestNormalizeCalendars(t *testing.T) {
	u, err := url.Parse("https://example.test/calendars/personal/")
	if err != nil {
		t.Fatal(err)
	}
	got := normalizeCalendars([]caldav.Calendar{{URL: u, Name: "Personal", Color: "#123456"}})
	want := []calendar.Calendar{{ID: u.String(), Name: "Personal", Color: "#123456"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("calendars = %+v; want %+v", got, want)
	}
	if got := normalizeCalendars(nil); got == nil || len(got) != 0 {
		t.Errorf("expected non-nil empty calendars, got %#v", got)
	}
}

func TestNormalizeEvents(t *testing.T) {
	start := time.Date(2027, time.January, 2, 12, 0, 0, 0, time.UTC)
	end := start.Add(time.Hour)
	got := normalizeEvents([]caldav.Event{
		{UID: "one", Title: "Meeting", Notes: "Agenda", Location: "Office", Start: start, End: end},
		{UID: "recurring", RecurrenceID: "20270102T120000Z", Title: "Yoga", Start: start, End: end},
		{UID: "all-day", Title: "Holiday", AllDay: true, Start: start, End: start.AddDate(0, 0, 1)},
	})
	want := []calendar.Event{
		{ID: "one", Title: "Meeting", Notes: "Agenda", Location: "Office", Start: start, End: end},
		{ID: "recurring:20270102T120000Z", Title: "Yoga", Start: start, End: end},
		{ID: "all-day", Title: "Holiday", AllDay: true, Start: start, End: start.AddDate(0, 0, 1)},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("events = %+v; want %+v", got, want)
	}
	if got := normalizeEvents(nil); got == nil || len(got) != 0 {
		t.Errorf("expected non-nil empty events, got %#v", got)
	}
}

func TestProviderInvalidCalendarID(t *testing.T) {
	p, err := New("test", "test")
	if err != nil {
		t.Fatal(err)
	}
	got, err := p.GetEvents(context.Background(), "%invalid", time.Time{}, time.Time{})
	if err == nil || got != nil {
		t.Fatalf("GetEvents = %v, %v; want URL error", got, err)
	}
}

func TestProviderCanceledDiscovery(t *testing.T) {
	p, err := New("test", "test")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	got, err := p.GetCalendars(ctx)
	if !errors.Is(err, context.Canceled) || got != nil {
		t.Fatalf("GetCalendars = %v, %v; want cancellation", got, err)
	}
}
