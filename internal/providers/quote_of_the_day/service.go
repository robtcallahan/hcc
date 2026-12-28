package quote_of_the_day

import "context"

type Service struct {
	provider Provider
}

func NewService(provider Provider) *Service {
	return &Service{
		provider: provider,
	}
}

func (s *Service) GetQuoteOfTheDay(ctx context.Context) (*Quote, error) {
	return s.provider.GetQuoteOfTheDay(ctx)
}
