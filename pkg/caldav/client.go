package caldav

import (
	"encoding/xml"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

type Client struct {
	httpClient      *http.Client
	baseURL         *url.URL
	principalURL    *url.URL
	calendarHomeURL *url.URL
	username        string
	password        string
}

type Multistatus struct {
	XMLName  xml.Name   `xml:"DAV: multistatus"`
	Response []Response `xml:"DAV: response"`
}

type Response struct {
	Href     string     `xml:"DAV: href"`
	Propstat []Propstat `xml:"DAV: propstat"`
}

type Propstat struct {
	Prop   []Prop `xml:"DAV: prop"`
	Status string `xml:"DAV: status"` // e.g., "HTTP/1.1 200 OK" or "HTTP/1.1 404 Not Found"
}

type Prop struct {
	CurrentUserPrincipal *CurrentUserPrincipal `xml:"DAV: current-user-principal"`
	CalendarHomeSet      *CalendarHomeSet      `xml:"urn:ietf:params:xml:ns:caldav calendar-home-set"`
	DisplayName          string                `xml:"DAV: displayname"`
	CalendarColor        string                `xml:"http://apple.com/ns/ical/ calendar-color"`
	ResourceType         ResourceType          `xml:"DAV: resourcetype"`
	CalendarData         string                `xml:"urn:ietf:params:xml:ns:caldav calendar-data"`
}

type ResourceType struct {
	Collection *struct{} `xml:"DAV: collection"`
	Calendar   *struct{} `xml:"urn:ietf:params:xml:ns:caldav calendar"`
}
type CalendarHomeSet struct {
	HRef string `xml:"DAV: href"`
}

type CurrentUserPrincipal struct {
	HRef string `xml:"DAV: href"`
}

func New(baseURL, username, password string) (*Client, error) {
	u, err := url.Parse(baseURL)
	if err != nil {
		return nil, err
	}
	if u.Scheme != "https" {
		return nil, fmt.Errorf("invalid base URL, must be https: %s", baseURL)
	}
	if u.Hostname() == "" {
		return nil, fmt.Errorf("invalid base URL, missing host: %s", baseURL)
	}

	client := &Client{
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		baseURL:  u,
		username: username,
		password: password,
	}
	return client, nil
}
