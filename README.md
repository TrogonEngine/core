# Trogon Core

Run a fixed-tick simulation, schedule systems and replay sessions. The runtime can run without a window. Import `github.com/trogonengine/core` and add the [world plugin](world) when you need entities and scene storage.

## Write a plugin

This [runnable example](example_test.go) registers a counter and requests six ticks. The first frame runs four, leaving two for the next frame. Run it from this repository with Go 1.27.1.

```sh
GOWORK=off CGO_ENABLED=0 go test -run '^ExampleClock_RequestTicks$' -v .
```

1. Embed [`core.BasePlugin`](plugin.go) and give the plugin a unique `ID`. Register systems in `Build`. Put simulation rules in `FixedUpdate`, which can run several times per frame.
2. Pass the plugin to `core.NewApp` and call `Start`. Declare required capabilities in `Requires` and provide each capability once. Systems that access the same data need [access declarations](schedule.go) and an explicit order when their writes conflict.
3. Acquire resources in `Init`. If it fails, release anything you acquired before returning the error. The app calls `Shutdown` on successfully initialized plugins in reverse order.

## Control simulation time

The [clock](clock.go) defaults to 60 ticks per second and at most four ticks per frame. Change either with [`App.SetFrameConfig`](frame.go) before starting. Use the same tick rate when recording and replaying.

- For real-time play, pass the elapsed time to `App.Frame`. Check `Clock.Dropped()` to see how much time the catch-up limit discarded.
- For exact steps, pause the clock and call `RequestTicks(n)`. A frame processing requested ticks ignores elapsed time. Check `RequestedTicks()` for the remaining queue. The [engine guide](https://trogonengine.github.io/docs/guide/#first-program) uses one tick per frame to simulate a falling crate.

## Change a component

The shared interfaces and component IDs live in [contracts](contracts). After a component change, run `go generate ./...` and review [schema.lock](schema.lock) along with the generated code.

```sh
GOWORK=off CGO_ENABLED=0 go test -short ./...
```

[Trogon SDK](https://github.com/TrogonEngine/trogon) · No project-wide license selected.

## Releases

This module has its own [version](VERSION). A release tag must match that file. The [SDK](https://github.com/TrogonEngine/trogon) tests compatible updates before adopting them.

[Changelog](CHANGELOG.md) · [Release policy](https://github.com/TrogonEngine/trogon/blob/main/docs/versions.md)
