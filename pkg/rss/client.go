package rss

import (
	"net/http"
	"net/url"
	"time"
)

type Client struct {
	httpClient *http.Client
	endpoint   *url.URL
}

func New(endpoint *url.URL) *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		endpoint: endpoint,
	}
}
