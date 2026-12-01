package repository

import (
	"context"
	"safira/internal/model"
)

func (r *Repo) GetSecretsRepository(ctx context.Context, userID int) ([]model.SecretResponse, error) {
	query := `SELECT id, key, created_at FROM secrets WHERE user_id = $1`
	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return []model.SecretResponse{}, err
	}

	var secrets []model.SecretResponse
	for rows.Next() {
		var s model.SecretResponse
		err := rows.Scan(
			&s.ID,
			&s.Key, 
			&s.Created_at,
		)
		if err != nil {
            return nil, err
        }

		secrets = append(secrets, s)
	}

	if err := rows.Err(); err != nil {
        return nil, err
    }

	return secrets, nil
}