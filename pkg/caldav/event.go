package caldav

import (
	"context"
	"fmt"
	"log"
	"net/url"
	"strings"
	"time"

	ics "github.com/arran4/golang-ical"
)

const DateLayout = "20060102"

type Event struct {
	UID          string
	Title        string
	Notes        string
	AllDay       bool
	Start        time.Time
	End          time.Time
	RecurrenceID string
	Location     string
}

func (e Event) Duration() time.Duration {
	return e.End.Sub(e.Start)
}

func (c *Client) GetEvents(ctx context.Context, calendarURL *url.URL, start, end time.Time) ([]Event, error) {
	ms, err := c.sendAndDecodeRequest(ctx, "REPORT", calendarURL.String(), "1", buildEventQuery(start, end))
	if err != nil {
		return nil, fmt.Errorf("error executing request: %w", err)
	}

	events, err := parseEvents(ms)
	if err != nil {
		return nil, fmt.Errorf("error parsing events: %w", err)
	}
	return events, nil
}

func parseEvents(ms *Multistatus) ([]Event, error) {
	var events []Event

	for _, resp := range ms.Response {
		for _, pStat := range resp.Propstat {
			if !strings.Contains(pStat.Status, "200") {
				continue
			}

			for _, prop := range pStat.Prop {
				if prop.CalendarData == "" {
					continue
				}

				cal, err := ics.ParseCalendar(strings.NewReader(prop.CalendarData))
				if err != nil {
					return nil, err
				}
				for _, e := range cal.Events() {
					event := Event{}

					if uid := e.GetProperty(ics.ComponentPropertyUniqueId); uid != nil {
						event.UID = uid.Value
					}

					if summary := e.GetProperty(ics.ComponentPropertySummary); summary != nil {
						event.Title = summary.Value
					}

					if description := e.GetProperty(ics.ComponentPropertyDescription); description != nil {
						event.Notes = description.Value
					}

					if rID := e.GetProperty(ics.ComponentPropertyRecurrenceId); rID != nil {
						event.RecurrenceID = rID.Value
					}

					if loc := e.GetProperty(ics.ComponentPropertyLocation); loc != nil {
						event.Location = loc.Value
					}

					event.AllDay = false
					dtStart := e.GetProperty(ics.ComponentPropertyDtStart)
					if dtStart == nil {
						log.Printf("caldav: skipping event %q: missing start date", e.Id())
						continue
					}

					event.AllDay = dtStart.GetValueType() == ics.ValueDataTypeDate

					if event.AllDay {
						event.Start, err = e.GetAllDayStartAt()
					} else {
						event.Start, err = e.GetStartAt()
					}

					if err != nil {
						log.Printf("caldav: skipping event %q: invalid start time: %v", e.Id(), err)
						continue
					}

					if event.AllDay {
						event.End, err = e.GetAllDayEndAt()
					} else {
						event.End, err = e.GetEndAt()
					}

					if err != nil {
						log.Printf("caldav: skipping event %q: invalid or missing end time: %v", e.Id(), err)
						continue
					}

					events = append(events, event)
				}
			}
		}
	}
	return events, nil
}

func buildEventQuery(start, end time.Time) string {
	const layout = "20060102T150405Z"

	startUTC := start.UTC().Format(layout)
	endUTC := end.UTC().Format(layout)

	return fmt.Sprintf(`<?xml version="1.0" encoding="utf-8"?>
<C:calendar-query
    xmlns:D="DAV:"
    xmlns:C="urn:ietf:params:xml:ns:caldav">
    <D:prop>
        <C:calendar-data>
            <C:expand start="%s" end="%s"/>
        </C:calendar-data>
    </D:prop>
    <C:filter>
        <C:comp-filter name="VCALENDAR">
            <C:comp-filter name="VEVENT">
                <C:time-range start="%s" end="%s"/>
            </C:comp-filter>
        </C:comp-filter>
    </C:filter>
</C:calendar-query>`, startUTC, endUTC, startUTC, endUTC)
}
