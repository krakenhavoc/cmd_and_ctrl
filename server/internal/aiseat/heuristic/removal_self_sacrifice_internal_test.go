package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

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
	for name, edit := range map[string]func(*Config){
		"PriceWastedTargets":   func(c *Config) { c.PriceWastedTargets = false },
		"WasteAtSelfSacrifice": func(c *Config) { c.WasteAtSelfSacrifice = false },
	} {
		off := DefaultConfig()
		edit(&off)
		if got := decideLabel(t, off, in); got != atElder {
			t.Errorf("%s off: chose %q, want %q as before", name, got, atElder)
		}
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

// A defensive sacrifice row (Whisperwood Elemental's, declared protect,
// survive and sac_outlet) is no dodge: sacrificed in response to one
// removal, the creature is gone all the same.
func TestADefensiveSacrificeRowIsNoDodge(t *testing.T) {
	in := loadWindow(t, "data198-path-at-sakura-tribe-elder")
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	for i := range in.View.Battlefield.Cards {
		c := &in.View.Battlefield.Cards[i]
		if c.Name != "Sakura-Tribe Elder" {
			continue
		}
		w := *c
		w.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, SacrificeSelf: true,
			Label:   "Sacrifice this creature: Until end of turn, face-up nontoken creatures you control gain \"When this creature dies, manifest the top card of your library.\"",
			Purpose: &protocol.PurposeView{Answers: &[]string{"protect", "survive", "sac_outlet"}}}}
		if p.selfSacrificeDodges(st, &w) {
			t.Error("a Whisperwood-style protect row counted as a dodge")
		}
		return
	}
	t.Fatal("no Sakura-Tribe Elder in the window")
}
