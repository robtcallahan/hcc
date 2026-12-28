package rss

import (
	"context"
	"encoding/xml"
	"fmt"
	"net/http"
)

func (c *Client) GetChannel(ctx context.Context) (*Channel, error) {
	var rss RSS

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		c.endpoint.String(),
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("create rss request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch rss: %w", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("rss returned HTTP %d", resp.StatusCode)
	}

	if err := xml.NewDecoder(resp.Body).Decode(&rss); err != nil {
		return nil, fmt.Errorf("decode rss response: %w", err)
	}

	return &rss.Channel, nil
}
