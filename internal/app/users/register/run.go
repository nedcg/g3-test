package register

import (
	"context"
	"errors"
	"time"

	"github.com/USERNAME/REPONAME/internal/core"
	"github.com/google/uuid"
)

type repository interface {
	CreateUser(ctx context.Context, user core.User) error
	GetUserByEmail(ctx context.Context, email string) (core.User, error)
}

type passwordHasher interface {
	Hash(password string) (string, error)
}

type useCase struct {
	repo   repository
	hasher passwordHasher
}

func NewUseCase(repo repository, hasher passwordHasher) UseCase {
	return &useCase{repo: repo, hasher: hasher}
}

func (uc *useCase) Execute(ctx context.Context, req Request) (Response, error) {
	_, err := uc.repo.GetUserByEmail(ctx, req.Email)
	if err == nil {
		return Response{}, errors.New("email already exists")
	}

	hashed, err := uc.hasher.Hash(req.Password)
	if err != nil {
		return Response{}, err
	}

	user := core.User{
		ID:        uuid.New().String(),
		Email:     req.Email,
		Password:  hashed,
		CreatedAt: time.Now().UTC(),
	}

	if err := uc.repo.CreateUser(ctx, user); err != nil {
		return Response{}, err
	}

	return Response{UserID: user.ID}, nil
}
