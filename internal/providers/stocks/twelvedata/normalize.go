package twelvedata

import (
	"fmt"
	"time"

	"github.com/robtcallahan/hcc/internal/providers/stocks"
	twelvedata "github.com/robtcallahan/hcc/pkg/twelvedata"
)

func normalizeQouteResponse(raw *twelvedata.QuoteResponse) *stocks.Quote {
	quote := &stocks.Quote{
		Symbol:        raw.Symbol,
		Name:          raw.Name,
		Timestamp:     time.Unix(raw.Timestamp, 0),
		LastQuoteAt:   time.Unix(raw.LastQuoteAt, 0),
		Open:          raw.Open,
		High:          raw.High,
		Low:           raw.Low,
		Close:         raw.Close,
		Volume:        raw.Volume,
		PreviousClose: raw.PreviousClose,
		Change:        raw.Change,
		PercentChange: raw.PercentChange,
		IsMarketOpen:  raw.IsMarketOpen,
		FiftyTwoWeek: stocks.FiftyTwoWeek{
			High: raw.FiftyTwoWeek.High,
			Low:  raw.FiftyTwoWeek.Low,
		},
	}
	return quote
}

func normalizeTSResponse(raw *twelvedata.TimeSeriesResponse) (*stocks.TimeSeries, error) {
	timeSeries := &stocks.TimeSeries{
		Symbol:           raw.Meta.Symbol,
		Interval:         stocks.TSInterval(raw.Meta.Interval),
		Type:             raw.Meta.Type,
		ExchangeTimezone: raw.Meta.ExchangeTimezone,
		Values:           make([]stocks.Value, 0, len(raw.Values)),
	}

	if len(raw.Values) == 0 {
		return nil, fmt.Errorf("time series values is empty")
	}

	loc, err := time.LoadLocation(raw.Meta.ExchangeTimezone)
	if err != nil {
		return nil, fmt.Errorf("load timezone failed: %w", err)
	}

	layout := "2006-01-02 15:04:05"

	switch timeSeries.Interval {
	case stocks.OneDay, stocks.OneWeek, stocks.OneMonth:
		layout = time.DateOnly
	}

	for _, v := range raw.Values {
		dt, err := time.ParseInLocation(layout, v.DateTime, loc)
		if err != nil {
			return nil, fmt.Errorf("parsing dateTime failed: %w", err)
		}
		value := stocks.Value{
			DateTime: dt,
			Open:     v.Open,
			High:     v.High,
			Low:      v.Low,
			Close:    v.Close,
			Volume:   v.Volume,
		}
		timeSeries.Values = append(timeSeries.Values, value)
	}
	return timeSeries, nil
}
