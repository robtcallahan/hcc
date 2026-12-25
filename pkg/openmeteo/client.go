package openmeteo

import (
	"net/http"
	"time"
)

const ForecastURL = "https://api.open-meteo.com/v1/forecast"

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
