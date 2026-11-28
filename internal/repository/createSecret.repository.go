package repository

import (
	"context"
	"fmt"
	"safira/internal/model"
)

func (r *Repo) CreateSecretRepository(ctx context.Context, s *model.Secret, userID int) error {
	query := `INSERT INTO secrets (user_id, key, value) VALUES($1, $2, $3) RETURNING id`
	err := r.pool.QueryRow(ctx, query, userID, s.Key, s.Value).Scan(&s.ID)
	if err != nil {
		return fmt.Errorf("failed to request into DB: %v", err)
	}

	return nil
}