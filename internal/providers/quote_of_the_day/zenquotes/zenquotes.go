package zenquotes

import (
	"context"

	"github.com/robtcallahan/hcc/internal/providers/quote_of_the_day"
	"github.com/robtcallahan/hcc/pkg/zenquotes"
)

const QotdURL = "https://zenquotes.io/api/today"

var _ quote_of_the_day.Provider = (*Provider)(nil)

type Provider struct {
	client *zenquotes.Client
}

func New() *Provider {
	return &Provider{
		client: zenquotes.New(QotdURL),
	}
}

func (p *Provider) GetQuoteOfTheDay(ctx context.Context) (*quote_of_the_day.Quote, error) {
	resp, err := p.client.GetQuoteOfTheDay(ctx)
	if err != nil {
		return nil, err
	}
	quote, err := normalizeResponse(resp)
	if err != nil {
		return nil, err
	}
	return quote, nil
}
