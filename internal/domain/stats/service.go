package stats

import (
	"context"
	"nectere/internal/domain/session"
	"time"
)

type Service struct{ sessions *session.Service }

func NewService(s *session.Service) *Service { return &Service{sessions: s} }
func (s *Service) TotalSeconds(c context.Context, userID string) (int64, error) {
	return s.sessions.TotalSeconds(c, userID)
}

func (s *Service) PairSeconds(c context.Context, userID, friendID, period string, now time.Time) (int64, error) {
	return s.sessions.PairSeconds(c, userID, friendID, period, now)
}
