package repository

import (
	"context"
)

func (r *Repo) SecretExists(ctx context.Context, userID int, key string) (bool, error) {
	var exists bool

	query := `SELECT EXISTS(SELECT 1 FROM secrets WHERE user_id = $1 AND key = $2)`
	err := r.pool.QueryRow(ctx, query, userID, key).Scan(&exists)
	if err != nil {
		return false, err
	}

	return exists, nil
}
