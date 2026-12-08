package group

import "context"

type Service struct{ repo *Repository }

func NewService(r *Repository) *Service                               { return &Service{repo: r} }
func (s *Service) List(c context.Context, id string) ([]Group, error) { return s.repo.List(c, id) }
func (s *Service) Create(c context.Context, o, n string, m []string) (string, error) {
	return s.repo.Create(c, o, n, m)
}
func (s *Service) Members(c context.Context, u, g string) ([]Member, error) {
	return s.repo.Members(c, u, g)
}
func (s *Service) AddMembers(c context.Context, u, g string, ids []string) error {
	return s.repo.AddMembers(c, u, g, ids)
}
func (s *Service) Delete(c context.Context, u, id string) error { return s.repo.Delete(c, u, id) }
func (s *Service) UpdateNickname(c context.Context, u, g, m, n string) error {
	return s.repo.UpdateNickname(c, u, g, m, n)
}

func (s *Service) UpdateName(c context.Context, requester, groupID, name string) error {
	return s.repo.UpdateName(c, requester, groupID, name)
}
