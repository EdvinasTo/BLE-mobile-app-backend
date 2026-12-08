package connection

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) List(ctx context.Context, userID string) ([]Connection, error) {
	rows, err := r.db.Query(ctx, `
		SELECT c.connected_user_id,
		       u.display_name,
		       u.email,
		       c.connection_type_id,
		       ct.name
		FROM connections c
		JOIN users u ON u.id = c.connected_user_id
		JOIN connection_types ct ON ct.id = c.connection_type_id
		WHERE c.user_id = $1
		ORDER BY u.display_name`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	connections := make([]Connection, 0)
	for rows.Next() {
		var connection Connection
		if err := rows.Scan(
			&connection.ID,
			&connection.DisplayName,
			&connection.Email,
			&connection.ConnectionTypeID,
			&connection.ConnectionType,
		); err != nil {
			return nil, err
		}
		connections = append(connections, connection)
	}

	return connections, rows.Err()
}

func (r *Repository) AreConnected(ctx context.Context, a, b string) (bool, error) {
	var connected bool
	err := r.db.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM connections
			WHERE (user_id = $1 AND connected_user_id = $2)
			   OR (user_id = $2 AND connected_user_id = $1)
		)`, a, b).Scan(&connected)
	return connected, err
}
