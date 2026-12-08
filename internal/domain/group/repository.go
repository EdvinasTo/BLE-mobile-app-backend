package group

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) List(ctx context.Context, userID string) ([]Group, error) {
	rows, err := r.db.Query(ctx, `
		SELECT g.id, g.name,
			(SELECT COUNT(*) FROM group_members gm WHERE gm.group_id = g.id),
			g.owner_id, g.owner_id = $1
		FROM groups_table g
		JOIN group_members me ON me.group_id = g.id
		WHERE me.user_id = $1
		ORDER BY g.name
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]Group, 0)
	for rows.Next() {
		var g Group
		if err := rows.Scan(&g.ID, &g.Name, &g.Members, &g.OwnerID, &g.IsOwner); err != nil {
			return nil, err
		}
		out = append(out, g)
	}

	return out, rows.Err()
}

func (r *Repository) Create(ctx context.Context, owner, name string, members []string) (string, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)

	id := uuid.NewString()

	if _, err = tx.Exec(ctx,
		`INSERT INTO groups_table(id, owner_id, name) VALUES($1, $2, $3)`,
		id, owner, name,
	); err != nil {
		return "", err
	}

	if _, err = tx.Exec(ctx, `
		INSERT INTO group_members(group_id, user_id)
		VALUES($1, $2)
		ON CONFLICT DO NOTHING
	`, id, owner); err != nil {
		return "", err
	}

	for _, memberID := range members {
		if memberID == owner {
			continue
		}

		if _, err = tx.Exec(ctx, `
			INSERT INTO group_members(group_id, user_id)
			VALUES($1, $2)
			ON CONFLICT DO NOTHING
		`, id, memberID); err != nil {
			return "", err
		}
	}

	if err = tx.Commit(ctx); err != nil {
		return "", err
	}

	return id, nil
}

func (r *Repository) Members(ctx context.Context, requester, groupID string) ([]Member, error) {
	var allowed bool
	err := r.db.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM group_members
			WHERE group_id = $1 AND user_id = $2
		)
	`, groupID, requester).Scan(&allowed)
	if err != nil {
		return nil, err
	}
	if !allowed {
		return nil, errors.New("not a group member")
	}

	rows, err := r.db.Query(ctx, `
		SELECT u.id, u.display_name, u.email, gm.nickname
		FROM group_members gm
		JOIN users u ON u.id = gm.user_id
		WHERE gm.group_id = $1
		ORDER BY u.display_name
	`, groupID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]Member, 0)
	for rows.Next() {
		var m Member
		if err := rows.Scan(&m.ID, &m.DisplayName, &m.Email, &m.Nickname); err != nil {
			return nil, err
		}
		out = append(out, m)
	}

	return out, rows.Err()
}

func (r *Repository) AddMembers(ctx context.Context, requester, groupID string, ids []string) error {
	var owner string
	if err := r.db.QueryRow(ctx,
		`SELECT owner_id FROM groups_table WHERE id = $1`,
		groupID,
	).Scan(&owner); err != nil {
		return err
	}
	if owner != requester {
		return errors.New("only owner can add members")
	}

	for _, id := range ids {
		if _, err := r.db.Exec(ctx, `
			INSERT INTO group_members(group_id, user_id)
			VALUES($1, $2)
			ON CONFLICT DO NOTHING
		`, groupID, id); err != nil {
			return err
		}
	}

	return nil
}

func (r *Repository) Delete(ctx context.Context, requester, id string) error {
	tag, err := r.db.Exec(ctx,
		`DELETE FROM groups_table WHERE id = $1 AND owner_id = $2`,
		id, requester,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errors.New("group not found or not owner")
	}
	return nil
}

func (r *Repository) UpdateNickname(
	ctx context.Context,
	requester, groupID, memberID, nickname string,
) error {
	var allowed bool
	err := r.db.QueryRow(ctx, `
		SELECT
			EXISTS(
				SELECT 1 FROM group_members
				WHERE group_id = $1 AND user_id = $2
			)
			AND EXISTS(
				SELECT 1 FROM group_members
				WHERE group_id = $1 AND user_id = $3
			)
	`, groupID, requester, memberID).Scan(&allowed)
	if err != nil {
		return err
	}
	if !allowed {
		return errors.New("requester and member must belong to group")
	}

	_, err = r.db.Exec(ctx, `
		UPDATE group_members
		SET nickname = NULLIF($3, '')
		WHERE group_id = $1 AND user_id = $2
	`, groupID, memberID, nickname)

	return err
}

// UpdateName changes a group's name only when the requester owns the group.
func (r *Repository) UpdateName(ctx context.Context, requester, groupID, name string) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE groups_table
		SET name = $3
		WHERE id = $1 AND owner_id = $2
	`, groupID, requester, name)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errors.New("group not found or requester is not the owner")
	}
	return nil
}
