package core_test

import (
	"testing"

	"github.com/trogonengine/core"
)

// stepOnlyApp starts an App with the test schema and a step-only play
// world "ws" whose batches land in st.
func stepOnlyApp(t *testing.T, st *store) (*core.App, *core.World) {
	t.Helper()
	app, _ := worldApp(t, core.WorldPlay, st)
	ws, err := app.CreateWorld(core.WorldConfig{Name: "ws", Mode: core.WorldPlay, Seed: 7, StepOnly: true, StateHashInterval: 1})
	if err != nil {
		t.Fatal(err)
	}
	return app, ws
}

func stepApp(t *testing.T, app *core.App, n int) {
	t.Helper()
	for range n {
		if err := (core.ManualDriver{}).Step(app); err != nil {
			t.Fatal(err)
		}
	}
}

// TestStepOnlyWorldTicksOnRequest: a step-only world skips the App's free
// ticks; each requested tick runs once, on an App tick, advancing its own
// tick, draining its batches and taking its automatic hash.
func TestStepOnlyWorldTicksOnRequest(t *testing.T) {
	st := newStore(entA)
	app, ws := stepOnlyApp(t, st)
	var hashed []uint64
	ws.OnStateHash(func(r core.StateHashRecord) { hashed = append(hashed, r.Tick) })
	if _, err := ws.Commands().Submit(&core.Batch{Author: agent, Commands: []core.Command{
		core.SetField(entA, bodyID, fHealth, core.Float32Value(7)),
	}}); err != nil {
		t.Fatal(err)
	}
	h0 := ws.StateHash()
	stepApp(t, app, 10)
	if ws.Tick() != 0 || app.Clock().Tick() != 10 || ws.StateHash() != h0 || len(hashed) != 0 || ws.Ticking() {
		t.Fatalf("free ticks moved the step-only world: tick %d, app %d, hashes %v", ws.Tick(), app.Clock().Tick(), hashed)
	}
	if ws.Commands().Pending() != 1 || st.fields[ref(entA, fHealth)] != core.Float32Value(100) {
		t.Fatal("a batch for the step-only world's next tick applied on a free tick")
	}
	if err := ws.RequestTicks(3); err != nil {
		t.Fatal(err)
	}
	stepApp(t, app, 10)
	if ws.Tick() != 3 || ws.PendingTicks() != 0 || app.Clock().Tick() != 20 {
		t.Fatalf("after 3 requested ticks: tick %d, pending %d, app %d", ws.Tick(), ws.PendingTicks(), app.Clock().Tick())
	}
	if len(hashed) != 3 || hashed[0] != 1 || hashed[2] != 3 {
		t.Errorf("automatic hashes at %v, want its own ticks 1..3", hashed)
	}
	if st.fields[ref(entA, fHealth)] != core.Float32Value(7) {
		t.Error("the queued batch did not apply on the world's first tick")
	}
	// A batch for a tick of its own: tick 3 has run, tick 4 has not.
	set := []core.Command{core.SetField(entA, bodyID, fHealth, core.Float32Value(9))}
	if _, err := ws.Commands().Submit(&core.Batch{Author: agent, Tick: 3, Commands: set}); core.CodeOf(err) != core.CodeInvalid {
		t.Errorf("batch for a past tick of the world: %v", err)
	}
	if _, err := ws.Commands().Submit(&core.Batch{Author: agent, Tick: 4, Commands: set}); err != nil {
		t.Errorf("batch for the world's next tick (the App is at 20): %v", err)
	}
}

// TestStepOnlyHashIgnoresAppClock: the same steps give the same hash
// however many free ticks the App ran before and between them, and
// SetTick rewinds the world without touching the App's clock.
func TestStepOnlyHashIgnoresAppClock(t *testing.T) {
	run := func(free []int) (uint64, *core.App, *core.World) {
		app, ws := stepOnlyApp(t, newStore(entA))
		for _, n := range free {
			stepApp(t, app, n)
			if err := ws.RequestTicks(2); err != nil {
				t.Fatal(err)
			}
			stepApp(t, app, 2)
		}
		return ws.StateHash(), app, ws
	}
	a, _, _ := run([]int{0, 0, 0})
	b, app, ws := run([]int{37, 5, 101})
	if a != b {
		t.Fatalf("hash depends on the App's clock: %x vs %x", a, b)
	}
	if ws.Tick() != 6 {
		t.Fatalf("tick %d, want 6", ws.Tick())
	}
	at := app.Clock().Tick()
	if err := ws.SetTick(2); err != nil {
		t.Fatal(err)
	}
	if ws.Tick() != 2 || app.Clock().Tick() != at {
		t.Errorf("SetTick: world %d, app %d (was %d)", ws.Tick(), app.Clock().Tick(), at)
	}
}

// TestStepOnlyRunsWhilePaused: ticks requested of a step-only world run
// while the App's clock is paused; the App's other play worlds run with
// them, as for any requested clock tick.
func TestStepOnlyRunsWhilePaused(t *testing.T) {
	app, ws := stepOnlyApp(t, newStore(entA))
	app.Clock().SetPaused(true)
	if err := app.Frame(100 * ms); err != nil {
		t.Fatal(err)
	}
	if ws.Tick() != 0 {
		t.Fatal("a paused App ticked the step-only world")
	}
	if err := ws.RequestTicks(2); err != nil {
		t.Fatal(err)
	}
	for range 3 {
		if err := app.Frame(16 * ms); err != nil {
			t.Fatal(err)
		}
	}
	if ws.Tick() != 2 {
		t.Errorf("paused App: step-only world at tick %d, want 2", ws.Tick())
	}
}

// TestStepOnlyRefused: only a play world can be step-only, and only a
// step-only world takes tick requests and SetTick.
func TestStepOnlyRefused(t *testing.T) {
	app, w := worldApp(t, core.WorldPlay, newStore(entA))
	if _, err := app.CreateWorld(core.WorldConfig{Name: "e", Mode: core.WorldEdit, StepOnly: true}); err == nil {
		t.Error("a step-only edit world was created")
	}
	if w.StepOnly() || w.RequestTicks(1) == nil || w.SetTick(3) == nil {
		t.Error("a free-running world took step-only calls")
	}
	if w.Tick() != app.Clock().Tick() {
		t.Error("a free-running world's tick is not the App's")
	}
	_, ws := stepOnlyApp(t, newStore(entA))
	if ws.RequestTicks(-1) == nil {
		t.Error("a negative tick request was taken")
	}
}
