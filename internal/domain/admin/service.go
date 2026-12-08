package admin

import (
	"context"
	"nectere/internal/domain/session"
	"nectere/internal/domain/user"
	"time"
)

type Service struct {
	users    *user.Repository
	sessions *session.Service
}

func NewService(u *user.Repository, s *session.Service) *Service {
	return &Service{users: u, sessions: s}
}

func (s *Service) Users(c context.Context) ([]user.User, error) {
	return s.users.ListAll(c)
}

func (s *Service) SaveSession(
	c context.Context,
	sessionID, started, ended string,
) error {
	return s.sessions.AdminSave(c, sessionID, started, ended)
}

func (s *Service) DeleteSession(c context.Context, id string) error {
	return s.sessions.Delete(c, id)
}

func (s *Service) Sessions(c context.Context, email, date string) ([]session.AdminSession, error) {
	return s.sessions.ListAdmin(c, email, date)
}

func (s *Service) CreateAdminSession(
	ctx context.Context,
	userIDs []string,
	startedAt, endedAt time.Time,
) error {
	_, err := s.sessions.AdminCreate(ctx, userIDs, startedAt, endedAt)
	return err
}
