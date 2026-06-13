package login

import "context"

type Request struct {
	Email    string
	Password string
}

type Response struct {
	Token string
}

type UseCase interface {
	Execute(ctx context.Context, req Request) (Response, error)
}
