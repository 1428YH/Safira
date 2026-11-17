package repository

import (
	"context"
)

func (r *Repo) UserExists(ctx context.Context, email string) (bool, error) {
	var exists bool 

	query := `SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)`
	err := r.pool.QueryRow(ctx, query, email).Scan(&exists)
	if err != nil {
		return false, err
	}

	return exists, nil
}