package login

import (
	"context"
	"errors"

	"github.com/USERNAME/REPONAME/internal/core"
)

type repository interface {
	GetUserByEmail(ctx context.Context, email string) (core.User, error)
}

type passwordHasher interface {
	Compare(hash, password string) error
}

type tokenGenerator interface {
	GenerateToken(userID string) (string, error)
}

type useCase struct {
	repo      repository
	hasher    passwordHasher
	tokenGen  tokenGenerator
}

func NewUseCase(repo repository, hasher passwordHasher, tokenGen tokenGenerator) UseCase {
	return &useCase{repo: repo, hasher: hasher, tokenGen: tokenGen}
}

func (uc *useCase) Execute(ctx context.Context, req Request) (Response, error) {
	user, err := uc.repo.GetUserByEmail(ctx, req.Email)
	if err != nil {
		return Response{}, errors.New("invalid credentials")
	}

	if err := uc.hasher.Compare(user.Password, req.Password); err != nil {
		return Response{}, errors.New("invalid credentials")
	}

	token, err := uc.tokenGen.GenerateToken(user.ID)
	if err != nil {
		return Response{}, err
	}

	return Response{Token: token}, nil
}
