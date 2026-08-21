# test-ci

A minimal Go project for exercising a GitHub Actions CI pipeline.

## Layout

- `main.go` — entry point that calls the internal package
- `internal/mathutil/` — small helper package with unit tests
- `.github/workflows/ci.yml` — CI: fmt check, vet, build, test (with `-race`)

## Run

```sh
go run .
go test ./...
```
