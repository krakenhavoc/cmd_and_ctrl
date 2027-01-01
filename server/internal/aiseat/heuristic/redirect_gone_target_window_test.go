package heuristic

import (
	"strings"
	"testing"
)

// Seed 20310102 (data203), round 8, seq 1489: mardu-vampires' Deflecting
// Swat resolves after Reality Shift exiled the Butcher of Malakir that an
// opponent's Beast Within was aimed at. Leaving the target unchanged makes
// Beast Within fizzle, so the bot turns it on an opponent's permanent; with
// PriceRedirectChoices off it leaves the target, as it did in the game.
func TestSwatTurnsRemovalWhoseTargetWasExiled10449(t *testing.T) {
	in := loadTestdataInput(t, "testdata/data203-swat-leaves-exiled.json.gz")
	const leave = "leave the target unchanged"
	if got := windowPick(t, in, func(c *Config) { c.PriceRedirectChoices = false }); !strings.HasSuffix(got, leave) {
		t.Errorf("with the switch off chose %q, want %q", got, leave)
	}
	got := windowPick(t, in, nil)
	if strings.HasSuffix(got, leave) {
		t.Fatalf("chose %q: Beast Within's target is in exile", got)
	}
	st := New().newState(in)
	for i := range in.View.Battlefield.Cards {
		c := &in.View.Battlefield.Cards[i]
		if strings.HasSuffix(got, "targeting "+c.Name) && !st.isOpponent(c.Controller) {
			t.Errorf("chose %q, the bot's own %s", got, c.Name)
		}
	}
}
