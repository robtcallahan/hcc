package zenquotes

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func (c *Client) GetQuoteOfTheDay(ctx context.Context) (*Response, error) {
	var result []Response

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		c.endpoint,
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("create quote of the day request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch quote of the day: %w", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("zenquotes returned HTTP %d", resp.StatusCode)
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode quote of the day response: %w", err)
	}

	if len(result) != 1 {
		return nil, fmt.Errorf("fetch quote of the day returned %d entries", len(result))
	}

	req, err = http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		result[0].Image,
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("create quote of the day image request: %w", err)
	}

	resp, err = c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch quote of the day image: %w", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("zenquotes returned HTTP %d", resp.StatusCode)
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read quote of the day image: %w", err)
	}

	result[0].ImageBytes = bodyBytes
	return &result[0], nil
}
