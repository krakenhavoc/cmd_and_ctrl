package heuristic

import "testing"

// TestRemovalSkipsACreatureThatSacrificesItselfInResponse is #10416's
// window (Oathbreaker, seed 19850102, turn 11, decision seq 436):
// garruk-overrun's Sakura-Tribe Elder, wearing Rancor, attacks the bot on
// 20. Path to Exile at it was priced +3.15, and the Elder was sacrificed for
// its land in response, so Path did nothing. Its "Sacrifice this" row needs
// no mana and no {T}, so the pick is waste and Path goes elsewhere or waits.
// With PriceWastedTargets off it goes at the Elder as before.
func TestRemovalSkipsACreatureThatSacrificesItselfInResponse(t *testing.T) {
	in := loadWindow(t, "data198-path-at-sakura-tribe-elder")
	const atElder = "Cast Path to Exile targeting Sakura-Tribe Elder"
	if got := decideLabel(t, DefaultConfig(), in); got == atElder {
		t.Errorf("chose %q, want no removal at a creature that sacrifices itself in response", got)
	}
	off := DefaultConfig()
	off.PriceWastedTargets = false
	if got := decideLabel(t, off, in); got != atElder {
		t.Errorf("PriceWastedTargets off: chose %q, want %q as before", got, atElder)
	}
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	for i := range in.View.Battlefield.Cards {
		c := &in.View.Battlefield.Cards[i]
		want := c.Name == "Sakura-Tribe Elder"
		if isCreature(c) && c.Controller != st.me {
			if got := p.selfSacrificeDodges(st, c); got != want {
				t.Errorf("selfSacrificeDodges(%s) = %v, want %v", c.Name, got, want)
			}
		}
	}
}
