package friendrequest

import "context"

type Service struct{ repo *Repository }

func NewService(repo *Repository) *Service { return &Service{repo: repo} }
func (s *Service) Create(ctx context.Context, senderID, email, typeID string) (string, error) {
	return s.repo.Create(ctx, senderID, email, typeID)
}
func (s *Service) List(ctx context.Context, userID, direction string) ([]FriendRequest, error) {
	return s.repo.List(ctx, userID, direction)
}
func (s *Service) Accept(ctx context.Context, id, recipientID string) error {
	return s.repo.Respond(ctx, id, recipientID, "accepted")
}
func (s *Service) Reject(ctx context.Context, id, recipientID string) error {
	return s.repo.Respond(ctx, id, recipientID, "rejected")
}
