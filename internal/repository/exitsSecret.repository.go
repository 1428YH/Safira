package repository

import (
	"context"
)

func (r *Repo) SecretExists(ctx context.Context, key string) (bool, error) {
	var exists bool

	query := `SELECT EXISTS(SELECT 1 FROM secrets WHERE key = $1)`
	err := r.pool.QueryRow(ctx, query, key).Scan(&exists)
	if err != nil {
		return false, err
	}

	return exists, nil
}