package auth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
)

// Logout revokes the refresh token for the current device/session.
// Unknown or already-revoked tokens are treated as successful logout.
func (s *Service) Logout(ctx context.Context, refreshToken string) error {
	refreshToken = strings.TrimSpace(refreshToken)
	if refreshToken == "" {
		return errors.New("refresh token is required")
	}

	hash := sha256.Sum256([]byte(refreshToken))
	_, err := s.db.Exec(ctx, `
		UPDATE refresh_tokens
		SET revoked_at = NOW()
		WHERE token_hash = $1 AND revoked_at IS NULL
	`, hex.EncodeToString(hash[:]))
	return err
}
