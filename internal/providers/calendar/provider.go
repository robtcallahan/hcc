package calendar

import (
	"time"
)

type Provider interface {
	GetCalendars() ([]Calendar, error)
	GetEvents(calendarID string, startDate, endDate time.Time) ([]Event, error)
}

