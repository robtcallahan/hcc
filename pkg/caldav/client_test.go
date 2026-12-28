package caldav

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestDiscoverPrincipal(t *testing.T) {
	const username = "test-user"
	const password = "test-password"
	const expectedPrincipal = "/123456789/principal/"

	server := httptest.NewTLSServer(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			if r.Method != "PROPFIND" {
				t.Errorf("expected PROPFIND, got %s", r.Method)
			}

			if r.Header.Get("Depth") != "0" {
				t.Errorf("expected Depth header of 0")
			}

			user, pwd, ok := r.BasicAuth()
			if !ok || user != username || pwd != password {
				t.Error("incorrect authentication credentials")
			}

			var request struct {
				XMLName xml.Name `xml:"DAV: propfind"`
				Prop    struct {
					CurrentUserPrincipal *struct{} `xml:"DAV: current-user-principal"`
				} `xml:"DAV: prop"`
			}

			if err := xml.NewDecoder(r.Body).Decode(&request); err != nil {
				t.Errorf("invalid XML request: %v", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}

			if request.Prop.CurrentUserPrincipal == nil {
				t.Error("missing current-user-principal property")
			}

			w.Header().Set("Content-Type", "application/xml")
			w.WriteHeader(http.StatusMultiStatus)

			fmt.Fprintf(w, `<multistatus xmlns="DAV:">
                <response>
                    <href>/</href>
                    <propstat>
                        <prop>
                            <current-user-principal>
                                <href>%s</href>
                            </current-user-principal>
                        </prop>
                        <status>HTTP/1.1 200 OK</status>
                    </propstat>
                </response>
            </multistatus>`, expectedPrincipal)
		}),
	)

	defer server.Close()

	client, err := New(server.URL, username, password)
	if err != nil {
		t.Fatalf("could not create client: %v", err)
	}

	client.httpClient = server.Client()

	err = client.DiscoverPrincipal(context.Background())
	if err != nil {
		t.Fatalf("DiscoverPrincipal failed: %v", err)
	}

	expectedURL := server.URL + expectedPrincipal

	if client.principalURL.String() != expectedURL {
		t.Errorf("expected %q, got %q",
			expectedURL, client.principalURL.String())
	}
}

func TestDiscoverCalendarHome(t *testing.T) {
	const expectedHome = "https://other.example.com/123/calendars/"

	server := httptest.NewTLSServer(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			if r.Method != "PROPFIND" {
				t.Errorf("expected PROPFIND, got %s", r.Method)
			}

			if r.URL.Path != "/123/principal/" {
				t.Errorf("unexpected path: %s", r.URL.Path)
			}

			if r.Header.Get("Depth") != "0" {
				t.Error("expected Depth header of 0")
			}

			w.Header().Set("Content-Type", "application/xml")
			w.WriteHeader(http.StatusMultiStatus)

			fmt.Fprintf(w, `<multistatus xmlns="DAV:">
                <response>
                    <href>/123/principal/</href>
                    <propstat>
                        <prop>
                            <calendar-home-set xmlns="urn:ietf:params:xml:ns:caldav">
                                <href xmlns="DAV:">%s</href>
                            </calendar-home-set>
                        </prop>
                        <status>HTTP/1.1 200 OK</status>
                    </propstat>
                </response>
            </multistatus>`, expectedHome)
		}),
	)

	defer server.Close()

	client, err := New(server.URL, "test-user", "test-password")
	if err != nil {
		t.Fatal(err)
	}

	client.httpClient = server.Client()
	client.principalURL, err = url.Parse(server.URL + "/123/principal/")
	if err != nil {
		t.Fatal(err)
	}

	if err := client.DiscoverCalendarHome(context.Background()); err != nil {
		t.Fatal(err)
	}

	if client.calendarHomeURL.String() != expectedHome {
		t.Errorf("expected %q, got %q",
			expectedHome, client.calendarHomeURL)
	}
}

func TestDiscoverCalendars(t *testing.T) {
	const response = `<?xml version="1.0" encoding="utf-8"?>
<multistatus xmlns="DAV:"
             xmlns:C="urn:ietf:params:xml:ns:caldav"
             xmlns:A="http://apple.com/ns/ical/">

    <response>
        <href>/123/calendars/</href>
        <propstat>
            <prop>
                <displayname>Rob</displayname>
                <resourcetype>
                    <collection/>
                </resourcetype>
            </prop>
            <status>HTTP/1.1 200 OK</status>
        </propstat>
    </response>

    <response>
        <href>/123/calendars/personal/</href>
        <propstat>
            <prop>
                <displayname>Personal</displayname>
                <resourcetype>
                    <collection/>
                    <C:calendar/>
                </resourcetype>
                <A:calendar-color>#63DA38FF</A:calendar-color>
            </prop>
            <status>HTTP/1.1 200 OK</status>
        </propstat>
    </response>

    <response>
        <href>/123/calendars/yoga/</href>
        <propstat>
            <prop>
                <displayname>Yoga</displayname>
                <resourcetype>
                    <collection/>
                    <C:calendar/>
                </resourcetype>
                <A:calendar-color>#CB30E0FF</A:calendar-color>
            </prop>
            <status>HTTP/1.1 200 OK</status>
        </propstat>
    </response>

    <response>
        <href>/123/calendars/inbox/</href>
        <propstat>
            <prop>
                <resourcetype>
                    <collection/>
                    <C:schedule-inbox/>
                </resourcetype>
            </prop>
            <status>HTTP/1.1 200 OK</status>
        </propstat>
        <propstat>
            <prop>
                <A:calendar-color/>
            </prop>
            <status>HTTP/1.1 404 Not Found</status>
        </propstat>
    </response>

</multistatus>`

	server := httptest.NewTLSServer(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			if r.Method != "PROPFIND" {
				t.Errorf("expected PROPFIND, got %q", r.Method)
			}

			if r.URL.Path != "/123/calendars/" {
				t.Errorf("unexpected path: %q", r.URL.Path)
			}

			if r.Header.Get("Depth") != "1" {
				t.Errorf("expected Depth 1, got %q",
					r.Header.Get("Depth"))
			}

			username, password, ok := r.BasicAuth()
			if !ok || username != "testuser" || password != "testpass" {
				t.Error("incorrect authentication")
			}

			w.Header().Set("Content-Type", "application/xml")
			w.WriteHeader(http.StatusMultiStatus)
			_, _ = w.Write([]byte(response))
		}),
	)
	defer server.Close()

	client, err := New(
		"https://caldav.example.com",
		"testuser",
		"testpass",
	)
	if err != nil {
		t.Fatal(err)
	}

	client.httpClient = server.Client()

	client.calendarHomeURL, err = url.Parse(server.URL + "/123/calendars/")
	if err != nil {
		t.Fatal(err)
	}

	calendars, err := client.DiscoverCalendars(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	expected := []struct {
		Name  string
		Color string
		URL   string
	}{
		{
			Name:  "Personal",
			Color: "#63DA38FF",
			URL:   server.URL + "/123/calendars/personal/",
		},
		{
			Name:  "Yoga",
			Color: "#CB30E0FF",
			URL:   server.URL + "/123/calendars/yoga/",
		},
	}

	if len(calendars) != len(expected) {
		t.Fatalf("expected %d calendars, got %d",
			len(expected), len(calendars))
	}

	for i, want := range expected {
		got := calendars[i]

		if got.Name != want.Name {
			t.Errorf("expected name %q, got %q",
				want.Name, got.Name)
		}

		if got.Color != want.Color {
			t.Errorf("expected color %q, got %q",
				want.Color, got.Color)
		}

		if got.URL.String() != want.URL {
			t.Errorf("expected URL %q, got %q",
				want.URL, got.URL)
		}
	}
}

func TestGetEvents(t *testing.T) {
	const response = `<?xml version="1.0" encoding="utf-8"?>
<multistatus xmlns="DAV:" xmlns:C="urn:ietf:params:xml:ns:caldav">
    <response>
        <href>/123/calendars/personal/event1.ics</href>
        <propstat>
            <prop>
                <C:calendar-data><![CDATA[BEGIN:VCALENDAR
VERSION:2.0
PRODID:-//HCC Test//EN
BEGIN:VEVENT
UID:event-1
DTSTAMP:20261201T120000Z
SUMMARY:Appointment
DESCRIPTION:Bring paperwork
LOCATION:Office
DTSTART:20261223T150000Z
DTEND:20261223T160000Z
BEGIN:VALARM
ACTION:DISPLAY
DESCRIPTION:Reminder
TRIGGER:-PT1H
END:VALARM
END:VEVENT
END:VCALENDAR
]]></C:calendar-data>
            </prop>
            <status>HTTP/1.1 200 OK</status>
        </propstat>
    </response>
    <response>
        <href>/123/calendars/personal/event2.ics</href>
        <propstat>
            <prop>
                <C:calendar-data><![CDATA[BEGIN:VCALENDAR
VERSION:2.0
PRODID:-//HCC Test//EN
BEGIN:VEVENT
UID:event-2
DTSTAMP:20261201T120000Z
SUMMARY:Christmas Day
DTSTART;VALUE=DATE:20261225
DTEND;VALUE=DATE:20261226
END:VEVENT
END:VCALENDAR
]]></C:calendar-data>
            </prop>
            <status>HTTP/1.1 200 OK</status>
        </propstat>
    </response>
    <response>
        <href>/123/calendars/personal/event3.ics</href>
        <propstat>
            <prop>
                <C:calendar-data><![CDATA[BEGIN:VCALENDAR
VERSION:2.0
PRODID:-//HCC Test//EN
BEGIN:VEVENT
UID:event-3
DTSTAMP:20261201T120000Z
SUMMARY:Yoga
DTSTART;TZID=America/New_York:20261221T180000
DTEND;TZID=America/New_York:20261221T190000
RECURRENCE-ID:20261221T230000Z
BEGIN:VALARM
ACTION:DISPLAY
DESCRIPTION:Reminder
TRIGGER:-PT1H
END:VALARM
END:VEVENT
BEGIN:VEVENT
UID:event-3
DTSTAMP:20261201T120000Z
SUMMARY:Yoga
DTSTART;TZID=America/New_York:20261228T180000
DTEND;TZID=America/New_York:20261228T190000
RECURRENCE-ID:20261228T230000Z
END:VEVENT
END:VCALENDAR
]]></C:calendar-data>
            </prop>
            <status>HTTP/1.1 200 OK</status>
        </propstat>
    </response>
    <response>
        <href>/123/calendars/personal/event4.ics</href>
        <propstat>
            <prop>
                <C:calendar-data><![CDATA[BEGIN:VCALENDAR
VERSION:2.0
PRODID:-//HCC Test//EN
BEGIN:VEVENT
UID:event-4
DTSTAMP:20261201T120000Z
SUMMARY:Invalid Event
DTSTART:20261223T250000Z
DTEND:20261223T260000Z
END:VEVENT
END:VCALENDAR
]]></C:calendar-data>
            </prop>
            <status>HTTP/1.1 200 OK</status>
        </propstat>
    </response>
</multistatus>`

	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "REPORT" {
			t.Errorf("expected REPORT, got %q", r.Method)
		}

		if r.URL.Path != "/123/calendars/personal/" {
			t.Errorf("unexpected path: %q", r.URL.Path)
		}

		if r.Header.Get("Depth") != "1" {
			t.Errorf("expected Depth 1, got %q", r.Header.Get("Depth"))
		}

		username, password, ok := r.BasicAuth()
		if !ok || username != "testuser" || password != "testpass" {
			t.Error("incorrect authentication")
		}

		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		payload := string(body)

		if !strings.Contains(payload, "<C:expand") {
			t.Error("missing recurrence expansion")
		}

		if !strings.Contains(payload, `start="20261201T050000Z"`) {
			t.Error("incorrect query start date")
		}

		if !strings.Contains(payload, `end="20270101T050000Z"`) {
			t.Error("incorrect query end date")
		}

		w.Header().Set("Content-Type", "application/xml")
		w.WriteHeader(http.StatusMultiStatus)
		_, _ = w.Write([]byte(response))
	}))
	defer server.Close()

	client, err := New(server.URL, "testuser", "testpass")
	if err != nil {
		t.Fatal(err)
	}

	client.httpClient = server.Client()

	calendarURL, err := url.Parse(server.URL + "/123/calendars/personal/")
	if err != nil {
		t.Fatal(err)
	}

	eastern, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}

	start := time.Date(2026, time.December, 1, 0, 0, 0, 0, eastern)
	end := start.AddDate(0, 1, 0)

	events, err := client.GetEvents(context.Background(), calendarURL, start, end)
	if err != nil {
		t.Fatal(err)
	}

	expected := []struct {
		UID          string
		Title        string
		Notes        string
		Location     string
		RecurrenceID string
		AllDay       bool
		Start        string
		End          string
	}{
		{
			UID:      "event-1",
			Title:    "Appointment",
			Notes:    "Bring paperwork",
			Location: "Office",
			Start:    "2026-12-23T15:00:00Z",
			End:      "2026-12-23T16:00:00Z",
		},
		{
			UID:    "event-2",
			Title:  "Christmas Day",
			AllDay: true,
			Start:  "2026-12-25",
			End:    "2026-12-26",
		},
		{
			UID:          "event-3",
			Title:        "Yoga",
			RecurrenceID: "20261221T230000Z",
			Start:        "2026-12-21T23:00:00Z",
			End:          "2026-12-22T00:00:00Z",
		},
		{
			UID:          "event-3",
			Title:        "Yoga",
			RecurrenceID: "20261228T230000Z",
			Start:        "2026-12-28T23:00:00Z",
			End:          "2026-12-29T00:00:00Z",
		},
	}

	if len(events) != len(expected) {
		t.Fatalf("expected %d events, got %d", len(expected), len(events))
	}

	for i, want := range expected {
		got := events[i]

		if got.UID != want.UID {
			t.Errorf("expected UID %q, got %q", want.UID, got.UID)
		}

		if got.Title != want.Title {
			t.Errorf("expected title %q, got %q", want.Title, got.Title)
		}

		if got.Notes != want.Notes {
			t.Errorf("expected notes %q, got %q", want.Notes, got.Notes)
		}

		if got.Location != want.Location {
			t.Errorf("expected location %q, got %q", want.Location, got.Location)
		}

		if got.RecurrenceID != want.RecurrenceID {
			t.Errorf("expected recurrence ID %q, got %q", want.RecurrenceID, got.RecurrenceID)
		}

		if got.AllDay != want.AllDay {
			t.Errorf("expected AllDay %t, got %t", want.AllDay, got.AllDay)
		}

		var gotStart, gotEnd string

		if got.AllDay {
			gotStart = got.Start.Format("2006-01-02")
			gotEnd = got.End.Format("2006-01-02")
		} else {
			gotStart = got.Start.UTC().Format(time.RFC3339)
			gotEnd = got.End.UTC().Format(time.RFC3339)
		}

		if gotStart != want.Start {
			t.Errorf("expected start %q, got %q", want.Start, gotStart)
		}

		if gotEnd != want.End {
			t.Errorf("expected end %q, got %q", want.End, gotEnd)
		}
	}
}

func TestDiscoverPrincipalCanceledContext(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("canceled request reached server")
	}))
	defer server.Close()

	client, err := New(server.URL, "test-user", "test-password")
	if err != nil {
		t.Fatal(err)
	}
	client.httpClient = server.Client()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if err := client.DiscoverPrincipal(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}
