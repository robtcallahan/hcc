package twelvedata

import (
	"context"
)

func (c *Client) GetQuote(ctx context.Context, symbol string) (*QuoteResponse, error) {
	requestURL := *c.endpoint
	requestURL.Path = "/quote"

	query := requestURL.Query()
	query.Set("symbol", symbol)
	query.Set("apikey", c.apiKey)

	requestURL.RawQuery = query.Encode()

	return c.sendRequestAndDecodeResponse[QuoteResponse](ctx, requestURL.String())
}
