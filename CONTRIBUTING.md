# Contributing to AB-Controller

Thank you for your interest in contributing. This document describes how to set up a development environment, the conventions we follow, and the process for submitting changes.

## Before you start

- For security vulnerabilities, do **not** open a public issue. Follow the process in [SECURITY.md](SECURITY.md).
- For significant changes, open an issue to discuss the approach before writing code.
- All contributions are subject to the [Apache 2.0 License](LICENSE).

## Development environment

**Requirements:**

- Go 1.24 or higher
- PostgreSQL 14–17
- `staticcheck`: `go install honnef.co/go/tools/cmd/staticcheck@latest`
- `gosec`: `go install github.com/securego/gosec/v2/cmd/gosec@latest`
- `govulncheck`: `go install golang.org/x/vuln/cmd/govulncheck@latest`

**Build:**

```sh
go build ./...
```

**Test (with race detector):**

```sh
go test -race ./...
```

**Vet and lint:**

```sh
go vet ./...
staticcheck ./...
gosec ./...
govulncheck ./...
```

## Conventions

- `go fmt` is mandatory. CI will fail on unformatted code.
- All authorization checks belong in middleware, never in handlers.
- Database queries use parameterized statements only. String concatenation in SQL is forbidden.
- Logging uses structured JSON (`log/slog`). Secrets must never appear in log output.
- Tests run with the race detector enabled. Do not disable it.
- Keep commits small and focused. One logical change per commit.
- Every commit must pass the full CI pipeline.

## Submitting a pull request

1. Fork the repository and create a branch from `main`.
2. Make your changes, following the conventions above.
3. Ensure `go test -race ./...`, `go vet ./...`, `staticcheck ./...`, `gosec ./...`, and `govulncheck ./...` all pass locally.
4. Open a pull request against `main` with a clear description of what changes and why.
5. A maintainer will review and provide feedback. Address review comments in new commits rather than force-pushing, to keep the review history readable.

## Reporting bugs

Open a GitHub issue with:

- AB-Controller version
- Go version and OS
- Steps to reproduce
- Expected vs. actual behavior
- Relevant log output (with any sensitive values redacted)
