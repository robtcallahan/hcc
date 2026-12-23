package caldav

import (
	"encoding/xml"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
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

	err = client.DiscoverPrincipal()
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

	if err := client.DiscoverCalendarHome(); err != nil {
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

	calendars, err := client.DiscoverCalendars()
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
