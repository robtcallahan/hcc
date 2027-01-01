package twelvedata

type QuoteResponse struct {
	Symbol      string `json:"symbol"`
	Name        string `json:"name"`
	DateTime    string `json:"datetime"`
	Timestamp   int64  `json:"timestamp"`
	LastQuoteAt int64  `json:"last_quote_at"`
	OHLCV
	PreviousClose float64      `json:"previous_close,string"`
	Change        float64      `json:"change,string"`
	PercentChange float64      `json:"percent_change,string"`
	IsMarketOpen  bool         `json:"is_market_open"`
	FiftyTwoWeek  FiftyTwoWeek `json:"fifty_two_week"`
}

type FiftyTwoWeek struct {
	Low   float64 `json:"low,string"`
	High  float64 `json:"high,string"`
	Range string  `json:"range"`
}

type TimeSeriesResponse struct {
	Meta   Meta    `json:"meta"`
	Values []Value `json:"values"`
	Status string  `json:"status"`
}

type Meta struct {
	Symbol           string `json:"symbol"`
	Interval         string `json:"interval"`
	Type             string `json:"type"`
	ExchangeTimezone string `json:"exchange_timezone"`
}

type Value struct {
	DateTime string `json:"datetime"`
	OHLCV
}

type OHLCV struct {
	Open   float64 `json:"open,string"`
	High   float64 `json:"high,string"`
	Low    float64 `json:"low,string"`
	Close  float64 `json:"close,string"`
	Volume float64 `json:"volume,string"`
}
