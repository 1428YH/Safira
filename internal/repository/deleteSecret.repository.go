package repository

import (
	"context"
)

func (r *Repo) DeleteSecretRepository(ctx context.Context, userID int, key string) error {
	query := `DELETE FROM secrets WHERE user_id = $1 AND key = $2`

	tag, err := r.pool.Exec(ctx, query, userID, key)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrSecretNotFound
	}
	return nil
}
