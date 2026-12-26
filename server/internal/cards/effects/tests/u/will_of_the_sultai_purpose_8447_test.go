package testsu

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #8447: Will of the Sultai's counters bullet declares its pick a benefit,
// so a bot aims the counters and trample at its own creature.
func TestWillOfTheSultaiCountersBulletIsABenefit(t *testing.T) {
	spec, ok := effects.Lookup("951a0e34-e610-477f-b441-6680df55a29b")
	if !ok || spec.Modes == nil || len(spec.Modes.Options) != 2 {
		t.Fatalf("Will of the Sultai is not registered with two modes")
	}
	if p := spec.Modes.Options[0].Purpose; p.Targets != nil {
		t.Errorf("the mill bullet declares targets %+v", p.Targets)
	}
	ts := spec.Modes.Options[1].Purpose.Targets
	if ts == nil || len(*ts) != 1 {
		t.Fatalf("the counters bullet declares %+v", ts)
	}
	tp := (*ts)[0]
	if tp.Slot != 0 || tp.Lasting != game.TargetBenefit || tp.UntilEndOfTurn != game.TargetBenefit || tp.Pump == nil || len(tp.Pump.Keywords) != 1 || tp.Pump.Keywords[0] != "trample" {
		t.Errorf("the counters bullet declares %+v", tp)
	}
	// The X is one counter per land the caster controls, counted at
	// resolution.
	if tp.CountersPerControlled != "land" {
		t.Errorf("the counters bullet counts %q; want \"land\"", tp.CountersPerControlled)
	}
}
