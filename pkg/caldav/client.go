package caldav

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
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

func (c *Client) DiscoverPrincipal() error {
	xmlPayload := `<?xml version="1.0" encoding="utf-8" ?>
	<propfind xmlns="DAV:">
        <prop>
            <current-user-principal/>
        </prop>
    </propfind>`

	ms, err := c.sendAndDecodeRequest("PROPFIND", c.baseURL.String(), "0", xmlPayload)
	if err != nil {
		return fmt.Errorf("error executing request: %v", err)
	}

	if !strings.Contains(ms.Response[0].Propstat[0].Status, "200") {
		return fmt.Errorf("discovery principal failed: %s", ms.Response[0].Propstat[0].Status)
	}

	principal, err := url.Parse(ms.Response[0].Propstat[0].Prop[0].CurrentUserPrincipal.HRef)
	if err != nil {
		return err
	}

	c.principalURL = c.baseURL.ResolveReference(principal)
	return nil
}

func (c *Client) DiscoverCalendarHome() error {
	xmlPayload := `<?xml version="1.0" encoding="utf-8" ?>
	<propfind xmlns="DAV:"
          xmlns:C="urn:ietf:params:xml:ns:caldav"
          xmlns:A="http://apple.com/ns/ical/">
		<prop>
			<C:calendar-home-set/>
		</prop>
	</propfind>`

	ms, err := c.sendAndDecodeRequest("PROPFIND", c.principalURL.String(), "0", xmlPayload)
	if err != nil {
		return fmt.Errorf("error executing request: %v", err)
	}

	if !strings.Contains(ms.Response[0].Propstat[0].Status, "200") {
		return fmt.Errorf("obtaining home set failed: %s", ms.Response[0].Propstat[0].Status)
	}

	if ms.Response[0].Propstat[0].Prop[0].CalendarHomeSet.HRef == "" {
		return fmt.Errorf("calendar home is empty")
	}

	home, err := url.Parse(ms.Response[0].Propstat[0].Prop[0].CalendarHomeSet.HRef)
	if err != nil {
		return err
	}

	c.calendarHomeURL = c.baseURL.ResolveReference(home)
	return nil
}

func (c *Client) sendAndDecodeRequest(method, endpoint, depth, payload string) (*Multistatus, error) {
	req, err := http.NewRequest(method, endpoint, bytes.NewBufferString(payload))
	if err != nil {
		return nil, fmt.Errorf("could not create request: %v", err)
	}

	req.Header.Set("Content-Type", "application/xml; charset=utf-8")
	req.Header.Set("Depth", depth)
	req.SetBasicAuth(c.username, c.password)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error executing request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusMultiStatus {
		return nil, fmt.Errorf("%s %s failed: %s", method, endpoint, resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error reading response body: %v", err)
	}

	var ms Multistatus
	if err := xml.Unmarshal(body, &ms); err != nil {
		return nil, fmt.Errorf("error unmarshalling response: %v", err)
	}

	return &ms, nil
}
