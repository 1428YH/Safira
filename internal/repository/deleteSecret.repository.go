package repository

import (
	"context"
)

func (r *Repo) DeleteSecretRepository(ctx context.Context, userID int, key string) error {
	query := `DELETE FROM secrets WHERE user_id = $1 AND id = $2`

	_, err := r.pool.Exec(ctx, query, userID, key)
	if err != nil {
		return err
	}
	return nil
}