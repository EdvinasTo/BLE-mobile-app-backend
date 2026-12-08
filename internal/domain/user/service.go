package user

import "context"

type Service struct{ repo *Repository }

func NewService(repo *Repository) *Service                         { return &Service{repo: repo} }
func (s *Service) Me(ctx context.Context, id string) (User, error) { return s.repo.FindByID(ctx, id) }
func (s *Service) UpdateDisplayName(ctx context.Context, id, displayName string) (User, error) {
	return s.repo.UpdateDisplayName(ctx, id, displayName)
}
