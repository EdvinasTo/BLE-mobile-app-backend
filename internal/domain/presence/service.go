package presence

import (
	"context"
	"time"

	"nectere/internal/domain/connection"
	"nectere/internal/domain/session"
	"nectere/internal/domain/user"
)

type Service struct {
	users       *user.Repository
	connections *connection.Service
	sessions    *session.Service
}

func NewService(users *user.Repository, connections *connection.Service, sessions *session.Service) *Service {
	return &Service{users: users, connections: connections, sessions: sessions}
}

func (s *Service) Record(ctx context.Context, currentID string, tokens []string) error {
	now := time.Now().UTC()

	for _, token := range tokens {
		other, err := s.users.FindByBeaconToken(ctx, token)
		if err != nil || other.ID == currentID {
			continue
		}

		connected, err := s.connections.AreConnected(ctx, currentID, other.ID)
		if err != nil || !connected {
			continue
		}

		sessionID, err := s.sessions.Recent(ctx, currentID, other.ID, now)
		if err == nil {
			if err := s.sessions.Touch(ctx, sessionID, now); err != nil {
				return err
			}
			continue
		}

		if _, err := s.sessions.CreateSource(ctx, now, now.Add(time.Second), "bluetooth", []string{currentID, other.ID}); err != nil {
			return err
		}
	}

	return nil
}
