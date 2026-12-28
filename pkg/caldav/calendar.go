package caldav

import (
	"context"
	"fmt"
	"net/url"
	"strings"
)

type Calendar struct {
	Name   string
	Color  string
	URL    *url.URL
	Events []Event
}

func (c *Client) DiscoverCalendars(ctx context.Context) ([]Calendar, error) {
	xmlPayload := `<?xml version="1.0" encoding="utf-8" ?>
	<propfind xmlns="DAV:"
         xmlns:C="urn:ietf:params:xml:ns:caldav"
         xmlns:A="http://apple.com/ns/ical/">
         <prop>
             <displayname/>
             <resourcetype/>
             <A:calendar-color/>
         </prop>
     </propfind>`

	ms, err := c.sendAndDecodeRequest(ctx, "PROPFIND", c.calendarHomeURL.String(), "1", xmlPayload)
	if err != nil {
		return nil, fmt.Errorf("error executing request: %w", err)
	}

	var calendars []Calendar
	for _, resp := range ms.Response {
		ref, err := url.Parse(resp.Href)
		if err != nil {
			return nil, err
		}

		cal := Calendar{
			URL: c.calendarHomeURL.ResolveReference(ref),
		}

		var isCalendar = false
		for _, pStat := range resp.Propstat {
			if !strings.Contains(pStat.Status, "200") {
				continue
			}

			for _, prop := range pStat.Prop {
				if prop.ResourceType.Calendar != nil {
					isCalendar = true
				}
				if prop.DisplayName != "" {
					cal.Name = prop.DisplayName
				}
				if prop.CalendarColor != "" {
					cal.Color = prop.CalendarColor
				}
			}
		}
		if isCalendar {
			calendars = append(calendars, cal)
		}
	}
	return calendars, nil
}
