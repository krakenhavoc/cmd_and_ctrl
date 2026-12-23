package heuristic

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
)

const forcingOgre = "Attack heuristic2 with Fire-Field Ogre"

func pickIn(t *testing.T, in aiseat.Input, cfg Config) string {
	t.Helper()
	d, err := NewWithConfig(cfg).Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	return in.Moves[d.Index].Label
}

// TestRaceSendsAnOgreThatForcesABlockItSurvives is #3615 judged47's
// judged-0bdd883b-895-s3: Seacoast Drake races heuristic2 on 2 life, and
// that seat's only blocker, Ancient Hydra 5/1, dies to Fire-Field Ogre's
// first-strike damage before it deals any. The Ogre attacks the race's
// seat; with the switch off the plan keeps it home, as before.
func TestRaceSendsAnOgreThatForcesABlockItSurvives(t *testing.T) {
	in := loadStrengthInput(t, "judged-0bdd883b-895-s3")
	if got := pickIn(t, in, DefaultConfig()); got != forcingOgre {
		t.Errorf("chose %q, want %q", got, forcingOgre)
	}
	off := DefaultConfig()
	off.RaceSendsForcingExtras = false
	if got := pickIn(t, in, off); got != "Pass priority" {
		t.Errorf("switch off: chose %q, want the race's pass, as before", got)
	}
}

// TestRaceKeepsAnOgreAFirstStrikeBlockerKills is the guard: the same
// board with first strike on the Hydra, which then kills the Ogre in the
// same damage step. The Ogre stays home.
func TestRaceKeepsAnOgreAFirstStrikeBlockerKills(t *testing.T) {
	in := loadStrengthInput(t, "judged-0bdd883b-895-s3")
	found := false
	for i := range in.View.Battlefield.Cards {
		if c := &in.View.Battlefield.Cards[i]; c.Name == "Ancient Hydra" {
			c.Abilities = append(c.Abilities, "first strike")
			found = true
		}
	}
	if !found {
		t.Fatal("no Ancient Hydra on the board")
	}
	if got := pickIn(t, in, DefaultConfig()); got == forcingOgre {
		t.Errorf("chose %q into a blocker that kills it", got)
	}
}
