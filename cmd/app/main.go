package main

import (
	"log"
	"net/http"

	"github.com/USERNAME/REPONAME/gen/users/v1/usersv1connect"
	usersapi "github.com/USERNAME/REPONAME/internal/api/users"
	"github.com/USERNAME/REPONAME/internal/app/users/login"
	"github.com/USERNAME/REPONAME/internal/app/users/register"
	"github.com/USERNAME/REPONAME/internal/infra/db/postgres"

	"connectrpc.com/connect"
	"connectrpc.com/grpchealth"
	"connectrpc.com/otelconnect"
	"github.com/bufbuild/protovalidate-go"
	protovalidate_connect "github.com/bufbuild/protovalidate-go/interceptor"
	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"
)

type dummyHasher struct{}
func (d dummyHasher) Hash(p string) (string, error) { return p + "_hashed", nil }
func (d dummyHasher) Compare(hash, p string) error { return nil }

type dummyTokenGen struct{}
func (d dummyTokenGen) GenerateToken(userID string) (string, error) { return "jwt_token", nil }

func main() {
	validator, err := protovalidate.New()
	if err != nil {
		log.Fatalf("failed to initialize validator: %v", err)
	}

	otelInterceptor, _ := otelconnect.NewInterceptor()
	interceptors := connect.WithInterceptors(
		otelInterceptor,
		protovalidate_connect.NewInterceptor(validator),
	)

	repo := postgres.NewUserRepo()
	hasher := dummyHasher{}
	tokenGen := dummyTokenGen{}
	
	registerUC := register.NewUseCase(repo, hasher)
	loginUC := login.NewUseCase(repo, hasher, tokenGen)
	
	usersHandler := usersapi.NewHandler(registerUC, loginUC)

	mux := http.NewServeMux()
	
	path, handler := usersv1connect.NewUserServiceHandler(usersHandler, interceptors)
	mux.Handle(path, handler)

	healthCheck := grpchealth.NewStaticChecker(usersv1connect.UserServiceName)
	healthPath, healthHandler := grpchealth.NewHandler(healthCheck)
	mux.Handle(healthPath, healthHandler)

	log.Println("Listening on :8080")
	err = http.ListenAndServe(
		":8080",
		h2c.NewHandler(mux, &http2.Server{}),
	)
	if err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
