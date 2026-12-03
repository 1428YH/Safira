package repository

import (
	"context"
	"errors"
	"fmt"
	"safira/internal/model"

	"github.com/jackc/pgx/v5"
)

var ErrUserNotFound = errors.New("user not found")

func (r *Repo) GetUserByEmail(ctx context.Context, email string) (model.User, error) {
	var u model.User

	query := `SELECT id, email, password_hash FROM users WHERE email = $1`
	err := r.pool.QueryRow(ctx, query, email).Scan(&u.ID, &u.Email, &u.PasswordHash)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.User{}, fmt.Errorf("%w: %s", ErrUserNotFound, email)
		}

		return model.User{}, fmt.Errorf("failed to get user: %w", err)
	}

	return u, nil
}
