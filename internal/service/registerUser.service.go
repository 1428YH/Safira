package service

import (
	"context"
	"errors"
	"fmt"
	"safira/internal/auth"
	"safira/internal/model"
	"safira/internal/repository"
	"safira/internal/validator"
)

var ErrUserAlreadyExists = errors.New("user already exists")

func RegisterServiceUser(ctx context.Context ,req validator.UserRegister, repo *repository.Repo) (model.User, error) {
	exists, err := repo.UserExists(ctx, req.Email)
	if err != nil {
		return model.User{}, fmt.Errorf("checking user existence: %v", err)
	}
	if exists {
		return model.User{}, fmt.Errorf("%w: %s", ErrUserAlreadyExists, req.Email)
	}

	hash, err := auth.Hash(req.Password)
	if err != nil {
		return model.User{}, err
	}

	user := model.User {
		Email: req.Email,
		PasswordHash: hash,
	}

	err = repo.CreateUserRepository(ctx, &user)
	if err != nil {
		return model.User{}, err
	}

	return user, nil
}