# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

```bash
# Run the main program
go run main.go

# Build the main program
go build .

# Run tests
go test ./...

# Run a single test
go test -run TestName ./path/to/package
```

For the `cat-service` submodule:
```bash
cd cat-service
go build .
go test ./...
```

## Architecture

This is a multi-module Go project at an early stage:

- **Root module** (`github.com/Justin-K-Ellis/cat-simulator.go`): Entry point in `main.go`. Currently minimal.
- **`cat-service/`**: A separate Go module (`cat-service`) containing the core domain logic. Defines the `Cat` struct and functions for creating/modifying cats.

The two modules are independent — `cat-service` is not yet imported by the root module. Future work will likely wire them together.

### Cat domain model (`cat-service/cat-service.go`)
- `Cat` struct: `Name`, `Color`, `Sex`, `IsNeutered`, `HappinessLevel` (default 1), `IsPurring` (default false)
- `create(...)`: constructs a `Cat` with defaults
- `updateName(cat *Cat, newName string)`: mutates cat name via pointer
