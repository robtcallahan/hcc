package twelvedata

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/robtcallahan/hcc/internal/providers/stocks"
	"github.com/robtcallahan/hcc/pkg/twelvedata"
)

func TestNormalizeQuoteResponse(t *testing.T) {
	data := []byte(`{
		"symbol": "CRWD",
		"name": "CrowdStrike Holdings, Inc.",
		"timestamp": 1798554600,
		"last_quote_at": 1798577940,
		"open": "263.91501",
		"high": "266.89999",
		"low": "260.42001",
		"close": "263.13000",
		"volume": "6293300",
		"previous_close": "259.28000",
		"change": "3.85001",
		"percent_change": "1.48488",
		"is_market_open": false,
		"fifty_two_week": {
			"low": "85.68000",
			"high": "286.98999"
		}
	}`)

	var raw twelvedata.QuoteResponse
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatal(err)
	}

	quote := normalizeQouteResponse(&raw)

	wants := []struct {
		name string
		got  any
		want any
	}{
		{"Symbol", quote.Symbol, "CRWD"},
		{"Name", quote.Name, "CrowdStrike Holdings, Inc."},
		{"Timestamp", quote.Timestamp.Unix(), int64(1798554600)},
		{"LastQuoteAt", quote.LastQuoteAt.Unix(), int64(1798577940)},
		{"Open", quote.Open, 263.91501},
		{"High", quote.High, 266.89999},
		{"Low", quote.Low, 260.42001},
		{"Close", quote.Close, 263.13},
		{"Volume", quote.Volume, float64(6293300)},
		{"PreviousClose", quote.PreviousClose, 259.28},
		{"Change", quote.Change, 3.85001},
		{"PercentChange", quote.PercentChange, 1.48488},
		{"IsMarketOpen", quote.IsMarketOpen, false},
		{"FiftyTwoWeek.Low", quote.FiftyTwoWeek.Low, 85.68},
		{"FiftyTwoWeek.High", quote.FiftyTwoWeek.High, 286.98999},
	}

	for _, w := range wants {
		if w.got != w.want {
			t.Errorf("%s = %v (%T); want %v (%T)",
				w.name, w.got, w.got, w.want, w.want)
		}
	}
}

func TestNormalizeTSResponse(t *testing.T) {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name     string
		interval stocks.TSInterval
		dateTime string
		want     time.Time
	}{
		{
			"Intraday", stocks.FiveMinutes,
			"2026-12-29 15:55:00",
			time.Date(2026, 12, 29, 15, 55, 0, 0, loc),
		},
		{
			"Daily", stocks.OneDay,
			"2026-12-29",
			time.Date(2026, 12, 29, 0, 0, 0, 0, loc),
		},
		{
			"Weekly", stocks.OneWeek,
			"2026-12-28",
			time.Date(2026, 12, 28, 0, 0, 0, 0, loc),
		},
		{
			"Monthly", stocks.OneMonth,
			"2026-12-01",
			time.Date(2026, 12, 1, 0, 0, 0, 0, loc),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			raw := twelvedata.TimeSeriesResponse{
				Meta: twelvedata.Meta{
					Symbol:           "CRWD",
					Interval:         tt.interval.String(),
					Type:             "Common Stock",
					ExchangeTimezone: "America/New_York",
				},
				Values: []twelvedata.Value{
					{DateTime: tt.dateTime},
				},
			}

			raw.Values[0].Open = 262.23999
			raw.Values[0].High = 263.26001
			raw.Values[0].Low = 262.084991
			raw.Values[0].Close = 263.13
			raw.Values[0].Volume = 254843

			series, err := normalizeTSResponse(&raw)
			if err != nil {
				t.Fatal(err)
			}

			if len(series.Values) != 1 {
				t.Fatalf("Expected one value, got %d",
					len(series.Values))
			}

			value := series.Values[0]

			if !value.DateTime.Equal(tt.want) {
				t.Errorf("DateTime = %v; want %v",
					value.DateTime, tt.want)
			}

			wants := []struct {
				name string
				got  any
				want any
			}{
				{"Symbol", series.Symbol, "CRWD"},
				{"Interval", series.Interval, tt.interval},
				{"Type", series.Type, "Common Stock"},
				{"ExchangeTimezone", series.ExchangeTimezone, "America/New_York"},
				{"Open", value.Open, 262.23999},
				{"High", value.High, 263.26001},
				{"Low", value.Low, 262.084991},
				{"Close", value.Close, 263.13},
				{"Volume", value.Volume, float64(254843)},
			}

			for _, w := range wants {
				if w.got != w.want {
					t.Errorf("%s = %v (%T); want %v (%T)",
						w.name, w.got, w.got, w.want, w.want)
				}
			}
		})
	}
}

func TestNormalizeTSResponseErrors(t *testing.T) {
	tests := []struct {
		name     string
		timezone string
		values   []twelvedata.Value
	}{
		{
			name:     "Empty values",
			timezone: "America/New_York",
			values:   nil,
		},
		{
			name:     "Invalid timezone",
			timezone: "Invalid/Timezone",
			values: []twelvedata.Value{
				{DateTime: "2026-12-29 15:55:00"},
			},
		},
		{
			name:     "Invalid date",
			timezone: "America/New_York",
			values: []twelvedata.Value{
				{DateTime: "invalid"},
			},
		},
		{
			name:     "Missing date",
			timezone: "America/New_York",
			values: []twelvedata.Value{
				{DateTime: ""},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			raw := twelvedata.TimeSeriesResponse{
				Meta: twelvedata.Meta{
					Symbol:           "CRWD",
					Interval:         "5min",
					ExchangeTimezone: tt.timezone,
				},
				Values: tt.values,
			}

			if _, err := normalizeTSResponse(&raw); err == nil {
				t.Fatal("Expected normalization error")
			}
		})
	}
}
