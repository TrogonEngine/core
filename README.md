# Trogon Core

Run the simulation loop, schedule systems and replay sessions. See [plugin contracts](contracts) and [scene storage](world).

After component changes, run `go generate ./...` and review [schema.lock](schema.lock).

Go 1.27.1 · `GOWORK=off CGO_ENABLED=0 go test -short ./...`

[Trogon SDK](https://github.com/TrogonEngine/trogon) · No project-wide license selected.

## Morph targets

[`gfx.morph_weights`](contracts/gfx/morph.go) blends an entity's mesh towards
its morph targets, by name. Any code may set the weights, each tick and without
allocating:

```go
w, err := gfx.NewMorphWeights("smile", "blink") // up to 64 names
w.Set("smile", .5)
blink := w.Index("blink") // look a name up once when many are set
w.SetAt(blink, 1)
```

Names that the mesh lacks are ignored, and targets that are not named keep the
mesh's default weight. An instance shows its 16 strongest weights.

## Releases

This module has its own [version](VERSION). A release tag must match that file. The [SDK](https://github.com/TrogonEngine/trogon) tests compatible updates before adopting them.

[Changelog](CHANGELOG.md) · [Release policy](https://github.com/TrogonEngine/trogon/blob/main/docs/versions.md)
