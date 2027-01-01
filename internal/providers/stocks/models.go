package stocks

import "time"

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

type Quote struct {
	Symbol      string    `json:"symbol"`
	Name        string    `json:"name"`
	Timestamp   time.Time `json:"timestamp"`
	LastQuoteAt time.Time `json:"lastQuoteAt"`
	OHLCV
	PreviousClose float64      `json:"previousClose"`
	Change        float64      `json:"change"`
	PercentChange float64      `json:"percentChange"`
	IsMarketOpen  bool         `json:"isMarketOpen"`
	FiftyTwoWeek  FiftyTwoWeek `json:"fiftyTwoWeek"`
}

type FiftyTwoWeek struct {
	Low  float64 `json:"low"`
	High float64 `json:"high"`
}

type TimeSeries struct {
	Symbol           string     `json:"symbol"`
	Interval         TSInterval `json:"interval"`
	Type             string     `json:"type"`
	ExchangeTimezone string     `json:"exchangeTimezone"`
	Values           []Value    `json:"values"`
}

type Value struct {
	DateTime time.Time `json:"dateTime"`
	OHLCV
}

type OHLCV struct {
	Open   float64 `json:"open"`
	High   float64 `json:"high"`
	Low    float64 `json:"low"`
	Close  float64 `json:"close"`
	Volume float64 `json:"volume"`
}
