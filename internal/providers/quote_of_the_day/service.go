package quote_of_the_day

import "context"

type Service struct {
	Provider Provider
}

func NewService(provider Provider) *Service {
	return &Service{
		Provider: provider,
	}
}

func (s *Service) GetQuoteOfTheDay(ctx context.Context) (*Quote, error) {
	return s.Provider.GetQuoteOfTheDay(ctx)
}
