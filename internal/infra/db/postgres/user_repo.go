package postgres

import (
	"context"

	"github.com/USERNAME/REPONAME/internal/core"
)

type UserRepo struct {
	// queries *sqlcgen.Queries
}

func NewUserRepo() *UserRepo {
	return &UserRepo{}
}

func (r *UserRepo) CreateUser(ctx context.Context, user core.User) error {
	return nil
}

func (r *UserRepo) GetUserByEmail(ctx context.Context, email string) (core.User, error) {
	return core.User{}, nil
}
