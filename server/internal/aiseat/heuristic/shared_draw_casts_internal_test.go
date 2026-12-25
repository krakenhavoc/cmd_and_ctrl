package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #8309: the bot's own Howling Mine feeds three opponents.

func sharedDrawCastsOff() Config {
	c := DefaultConfig()
	c.PriceSharedDrawCasts = false
	return c
}

// TestHowlingMineIsHeldAtAFourSeatTable pins judged-0748cdbe-246-s1: turn 2,
// nothing else to cast, three live opponents and no payoff of the bot's.
func TestHowlingMineIsHeldAtAFourSeatTable(t *testing.T) {
	in := loadStrengthPosition(t, "judged-0748cdbe-246-s1")
	if got := chosenLabel(t, DefaultConfig(), in); got == "Cast Howling Mine" {
		t.Errorf("on: chose %q, want it held", got)
	}
	if got := chosenLabel(t, sharedDrawCastsOff(), in); got != "Cast Howling Mine" {
		t.Errorf("off: chose %q, want the old cast", got)
	}
}

func TestSharedDrawCastPrice(t *testing.T) {
	in := loadStrengthPosition(t, "judged-0748cdbe-246-s1")
	price := func(cfg Config, edit func(*state, *protocol.CardView)) float64 {
		st := NewWithConfig(cfg).newState(in)
		mine := *handCard(t, st, "Howling Mine")
		if edit != nil {
			edit(st, &mine)
		}
		return NewWithConfig(cfg).sharedDrawCastValue(st, &mine)
	}
	if v := price(sharedDrawCastsOff(), nil); v != 0 {
		t.Errorf("off: %.3f, want 0", v)
	}
	four := price(DefaultConfig(), nil)
	if four >= 0 {
		t.Fatalf("three opponents: %.3f, want a cost", four)
	}
	// No live opponent: nobody to feed.
	alone := price(DefaultConfig(), func(st *state, _ *protocol.CardView) {
		for id, e := range st.evals {
			if id != st.me && e != nil {
				cp := *e
				cp.Eliminated = true
				st.evals[id] = &cp
			}
		}
	})
	if alone != 0 {
		t.Errorf("no live opponent: %.3f, want 0", alone)
	}
	// Its own punisher row (Nekusar's) pays for the cards.
	punisher := price(DefaultConfig(), func(_ *state, c *protocol.CardView) {
		c.AbilityRows = append(append([]protocol.AbilityRowView(nil), c.AbilityRows...), protocol.AbilityRowView{
			Kind: "triggered", Label: "punish",
			Purpose: &protocol.PurposeView{Fires: "opponent_draw", DrawerLosesLife: 2},
		})
	})
	if punisher <= four {
		t.Errorf("with its own punisher: %.3f, want more than %.3f", punisher, four)
	}
	// A card with no DrawStepDraws row costs nothing.
	if v := price(DefaultConfig(), func(_ *state, c *protocol.CardView) { c.AbilityRows = nil }); v != 0 {
		t.Errorf("no row: %.3f, want 0", v)
	}
}
