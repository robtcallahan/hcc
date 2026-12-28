package calendar

import (
	"context"
	"time"
)

type Provider interface {
	GetCalendars(ctx context.Context) ([]Calendar, error)
	GetEvents(ctx context.Context, calendarID string, startDate, endDate time.Time) ([]Event, error)
}
