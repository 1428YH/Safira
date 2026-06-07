package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"safira/internal/model"
)

func (r *Repo) GetUserPassword(u model.User, ctx context.Context) (string, error) {
	var hash string

	err := r.pool.QueryRow(ctx, `SELECT password FROM users WHERE email = $1`, u.Email).Scan(&hash)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", fmt.Errorf("invalid email or password")
		}
		return "", fmt.Errorf("query failed: %w", err)
	}

	return hash, nil
}