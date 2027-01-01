package stocks

import (
	"context"
	"time"
)

type TimeSeriesRequest struct {
	Symbol     string
	Interval   TSInterval
	OutputSize int
	StartDate  time.Time
	EndDate    time.Time
}

type Provider interface {
	GetQuote(ctx context.Context, symbol string) (*Quote, error)
	GetTimeSeries(ctx context.Context, tsRequest TimeSeriesRequest) (*TimeSeries, error)
}
