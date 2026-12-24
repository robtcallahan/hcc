package icloud

import (
	"github.com/robtcallahan/hcc/internal/providers/calendar"
	"github.com/robtcallahan/hcc/pkg/caldav"
)

func normalizeCalendars(caldavCalendars []caldav.Calendar) []calendar.Calendar {
	calendars := make([]calendar.Calendar, 0, len(caldavCalendars))

	for _, caldavCalendar := range caldavCalendars {
		calendar := calendar.Calendar{
			ID:    caldavCalendar.URL.String(),
			Name:  caldavCalendar.Name,
			Color: caldavCalendar.Color,
		}
		calendars = append(calendars, calendar)
	}
	return calendars
}

func normalizeEvents(caldavEvents []caldav.Event) []calendar.Event {
	events := make([]calendar.Event, 0, len(caldavEvents))

	for _, caldavEvent := range caldavEvents {
		id := caldavEvent.UID
		if caldavEvent.RecurrenceID != "" {
			id += ":" + caldavEvent.RecurrenceID
		}

		event := calendar.Event{
			ID:       id,
			Title:    caldavEvent.Title,
			Notes:    caldavEvent.Notes,
			AllDay:   caldavEvent.AllDay,
			Start:    caldavEvent.Start,
			End:      caldavEvent.End,
			Location: caldavEvent.Location,
		}
		events = append(events, event)
	}
	return events
}
