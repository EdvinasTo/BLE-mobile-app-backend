package user

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound    = errors.New("user not found")
	ErrEmailExists = errors.New("email already exists")
)

type Repository struct{ db *pgxpool.Pool }

func NewRepository(db *pgxpool.Pool) *Repository { return &Repository{db: db} }

func (r *Repository) Create(ctx context.Context, email, passwordHash, displayName, beaconToken string) (User, error) {
	var u User
	id := uuid.New()

	err := r.db.QueryRow(ctx, `
		INSERT INTO users(
			id,
			email,
			password_hash,
			display_name,
			beacon_token
		)
		VALUES($1,$2,$3,$4,$5)
		RETURNING id,email,password_hash,display_name,beacon_token,is_admin,created_at`,
		id,
		strings.ToLower(strings.TrimSpace(email)),
		passwordHash,
		displayName,
		beaconToken,
	).Scan(
		&u.ID,
		&u.Email,
		&u.PasswordHash,
		&u.DisplayName,
		&u.BeaconToken,
		&u.IsAdmin,
		&u.CreatedAt,
	)

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return User{}, ErrEmailExists
	}

	return u, err
}

func (r *Repository) FindByEmail(ctx context.Context, email string) (User, error) {
	var u User
	err := r.db.QueryRow(ctx, `SELECT id,email,password_hash,display_name,beacon_token,is_admin,created_at FROM users WHERE email=$1`, strings.ToLower(strings.TrimSpace(email))).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.DisplayName, &u.BeaconToken, &u.IsAdmin, &u.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrNotFound
	}
	return u, err
}

func (r *Repository) FindByID(ctx context.Context, id string) (User, error) {
	var u User
	err := r.db.QueryRow(ctx, `SELECT id,email,password_hash,display_name,beacon_token,is_admin,created_at FROM users WHERE id=$1`, id).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.DisplayName, &u.BeaconToken, &u.IsAdmin, &u.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrNotFound
	}
	return u, err
}

func (r *Repository) ListAll(ctx context.Context) ([]User, error) {
	rows, err := r.db.Query(ctx, `SELECT id,email,password_hash,display_name,beacon_token,is_admin,created_at FROM users ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	users := make([]User, 0)
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Email, &u.PasswordHash, &u.DisplayName, &u.BeaconToken, &u.IsAdmin, &u.CreatedAt); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

func (r *Repository) FindByBeaconToken(ctx context.Context, token string) (User, error) {
	var u User
	err := r.db.QueryRow(ctx, `SELECT id,email,password_hash,display_name,beacon_token,is_admin,created_at FROM users WHERE beacon_token=$1`, token).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.DisplayName, &u.BeaconToken, &u.IsAdmin, &u.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrNotFound
	}
	return u, err
}

func (r *Repository) UpdateDisplayName(ctx context.Context, id, displayName string) (User, error) {
	var u User
	err := r.db.QueryRow(ctx, `UPDATE users SET display_name=$2 WHERE id=$1 RETURNING id,email,password_hash,display_name,beacon_token,is_admin,created_at`, id, displayName).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.DisplayName, &u.BeaconToken, &u.IsAdmin, &u.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrNotFound
	}
	return u, err
}
