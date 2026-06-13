package users

import (
	"context"

	usersv1 "github.com/USERNAME/REPONAME/gen/users/v1"
	"github.com/USERNAME/REPONAME/gen/users/v1/usersv1connect"
	"github.com/USERNAME/REPONAME/internal/app/users/login"
	"github.com/USERNAME/REPONAME/internal/app/users/register"

	"connectrpc.com/connect"
)

type Handler struct {
	registerUC register.UseCase
	loginUC    login.UseCase
}

func NewHandler(registerUC register.UseCase, loginUC login.UseCase) usersv1connect.UserServiceHandler {
	return &Handler{
		registerUC: registerUC,
		loginUC:    loginUC,
	}
}

func (h *Handler) Register(ctx context.Context, req *connect.Request[usersv1.RegisterRequest]) (*connect.Response[usersv1.RegisterResponse], error) {
	appResp, err := h.registerUC.Execute(ctx, register.Request{
		Email:    req.Msg.Email,
		Password: req.Msg.Password,
	})
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}

	return connect.NewResponse(&usersv1.RegisterResponse{
		UserId: appResp.UserID,
	}), nil
}

func (h *Handler) Login(ctx context.Context, req *connect.Request[usersv1.LoginRequest]) (*connect.Response[usersv1.LoginResponse], error) {
	appResp, err := h.loginUC.Execute(ctx, login.Request{
		Email:    req.Msg.Email,
		Password: req.Msg.Password,
	})
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err)
	}

	return connect.NewResponse(&usersv1.LoginResponse{
		Token: appResp.Token,
	}), nil
}
