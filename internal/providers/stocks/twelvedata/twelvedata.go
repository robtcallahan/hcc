package twelvedata

import (
	"context"
	"net/url"

	"github.com/robtcallahan/hcc/internal/providers/stocks"
	"github.com/robtcallahan/hcc/pkg/twelvedata"
)

var _ stocks.Provider = (*Provider)(nil)

type Provider struct {
	client   *twelvedata.Client
	endpoint *url.URL
	apiKey   string
}

func New(endpoint *url.URL, apiKey string) *Provider {
	return &Provider{
		client: twelvedata.New(endpoint, apiKey),
	}
}

func (p *Provider) GetQuote(ctx context.Context, symbol string) (*stocks.Quote, error) {
	resp, err := p.client.GetQuote(ctx, symbol)
	if err != nil {
		return nil, err
	}

	return normalizeQouteResponse(resp), nil
}

func (p *Provider) GetTimeSeries(ctx context.Context, tsRequest stocks.TimeSeriesRequest) (*stocks.TimeSeries, error) {
	twelveDataRequest := twelvedata.TimeSeriesRequest{
		Symbol:     tsRequest.Symbol,
		Interval:   twelvedata.TSInterval(tsRequest.Interval),
		OutputSize: tsRequest.OutputSize,
		StartDate:  tsRequest.StartDate,
		EndDate:    tsRequest.EndDate,
	}

	resp, err := p.client.GetTimeSeries(ctx, twelveDataRequest)
	if err != nil {
		return nil, err
	}

	return normalizeTSResponse(resp)
}
