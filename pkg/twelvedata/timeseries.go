package twelvedata

import (
	"context"
	"fmt"
	"time"
)

type TimeSeriesRequest struct {
	Symbol     string
	Interval   TSInterval
	OutputSize int
	StartDate  time.Time
	EndDate    time.Time
}

type TSInterval string

func (interval TSInterval) String() string {
	return string(interval)
}

const (
	OneMinute        TSInterval = "1min"
	FiveMinutes      TSInterval = "5min"
	FifteenMinutes   TSInterval = "15min"
	ThirtyMinutes    TSInterval = "30min"
	FortyFiveMinutes TSInterval = "45min"
	OneHour          TSInterval = "1h"
	TwoHours         TSInterval = "2h"
	FourHours        TSInterval = "4h"
	EightHours       TSInterval = "8h"
	OneDay           TSInterval = "1day"
	OneWeek          TSInterval = "1week"
	OneMonth         TSInterval = "1month"
)

func (c *Client) GetTimeSeries(ctx context.Context, request TimeSeriesRequest) (*TimeSeriesResponse, error) {
	endpoint, err := c.buildURL(request)
	if err != nil {
		return nil, fmt.Errorf("build time series URL error: %w", err)
	}
	return c.sendRequestAndDecodeResponse[TimeSeriesResponse](ctx, endpoint)
}

func (c *Client) buildURL(request TimeSeriesRequest) (string, error) {
	requestURL := *c.endpoint
	requestURL.Path = "/time_series"

	q := requestURL.Query()
	q.Set("symbol", request.Symbol)
	q.Set("interval", request.Interval.String())
	q.Set("outputsize", fmt.Sprintf("%d", request.OutputSize))
	q.Set("apikey", c.apiKey)

	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		return "", fmt.Errorf("load timezone failed: %w", err)
	}

	if !request.StartDate.IsZero() {
		q.Set("start_date", request.StartDate.In(loc).Format("2006-01-02T15:04:05"))
	}
	if !request.EndDate.IsZero() {
		q.Set("end_date", request.EndDate.In(loc).Format("2006-01-02T15:04:05"))
	}

	requestURL.RawQuery = q.Encode()
	return requestURL.String(), nil
}
