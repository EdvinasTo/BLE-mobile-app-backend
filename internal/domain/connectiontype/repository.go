package connectiontype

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

func (r *Repository) List(ctx context.Context) ([]ConnectionType, error) {
	rows, err := r.db.Query(ctx, `SELECT id, name, description FROM connection_types ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]ConnectionType, 0)
	for rows.Next() {
		var item ConnectionType
		if err := rows.Scan(&item.ID, &item.Name, &item.Description); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
