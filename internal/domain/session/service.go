package session

import (
	"context"
	"time"
)

type Service struct{ repo *Repository }

func NewService(r *Repository) *Service {
	return &Service{repo: r}
}

func (s *Service) Create(c context.Context, start, end time.Time, p []string) (string, error) {
	return s.repo.Create(c, start, end, "bluetooth", p)
}

func (s *Service) CreateSource(c context.Context, start, end time.Time, source string, p []string) (string, error) {
	return s.repo.Create(c, start, end, source, p)
}

func (s *Service) Recent(c context.Context, a, b string, n time.Time) (string, error) {
	return s.repo.FindRecentForPair(c, a, b, n)
}

func (s *Service) Touch(c context.Context, id string, t time.Time) error {
	return s.repo.Touch(c, id, t)
}

func (s *Service) TotalSeconds(c context.Context, u string) (int64, error) {
	return s.repo.TotalSeconds(c, u)
}

func (s *Service) AdminSave(c context.Context, id, start, end string) error {
	return s.repo.AdminSave(c, id, start, end)
}

// AdminCreate creates one session shared by all specified participants.
func (s *Service) AdminCreate(c context.Context, userIDs []string, start, end time.Time) (string, error) {
	return s.repo.AdminCreate(c, userIDs, start, end)
}

func (s *Service) Delete(c context.Context, id string) error {
	return s.repo.Delete(c, id)
}

func (s *Service) PairSeconds(c context.Context, u, friend, period string, now time.Time) (int64, error) {
	return s.repo.PairSeconds(c, u, friend, period, now)
}

func (s *Service) ListAdmin(c context.Context, email, date string) ([]AdminSession, error) {
	return s.repo.ListAdmin(c, email, date)
}
