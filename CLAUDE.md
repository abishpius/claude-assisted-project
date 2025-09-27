# Claude Configuration

This file contains configuration and commands for Claude Code.

## Project: Coding Village Builder Game

A game where players build villages by completing coding challenges.

## Project Commands

### Build Commands
```bash
go build -o bin/server ./cmd/server
go build -o bin/cli ./cmd/cli
```

### Test Commands
```bash
go test ./...
go test -v ./...
```

### Lint Commands
```bash
golangci-lint run
go vet ./...
go fmt ./...
```

### Type Check Commands
```bash
go mod tidy
go mod verify
```

### Run Commands
```bash
# Run server
go run ./cmd/server

# Run CLI client
go run ./cmd/cli
```

## Project Information

- **Language**: Go
- **Framework**: Standard library + third-party packages
- **Package Manager**: Go modules
- **Database**: Firestore (primary), Redis (cache)
- **Deployment**: Google Cloud Run

## Prerequisites

1. Install Go: https://golang.org/doc/install
2. Install golangci-lint: https://golangci-lint.run/usage/install/

## Architecture

```
Frontend (CLI/Web) <--HTTP--> Go API (Cloud Run) <---> Firestore/Redis
                                     |
                                     |---> Code Challenge Evaluator
                                     |---> Resource Calculator
```

## Notes

- Keep everything in Go as much as possible
- Use standard library where feasible
- Microservices approach for scalability
- keep this entire project as much as possible in the Golang language