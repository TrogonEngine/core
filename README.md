# Trogon Core

Run the simulation loop, schedule systems and replay sessions. See [plugin contracts](contracts) and [scene storage](world).

After component changes, run `go generate ./...` and review [schema.lock](schema.lock).

Go 1.27.1 · `GOWORK=off CGO_ENABLED=0 go test -short ./...`

[Trogon SDK](https://github.com/TrogonEngine/trogon) · No project-wide license selected.
