package repository

import (
	"context"
	"fmt"
	"safira/internal/model"
)

func (r *Repo) CreateUser(u model.User, ctx context.Context) error {
	_, err := r.pool.Exec(ctx, `INSERT INTO users (email, password) VALUES ($1, $2)` ,
	u.Email,
	u.Password,
	)
	if err != nil {
		return fmt.Errorf("failed to insert user into DB: %w", err)
	}

	return nil
} 