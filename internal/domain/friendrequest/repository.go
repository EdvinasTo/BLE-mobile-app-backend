package friendrequest

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound   = errors.New("user or request not found")
	ErrConflict   = errors.New("request already exists or users are already connected")
	ErrForbidden  = errors.New("only the recipient may respond")
	ErrNotPending = errors.New("request is no longer pending")
)

type Repository struct{ db *pgxpool.Pool }

func NewRepository(db *pgxpool.Pool) *Repository { return &Repository{db: db} }

func (r *Repository) Create(ctx context.Context, senderID, email, typeID string) (string, error) {
	var recipientID string
	err := r.db.QueryRow(ctx, `SELECT id FROM users WHERE lower(email)=lower($1)`, strings.TrimSpace(email)).Scan(&recipientID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", err
	}
	if recipientID == senderID {
		return "", errors.New("cannot send a request to yourself")
	}
	var connected bool
	if err = r.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM connections WHERE user_id=$1 AND connected_user_id=$2)`, senderID, recipientID).Scan(&connected); err != nil {
		return "", err
	}
	if connected {
		return "", ErrConflict
	}
	var reversePending bool
	if err = r.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM friend_requests WHERE sender_id=$2 AND recipient_id=$1 AND status='pending')`, senderID, recipientID).Scan(&reversePending); err != nil {
		return "", err
	}
	if reversePending {
		return "", errors.New("this user already sent you a pending request; accept or reject it")
	}
	id := uuid.New()
	_, err = r.db.Exec(ctx, `INSERT INTO friend_requests(id,sender_id,recipient_id,sender_connection_type_id) VALUES($1,$2,$3,$4)`, id, senderID, recipientID, typeID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return "", ErrConflict
		}
		return "", err
	}
	return id.String(), nil
}

func (r *Repository) List(ctx context.Context, userID, direction string) ([]FriendRequest, error) {
	rows, err := r.db.Query(ctx, `
		SELECT
			fr.id,
			fr.sender_id,
			su.email,
			su.display_name,
			fr.recipient_id,
			ru.email,
			ru.display_name,
			fr.sender_connection_type_id,
			sct.name,
			sct.description,
			fr.status,
			fr.created_at,
			fr.responded_at
		FROM friend_requests fr
		JOIN users su ON su.id = fr.sender_id
		JOIN users ru ON ru.id = fr.recipient_id
		JOIN connection_types sct ON sct.id = fr.sender_connection_type_id
		WHERE
			(
				$2 = 'outgoing'
				AND fr.sender_id = $1
			)
			OR
			(
				$2 != 'outgoing'
				AND fr.recipient_id = $1
				AND fr.status = 'pending'
			)
		ORDER BY fr.created_at DESC
	`, userID, direction)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]FriendRequest, 0)

	for rows.Next() {
		var item FriendRequest

		if err := rows.Scan(
			&item.ID,
			&item.SenderID,
			&item.SenderEmail,
			&item.SenderDisplayName,
			&item.RecipientID,
			&item.RecipientEmail,
			&item.RecipientDisplayName,
			&item.SenderConnectionTypeID,
			&item.SenderConnectionType,
			&item.SenderConnectionTypeDescription,
			&item.Status,
			&item.CreatedAt,
			&item.RespondedAt,
		); err != nil {
			return nil, err
		}

		result = append(result, item)
	}

	return result, rows.Err()
}

func (r *Repository) Respond(ctx context.Context, requestID, recipientID, status string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var senderID, actualRecipientID, senderTypeID, currentStatus string
	err = tx.QueryRow(ctx, `SELECT sender_id, recipient_id, sender_connection_type_id, status FROM friend_requests WHERE id=$1 FOR UPDATE`, requestID).Scan(&senderID, &actualRecipientID, &senderTypeID, &currentStatus)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if actualRecipientID != recipientID {
		return ErrForbidden
	}
	if currentStatus != "pending" {
		return ErrNotPending
	}
	if status == "accepted" {
		if _, err = tx.Exec(ctx, `INSERT INTO connections(id,user_id,connected_user_id,connection_type_id) VALUES($1,$2,$3,$4) ON CONFLICT(user_id,connected_user_id) DO UPDATE SET connection_type_id=EXCLUDED.connection_type_id`, uuid.New(), senderID, recipientID, senderTypeID); err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, `INSERT INTO connections(id,user_id,connected_user_id,connection_type_id) VALUES($1,$2,$3,$4) ON CONFLICT(user_id,connected_user_id) DO UPDATE SET connection_type_id=EXCLUDED.connection_type_id`, uuid.New(), recipientID, senderID, senderTypeID); err != nil {
			return err
		}
	}
	now := time.Now().UTC()
	_, err = tx.Exec(ctx, `UPDATE friend_requests SET status=$2, responded_at=$3 WHERE id=$1`, requestID, status, now)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}
