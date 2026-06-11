package repository

import (
	"context"
	"errors"
	"fmt"
	"safira/internal/model"
)

func (r *Repo) CreateUser(u model.User, ctx context.Context) error {
	var exists bool
	err := r.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)`, u.Email).Scan(&exists)
	if err != nil {
		return fmt.Errorf("failed to check user existence: %w", err)
	}
	if exists {
		return errors.New("This user already exists")
	}

	_, err = r.pool.Exec(ctx, `INSERT INTO users (email, password) VALUES ($1, $2)` ,
	u.Email,
	u.Password,
	)
	if err != nil {
		return fmt.Errorf("failed to insert user into DB: %w", err)
	}

	return nil
} 