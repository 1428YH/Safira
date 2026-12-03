package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

func (r *Repo) GetSecretRepositoty(ctx context.Context, userID int, key string) ([]byte, error) {
	var value []byte
	query := `SELECT value FROM secrets WHERE user_id = $1 AND key = $2`

	err := r.pool.QueryRow(ctx, query, userID, key).Scan(&value)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrSecretNotFound
	}
	if err != nil {
		return nil, err
	}
	return value, nil
}
