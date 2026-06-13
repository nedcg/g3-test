package register

import "context"

type Request struct {
	Email    string
	Password string
}

type Response struct {
	UserID string
}

type UseCase interface {
	Execute(ctx context.Context, req Request) (Response, error)
}
