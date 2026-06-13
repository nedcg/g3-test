# AI Agent Guidelines for this Repository

1. **Architecture:** Domain -> Application -> Infrastructure/API.
2. **Vertical Slices:** When adding a feature, create `req.go`, `run.go`, and `run_test.go` in `internal/app/<feature>/<usecase>/`.
3. **Interface Segregation:** Define *private interfaces* within the Application layer (`run.go`) for any infrastructure dependencies.
4. **Mocking:** Run `mockery` to generate mocks for any new private interfaces before writing tests (`inpackage: true`).
5. **Unit Testing:** Write tests in the same package as the code (do not use `_test` suffix). Always call `t.Parallel()` at the beginning of each test. Always use `t.Context()` instead of `context.Background()`.
6. **E2E Testing:** E2E tests are located in `cmd/<app>/main_test.go` using `testcontainers-go` and `testing.M` to spin up real Docker infrastructure for integration tests. Migrations run automatically against the testcontainer DB.
7. **API:** Use Protobuf and Connect RPC. Map RPC requests to Application layer requests in `internal/api/`. Use `protovalidate` annotations in `.proto` files for validation. The gRPC health checking protocol is mounted by default.
8. **Database & Migrations:** Write database migrations in `sql/migrations/` using `goose`. Write SQL queries in `sql/queries/`, generate with `sqlc`, and implement the private repository interfaces in `internal/infra/db/postgres/`.
