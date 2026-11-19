package service

import (
	"context"
	"errors"
	"fmt"
	"safira/internal/auth"
	"safira/internal/repository"
	"safira/internal/validator"
)

var ErrInvalidCredentials = errors.New("invalid credentials")

func LoginServiceUser(ctx context.Context, req validator.UserLogin, repo *repository.Repo) (string, error) {
	user, err := repo.GetUserByEmail(ctx, req.Email)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return "", ErrInvalidCredentials
		}
		return "", fmt.Errorf("failed to get user: %v", err)
	}

	err = auth.ComparePasswordAndHash(req.Password, user.PasswordHash)
	if err != nil {
		return "", ErrInvalidCredentials
	}

	token, err := auth.GenerateToken(user.ID)
	if err != nil {
		return "", err
	}

	return token, err
}
