package game

import "testing"

// speed_footprint_test.go — #8545: a player's speed in the trigger-order
// check. The speed trigger's increase writes it; "where X is your speed"
// reads it.

var (
	increaseSpeed   = FootprintStep{Kind: FootprintIncreaseSpeed}
	countersBySpeed = FootprintStep{Kind: FootprintCounterOnTargets, Counter: CounterPlusOne, AmountFromSpeed: true}
)

func TestSpeedIncreaseCommutesWithWhatDoesNotReadSpeed(t *testing.T) {
	f := newCondFixture(t)
	f.g.SetSpeedForTest(f.me.ID, 2)
	f.g.WithWriteLock(func() {
		up := f.mustAccess(t, increaseSpeed)
		if !up.speedWrites[f.me.ID] || !up.emits[EventSpeedChanged] {
			t.Fatalf("the increase writes %v and emits %v", up.speedWrites, up.emits)
		}
		for _, other := range []struct {
			name string
			step FootprintStep
		}{
			{"a draw", drawOne},
			{"a gain", gainOne},
			{"the monarch", FootprintStep{Kind: FootprintMonarch}},
			{"a second increase", increaseSpeed},
		} {
			if r := f.conflict(up, f.mustAccess(t, other.step)); r != "" {
				t.Errorf("beside %s: %q, want none", other.name, r)
			}
		}
	})
}

func TestCountersBySpeedTieWithAnIncreaseOfThatSpeed(t *testing.T) {
	f := newCondFixture(t)
	f.g.SetSpeedForTest(f.me.ID, 2)
	f.g.SetSpeedForTest(f.opp.ID, 2)
	f.g.WithWriteLock(func() {
		read := f.mustAccess(t, countersBySpeed)
		if !read.speedReads[f.me.ID] {
			t.Fatalf("the counters read speed %v", read.speedReads)
		}
		if r := f.conflict(read, f.mustAccess(t, increaseSpeed)); r != TriggerOrderReasonCondition {
			t.Errorf("beside an increase of the same speed: %q, want %q", r, TriggerOrderReasonCondition)
		}
		if r := f.conflict(read, f.mustAccess(t, drawOne)); r != "" {
			t.Errorf("beside a draw: %q, want none", r)
		}
		// Another player's increase changes a speed the counters don't read.
		theirs := newTriggerAccess(f.opp.ID)
		if !f.g.addIncreaseSpeedLocked(&theirs, f.opp.ID) {
			t.Fatal("the check refused the opponent's increase")
		}
		if r := f.conflict(read, theirs); r != "" {
			t.Errorf("beside another player's increase: %q, want none", r)
		}
	})
}

// A permanent that can read a speed ("Start your engines!", a max speed
// ability) could change what it gives as the speed moves, so the increase
// is left undescribed.
func TestSpeedIncreaseIsRefusedBesideASpeedReader(t *testing.T) {
	f := newCondFixture(t)
	f.g.SetSpeedForTest(f.me.ID, 3)
	pushSpeedPermanent(t, f.g, f.opp)
	f.g.WithWriteLock(func() {
		if _, ok := f.access(t, increaseSpeed); ok {
			t.Error("the increase was described beside a permanent that starts its engines")
		}
	})
}

func TestSpeedIncreaseBodyDeclaresTheIncrease(t *testing.T) {
	steps, ok := delayedBodyFootprintOf(SpeedIncreaseBody.Key())
	if !ok || len(steps) != 1 || steps[0].Kind != FootprintIncreaseSpeed || !delayedBodyIsControllerKeyed(SpeedIncreaseBody.Key()) {
		t.Errorf("speed/increase declares %+v (ok %v), want the controller's FootprintIncreaseSpeed", steps, ok)
	}
}
