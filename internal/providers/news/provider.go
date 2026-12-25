package news

import "context"

type Provider interface {
	GetNews(ctx context.Context) ([]Article, error)
}
