package repository

import (
	"context"
	"errors"
	"fmt"
	"safira/internal/model"

	"github.com/jackc/pgx/v5"
)

func (r *Repo) GetUserRepo(email string, ctx context.Context) (model.User, error){
	var user model.User

	err := r.pool.QueryRow(ctx, `SELECT id, email, password FROM users WHERE email = $1`, email).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.User{}, fmt.Errorf("user not found: %w", err)
		}
		return model.User{}, fmt.Errorf("failed to select user into DB: %w", err)
	}
	
	return user, nil
}