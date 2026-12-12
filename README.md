# Trogon Core

Runtime, scheduler, replay, shared contracts and world storage for Trogon.

Use the root package for the simulation loop. Its imports stay within the Go standard library and its own runtime packages. The contracts in `contracts/` define plugin boundaries. The `world` package implements scene storage. Run `go generate ./...` and review `schema.lock` after component changes.

## Development

Use Go 1.27.1. To test the pinned dependencies in a standalone checkout, run

```sh
GOWORK=off CGO_ENABLED=0 go test -short ./...
```

Extracted from [Trogon](https://github.com/TrogonEngine/trogon/commit/397f5c803608bfee4ca7b4846186c48aba93b707). See the [SDK](https://github.com/TrogonEngine/trogon) for the module map and integration checks. No project-wide licence has been selected.
