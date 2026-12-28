package news

import "context"

type Service struct {
	Provider Provider
}

func NewService(provider Provider) *Service {
	return &Service{
		Provider: provider,
	}
}

func (s *Service) GetNews(ctx context.Context) ([]Article, error) {
	return s.Provider.GetNews(ctx)
}
