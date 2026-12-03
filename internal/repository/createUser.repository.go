package repository

import (
	"context"
	"fmt"
	"safira/internal/model"
)

func (r *Repo) CreateUserRepository(ctx context.Context, u *model.User) error {
	query := `INSERT INTO users (email, password_hash) VALUES($1, $2) RETURNING id`
	err := r.pool.QueryRow(ctx, query, u.Email, u.PasswordHash).Scan(&u.ID)
	if err != nil {
		return fmt.Errorf("failed to request into DB: %v", err)
	}

	return nil
}
