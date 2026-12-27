package zenquotes

import (
	"net/http"
	"time"
)

type Client struct {
	httpClient *http.Client
	endpoint   string
}

func New(endpoint string) *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		endpoint: endpoint,
	}
}
