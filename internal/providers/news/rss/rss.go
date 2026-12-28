package rss

import (
	"context"
	"net/url"

	"github.com/robtcallahan/hcc/internal/providers/news"
	rssclient "github.com/robtcallahan/hcc/pkg/rss"
)

const Endpoint = "https://www.theguardian.com/us-news/rss"

var _ news.Provider = (*Provider)(nil)

type Provider struct {
	client *rssclient.Client
}

func New() *Provider {
	u, _ := url.Parse(Endpoint)
	return &Provider{
		client: rssclient.New(u),
	}
}

func (p *Provider) GetNews(ctx context.Context) ([]news.Article, error) {
	resp, err := p.client.GetChannel(ctx)
	if err != nil {
		return nil, err
	}
	articles, err := normalizeResponse(resp)
	if err != nil {
		return nil, err
	}
	return articles, nil
}
