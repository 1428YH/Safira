package service

import (
	"context"
	"errors"
	"fmt"
	"safira/internal/crypto"
	"safira/internal/model"
	"safira/internal/repository"
	"safira/internal/validator"
)

var ErrSecretAlreadyExists = errors.New("secret already exists")

func CreateSecret(ctx context.Context, req validator.SecretRequest, userID int, repo *repository.Repo) (model.Secret, error) {
	exits, err := repo.SecretExists(ctx, userID, req.Key)
	if err != nil {
		return model.Secret{}, fmt.Errorf("checking user existence: %v", err)
	}
	if exits {
		return model.Secret{}, fmt.Errorf("%w: %s", ErrSecretAlreadyExists, req.Key)
	}

	value, err := crypto.Encrypt(req.Value)
	if err != nil {
		return model.Secret{}, fmt.Errorf("failed to encrypt value: %v", err)
	}

	secret := model.Secret{
		Key:   req.Key,
		Value: value,
	}

	err = repo.CreateSecretRepository(ctx, &secret, userID)
	if err != nil {
		return model.Secret{}, err
	}

	return secret, nil
}

func GetSecrets(ctx context.Context, userID int, repo *repository.Repo) ([]model.SecretResponse, error) {
	return repo.GetSecretsRepository(ctx, userID)
}

func GetSecretByKey(ctx context.Context, userID int, key string, repo *repository.Repo) (string, error) {
	secret, err := repo.GetSecretRepositoty(ctx, userID, key)
	if err != nil {
		return "", err
	}

	return crypto.Decrypt(secret)
}

func DeleteSecret(ctx context.Context, userID int, key string, repo *repository.Repo) error {
	return repo.DeleteSecretRepository(ctx, userID, key)
}