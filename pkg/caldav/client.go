package caldav

import (
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"io"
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

	return &Client{
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		baseURL:  u,
		username: username,
		password: password,
	}, nil
}

func (c *Client) sendAndDecodeRequest(ctx context.Context, method, endpoint, depth, payload string) (*Multistatus, error) {
	req, err := http.NewRequestWithContext(ctx, method, endpoint, bytes.NewBufferString(payload))
	if err != nil {
		return nil, fmt.Errorf("could not create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/xml; charset=utf-8")
	req.Header.Set("Depth", depth)
	req.SetBasicAuth(c.username, c.password)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error executing request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusMultiStatus {
		return nil, fmt.Errorf("%s %s failed: %s", method, endpoint, resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error reading response body: %w", err)
	}

	var ms Multistatus
	if err := xml.Unmarshal(body, &ms); err != nil {
		return nil, fmt.Errorf("error unmarshalling response: %w", err)
	}

	return &ms, nil
}
