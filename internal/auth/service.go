package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"nectere/internal/domain/user"

	"golang.org/x/crypto/bcrypt"
)

type UserStore interface {
	Create(context.Context, string, string, string, string) (user.User, error)
	FindByEmail(context.Context, string) (user.User, error)
	FindByID(context.Context, string) (user.User, error)
}

type Service struct {
	users  UserStore
	secret string
	db     *pgxpool.Pool
}

func NewService(users UserStore, secret string, db *pgxpool.Pool) *Service {
	return &Service{users: users, secret: secret, db: db}
}

type TokenPair struct {
	AccessToken  string `json:"token"`
	RefreshToken string `json:"refreshToken"`
}

func (s *Service) issueTokens(ctx context.Context, u user.User) (TokenPair, error) {
	access, err := Sign(u.ID, u.IsAdmin, s.secret)
	if err != nil {
		return TokenPair{}, err
	}
	refresh, err := randomToken(32)
	if err != nil {
		return TokenPair{}, err
	}
	hash := sha256.Sum256([]byte(refresh))
	_, err = s.db.Exec(ctx, `INSERT INTO refresh_tokens (user_id, token_hash, expires_at) VALUES ($1, $2, $3)`, u.ID, hex.EncodeToString(hash[:]), time.Now().Add(30*24*time.Hour))
	if err != nil {
		return TokenPair{}, err
	}
	return TokenPair{AccessToken: access, RefreshToken: refresh}, nil
}

func (s *Service) Refresh(ctx context.Context, refreshToken string) (user.User, TokenPair, error) {
	var userID string
	hash := sha256.Sum256([]byte(refreshToken))
	err := s.db.QueryRow(ctx, `UPDATE refresh_tokens SET revoked_at = now() WHERE token_hash = $1 AND revoked_at IS NULL AND expires_at > now() RETURNING user_id`, hex.EncodeToString(hash[:])).Scan(&userID)
	if err != nil {
		return user.User{}, TokenPair{}, errors.New("invalid refresh token")
	}
	u, err := s.users.FindByID(ctx, userID)
	if err != nil {
		return user.User{}, TokenPair{}, err
	}
	pair, err := s.issueTokens(ctx, u)
	return u, pair, err
}

func (s *Service) Register(
	ctx context.Context,
	email, password, displayName string,
) (user.User, TokenPair, error) {
	email = normalizeEmail(email)

	hash, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return user.User{}, TokenPair{}, err
	}

	beacon, err := randomToken(8)
	if err != nil {
		return user.User{}, TokenPair{}, err
	}

	u, err := s.users.Create(ctx, email, string(hash), displayName, beacon)
	if err != nil {
		return user.User{}, TokenPair{}, err
	}

	tokens, err := s.issueTokens(ctx, u)
	return u, tokens, err
}

func (s *Service) Login(ctx context.Context, email, password string) (user.User, TokenPair, error) {
	u, err := s.users.FindByEmail(ctx, normalizeEmail(email))
	if err != nil {
		return user.User{}, TokenPair{}, errors.New("invalid credentials")
	}
	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)) != nil {
		return user.User{}, TokenPair{}, errors.New("invalid credentials")
	}
	tokens, err := s.issueTokens(ctx, u)
	return u, tokens, err
}

func randomToken(bytes int) (string, error) {
	b := make([]byte, bytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
