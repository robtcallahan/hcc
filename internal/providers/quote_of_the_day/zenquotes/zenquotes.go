package zenquotes

import (
	"context"

	"github.com/robtcallahan/hcc/internal/providers/quote_of_the_day"
	zenquotesclient "github.com/robtcallahan/hcc/pkg/zenquotes"
)

const QotdURL = "https://zenquotes.io/api/today"

var _ quote_of_the_day.Provider = (*Provider)(nil)

type Provider struct {
	client *zenquotesclient.Client
}

func New() *Provider {
	return &Provider{
		client: zenquotesclient.New(QotdURL),
	}
}

func (p *Provider) GetQuoteOfTheDay(ctx context.Context) (*quote_of_the_day.Quote, error) {
	resp, err := p.client.GetQuoteOfTheDay(ctx)
	if err != nil {
		return nil, err
	}
	return normalizeResponse(resp), nil
}
