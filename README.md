# Trogon Core

The runtime under every other Trogon module: the app and its plugins, the fixed-tick clock, the system scheduler, worlds and entities, scripts and replay. It opens no window and draws nothing.

[Documentation](https://trogonengine.github.io/docs/core/) · [All modules](https://trogonengine.github.io/docs/#modules) · [Changelog](CHANGELOG.md)

## Install

```sh
go get github.com/trogonengine/core@latest
```

Needs Go 1.27 or later.

## Write a plugin

A game is a list of plugins. Each one registers systems, and the app runs them in a checked order.

```go
package main

import (
	"fmt"
	"log"
	"time"

	"github.com/trogonengine/core"
	"github.com/trogonengine/core/world"
)

// Bell rings once a second of simulation time.
type Bell struct {
	core.BasePlugin
	ticks int
}

func (*Bell) ID() string { return "game.bell" }

func (b *Bell) Build(app *core.App) error {
	return app.AddSystem(core.FixedUpdate, core.System{
		Name: "game.bell",
		Run: func(*core.SystemCtx) {
			if b.ticks++; b.ticks%60 == 0 {
				fmt.Println("ding at tick", b.ticks)
			}
		},
	})
}

func main() {
	app := core.NewApp(world.New(), &Bell{})
	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
	defer app.Shutdown()
	app.Clock().SetPaused(true) // ask for ticks instead of following real time
	for range 120 {
		app.Clock().RequestTicks(1)
		if err := app.Frame(time.Millisecond); err != nil {
			log.Fatal(err)
		}
	}
}
```

It prints `ding at tick 60` and `ding at tick 120`. A system lists the components and resources it reads and writes. Two systems that conflict must be ordered with `After` or `Before`, or the app refuses to start.

## Packages

| Package | What it does |
| --- | --- |
| [`core`](.) | App, plugins, stages, clock, input, events, tasks and commands |
| [`world`](world) | The world plugin: entities, components, hierarchy and saves |
| [`contracts`](contracts) | Types that modules share without importing each other: `world`, `physics`, `gfx`, `assets`, `audio`, `platform`, `ui`, `perf` and `agent` |
| [`script`](script) | Coroutines that belong to an entity and run in spawn order |
| [`vec`](vec) | Batch math for hot loops |
| [`tools/schemagen`](tools/schemagen) | Generates component schemas, accessors and serializers |

## Change a component

Run `go generate ./...` and review [schema.lock](schema.lock). It records every component and field ID ever issued.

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

## Same results on every processor

A replay and an online game need the simulation to give the same bits on amd64
and arm64. Go may fuse `x*y + z` into one instruction that rounds once, and
does so on arm64, so a simulation:

- writes `float64(x*y) + z`, and converts a product that a function returns;
- takes `Sin`, `Cos`, `Atan2` and `Hypot` from `core/exact`, not from `math`;
- does without the `mgl32` functions that sum products, such as `Len`, `Cross`
  and `Quat.Rotate`.

`exacttest.Check(t, []string{"./..."})` compiles the packages for arm64 and
fails for each place that breaks these rules.

## Test

```sh
GOWORK=off CGO_ENABLED=0 go test -short ./...
```

## Releases and license

Trogon is before 1.0, so a release can change an API or a file format in place. Each module has its own [version](VERSION) and tag. The [SDK](https://github.com/TrogonEngine/trogon) tests updates before it adopts them. See the [release policy](https://github.com/TrogonEngine/trogon/blob/main/docs/versions.md).

No license has been chosen for this module yet.
