package connection

import "context"

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(ctx context.Context, userID string) ([]Connection, error) {
	return s.repo.List(ctx, userID)
}

func (s *Service) AreConnected(ctx context.Context, a, b string) (bool, error) {
	return s.repo.AreConnected(ctx, a, b)
}
