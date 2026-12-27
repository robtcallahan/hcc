package quote_of_the_day

import "context"

type Provider interface {
	GetQuoteOfTheDay(ctx context.Context) (*Quote, error)
}
