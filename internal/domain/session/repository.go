package session

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct{ db *pgxpool.Pool }

func NewRepository(db *pgxpool.Pool) *Repository { return &Repository{db: db} }

func (r *Repository) Create(
	ctx context.Context,
	start, end time.Time,
	source string,
	participants []string,
) (string, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)

	id := uuid.New().String()

	_, err = tx.Exec(ctx, `
		INSERT INTO time_sessions (id, started_at, ended_at, source)
		VALUES ($1, $2, $3, $4)
	`, id, start, end, source)
	if err != nil {
		return "", err
	}

	for _, participantID := range participants {
		_, err = tx.Exec(ctx, `
			INSERT INTO session_participants (session_id, user_id)
			VALUES ($1, $2)
			ON CONFLICT DO NOTHING
		`, id, participantID)
		if err != nil {
			return "", err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return "", err
	}

	return id, nil
}

func (r *Repository) FindRecentForPair(
	ctx context.Context,
	a, b string,
	now time.Time,
) (string, error) {
	var id string

	err := r.db.QueryRow(ctx, `
        SELECT ts.id
        FROM time_sessions ts
        WHERE ts.ended_at >= $3 - interval '45 seconds'
          AND EXISTS (
              SELECT 1
              FROM session_participants sp
              WHERE sp.session_id = ts.id
                AND sp.user_id = $1
          )
          AND EXISTS (
              SELECT 1
              FROM session_participants sp
              WHERE sp.session_id = ts.id
                AND sp.user_id = $2
          )
        ORDER BY ts.ended_at DESC
        LIMIT 1
    `, a, b, now).Scan(&id)

	return id, err
}
func (r *Repository) Touch(ctx context.Context, id string, at time.Time) error {
	_, e := r.db.Exec(ctx, `UPDATE time_sessions SET ended_at=$2 WHERE id=$1`, id, at)
	return e
}

func (r *Repository) TotalSeconds(ctx context.Context, userID string) (int64, error) {
	var total int64

	err := r.db.QueryRow(ctx, `
		SELECT COALESCE(
			SUM(EXTRACT(EPOCH FROM (ts.ended_at - ts.started_at))),
			0
		)::bigint
		FROM time_sessions ts
		WHERE EXISTS (
			SELECT 1
			FROM session_participants sp
			WHERE sp.session_id = ts.id
			  AND sp.user_id = $1
		)
	`, userID).Scan(&total)

	return total, err
}

func (r *Repository) ListAll(ctx context.Context) ([]Session, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, started_at, ended_at, source
		FROM time_sessions
		ORDER BY started_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]Session, 0)
	for rows.Next() {
		var s Session
		if err := rows.Scan(
			&s.ID,
			&s.StartedAt,
			&s.EndedAt,
			&s.Source,
		); err != nil {
			return nil, err
		}
		out = append(out, s)
	}

	return out, rows.Err()
}

func (r *Repository) Delete(ctx context.Context, id string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// Explicitly remove participant links first.
	if _, err = tx.Exec(ctx,
		`DELETE FROM session_participants WHERE session_id = $1`,
		id,
	); err != nil {
		return err
	}

	result, err := tx.Exec(ctx,
		`DELETE FROM time_sessions WHERE id = $1`,
		id,
	)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("session not found")
	}

	return tx.Commit(ctx)
}

func (r *Repository) AdminSave(
	ctx context.Context,
	sessionID, started, ended string,
) error {
	if sessionID != "" {
		result, err := r.db.Exec(ctx, `
            UPDATE time_sessions
            SET started_at = $2,
                ended_at = $3
            WHERE id = $1
        `, sessionID, started, ended)
		if err != nil {
			return err
		}
		if result.RowsAffected() == 0 {
			return fmt.Errorf("session not found")
		}
		return nil
	}

	return fmt.Errorf(
		"creating an admin session requires participant IDs; use AdminCreate",
	)
}

func (r *Repository) PairSeconds(ctx context.Context, userID, friendID, period string, now time.Time) (int64, error) {
	var since time.Time
	switch period {
	case "week":
		since = now.AddDate(0, 0, -7)
	case "month":
		since = now.AddDate(0, -1, 0)
	default:
		since = time.Date(1970, 1, 1, 0, 0, 0, 0, time.UTC)
	}
	var total int64
	err := r.db.QueryRow(ctx, `
    SELECT COALESCE(
        SUM(
            EXTRACT(
                EPOCH FROM (
                    LEAST(ts.ended_at, $4)
                    - GREATEST(ts.started_at, $3)
                )
            )
        ),
        0
    )::bigint
    FROM time_sessions ts
    WHERE ts.started_at < $4
      AND ts.ended_at > $3
      AND EXISTS (
          SELECT 1
          FROM session_participants sp
          WHERE sp.session_id = ts.id
            AND sp.user_id = $1
      )
      AND EXISTS (
          SELECT 1
          FROM session_participants sp
          WHERE sp.session_id = ts.id
            AND sp.user_id = $2
      )
`, userID, friendID, since, now).Scan(&total)
	return total, err
}

type AdminParticipant struct {
	UserID      string `json:"userId"`
	Email       string `json:"email"`
	DisplayName string `json:"displayName"`
}

type AdminSession struct {
	ID           string             `json:"id"`
	Participants []AdminParticipant `json:"participants"`
	StartedAt    time.Time          `json:"startedAt"`
	EndedAt      time.Time          `json:"endedAt"`
	Source       string             `json:"source"`
}

func (r *Repository) ListAdmin(
	ctx context.Context,
	email, date string,
) ([]AdminSession, error) {
	rows, err := r.db.Query(ctx, `
		WITH matching_sessions AS (
    SELECT DISTINCT
        ts.id,
        ts.started_at,
        ts.ended_at,
        ts.source
    FROM time_sessions ts
    JOIN session_participants filter_sp
        ON filter_sp.session_id = ts.id
    JOIN users filter_u
        ON filter_u.id = filter_sp.user_id
    WHERE ($1 = '' OR filter_u.email ILIKE '%' || $1 || '%')
      AND ($2 = '' OR ts.started_at::date = $2::date)
)
SELECT
    ms.id,
    ms.started_at,
    ms.ended_at,
    ms.source,
    u.id,
    u.email,
    u.display_name
FROM matching_sessions ms
JOIN session_participants sp
    ON sp.session_id = ms.id
JOIN users u
    ON u.id = sp.user_id
ORDER BY ms.started_at DESC, u.email;
	`, email, date)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	sessions := make([]AdminSession, 0)
	indexByID := make(map[string]int)

	for rows.Next() {
		var (
			sessionID   string
			startedAt   time.Time
			endedAt     time.Time
			source      string
			participant AdminParticipant
		)

		if err := rows.Scan(
			&sessionID,
			&startedAt,
			&endedAt,
			&source,
			&participant.UserID,
			&participant.Email,
			&participant.DisplayName,
		); err != nil {
			return nil, err
		}

		index, exists := indexByID[sessionID]
		if !exists {
			index = len(sessions)
			indexByID[sessionID] = index
			sessions = append(sessions, AdminSession{
				ID:           sessionID,
				StartedAt:    startedAt,
				EndedAt:      endedAt,
				Source:       source,
				Participants: make([]AdminParticipant, 0),
			})
		}

		sessions[index].Participants = append(
			sessions[index].Participants,
			participant,
		)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return sessions, nil
}

func (r *Repository) AdminCreate(
	ctx context.Context,
	userIDs []string,
	started, ended time.Time,
) (string, error) {
	if !ended.After(started) {
		return "", fmt.Errorf("end time must be after start time")
	}

	// Deduplicate participant IDs while preserving order.
	uniqueIDs := make([]string, 0, len(userIDs))
	seen := make(map[string]struct{}, len(userIDs))

	for _, id := range userIDs {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		if _, exists := seen[id]; exists {
			continue
		}

		seen[id] = struct{}{}
		uniqueIDs = append(uniqueIDs, id)
	}

	if len(uniqueIDs) < 2 {
		return "", fmt.Errorf("at least two participants are required")
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)

	id := uuid.New().String()

	_, err = tx.Exec(ctx, `
    INSERT INTO time_sessions (id, started_at, ended_at, source)
    VALUES ($1, $2, $3, 'admin')
`, id, started, ended)
	if err != nil {
		return "", err
	}

	for _, userID := range uniqueIDs {
		_, err = tx.Exec(ctx, `
            INSERT INTO session_participants (session_id, user_id)
            VALUES ($1, $2)
            ON CONFLICT DO NOTHING
        `, id, userID)
		if err != nil {
			return "", err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return "", err
	}

	return id, nil
}
