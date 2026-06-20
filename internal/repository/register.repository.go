package repository

import (
	"context"
	"errors"
	"fmt"
	"safira/internal/model"

	"github.com/jackc/pgx/v5/pgconn"
)

func (r *Repo) CreateUserRepo(u model.User, ctx context.Context) error {
	_, err := r.pool.Exec(ctx, 
		`INSERT INTO users (email, password) VALUES ($1, $2)`,
		u.Email,
		u.PasswordHash,
	); 
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return fmt.Errorf("email is busy: %w", err)
	}
	
	if err != nil {
		return fmt.Errorf("failed to insert incident into DB: %w", err)
	} 

	return nil
}