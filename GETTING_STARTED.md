# Run a simulation with Core

The runtime under every other Trogon module: the app and its plugins, the fixed-tick clock, the system scheduler, worlds and entities, scripts and replay. It opens no window and draws nothing.

[Documentation](https://trogonengine.github.io/docs/core/) · [All modules](https://trogonengine.github.io/docs/modules/) · [Changelog](https://trogonengine.github.io/docs/changelogs/core/)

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
		panic(err)
	}
	defer app.Shutdown()
	app.Clock().SetPaused(true) // ask for ticks instead of following real time
	for range 120 {
		app.Clock().RequestTicks(1)
		if err := app.Frame(0); err != nil {
			panic(err)
		}
	}
}
```

It prints `ding at tick 60` and `ding at tick 120` at the default tick rate. The [world plugin](world) provides entities and scene storage. You can omit it for a counter like this.

1. Embed [`core.BasePlugin`](plugin.go) and give the plugin a unique `ID`. Declare required capabilities in `Requires`. Each capability has one provider.
2. Register systems in `Build`. Each [system](system.go) lists the shared components and resources it reads and writes. Order conflicting systems in the same stage with `After` or `Before`, or the app refuses to start.
3. Acquire resources in `Init`. If it fails, release anything you acquired before returning the error. The app calls `Shutdown` on successfully initialized plugins in reverse order.

## Control simulation time

The [clock](clock.go) defaults to 60 ticks per second and a catch-up limit of four ticks per frame. Change these defaults with [`App.SetFrameConfig`](frame.go) before `Start`. Use the same tick rate when recording and replaying.

- For real-time play, pass elapsed time to `App.Frame`. Check `Clock.Dropped()` for simulation time discarded by the catch-up limit.
- For exact steps, pause the clock and call `RequestTicks(n)`. The clock ignores elapsed time while processing the queue. `RequestedTicks()` reports how many ticks remain queued. The [engine guide](https://trogonengine.github.io/docs/tutorials/first-program/) uses one tick per frame to simulate a falling crate.
- A custom [`TickDriver`](frame.go) receives the number of ticks due after `PreUpdate` and chooses how many to run. A networked game can wait for input or restore a checkpoint and simulate ticks again.

Run the [counter example](example_test.go) from this repository. It requests six ticks. With the default driver, the first frame runs four and leaves two for the next frame.

```sh
GOWORK=off CGO_ENABLED=0 go test -run '^ExampleClock_RequestTicks$' -v .
```

## Packages

| Package | What it does |
| --- | --- |
| [`core`](.) | App, plugins, stages, clock, input, events, tasks and commands |
| [`world`](world) | The world plugin: entities, components, hierarchy and saves |
| [`contracts`](contracts) | Types that modules share without importing each other: `world`, `physics`, `gfx`, `assets`, `audio`, `platform`, `ui`, `perf` and `agent` |
| [`script`](script) | Coroutines that belong to an entity and run in spawn order |
| [`exact`](exact) | Math for matching simulation results across processors |
| [`vec`](vec) | Batch math for hot loops |
| [`tools/schemagen`](tools/schemagen) | Generates component schemas, accessors and serializers |

## Change a component

The shared interfaces and component IDs live in [contracts](contracts). Run `go generate ./...` and review the generated files and [schema.lock](schema.lock). The lock records every component and field ID ever issued.

## Morph targets

[`gfx.morph_weights`](contracts/gfx/morph.go) blends an entity's mesh towards
its morph targets, by name. Any code may set the weights, each tick and without
allocating:

```go
w, err := gfx.NewMorphWeights("smile", "blink") // up to 64 names
if err != nil {
	return err
}
w.Set("smile", .5)
blink := w.Index("blink") // look a name up once when many are set
w.SetAt(blink, 1)
```

Names that the mesh lacks are ignored, and targets that are not named keep the
mesh's default weight. An instance shows the 16 weights with the largest absolute values. If you look up a name supplied at runtime, check that `Index` returned a nonnegative index before calling `SetAt`.

## Same results on every processor

A replay and an online game need the simulation to give the same bits on amd64
and arm64. Go may fuse `x*y + z` into one instruction that rounds once, and
does so on arm64, so a simulation:

- writes `float64(x*y) + z`, and converts a product that a function returns;
- takes `Sin`, `Cos`, `Atan2` and `Hypot` from `core/exact`, not from `math`;
- does without the `mgl32` functions that sum products, such as `Len`, `Cross`
  and `Quat.Rotate`.

[`exacttest.Check(t, []string{"./..."})`](exact/exacttest) compiles the packages for arm64 and
fails for each place that breaks these rules. Run the tests without `-short` to include this check.

## Test

```sh
GOWORK=off CGO_ENABLED=0 go test -short ./...
```

## Releases and license

Trogon is before 1.0, so a release can change an API or a file format in place. Each module has its own [version](VERSION) and tag. The [SDK](https://trogonengine.github.io/docs/trogon/) tests updates before it adopts them. See the [release policy](https://trogonengine.github.io/docs/trogon/versions/).

No license has been chosen for this module yet.
