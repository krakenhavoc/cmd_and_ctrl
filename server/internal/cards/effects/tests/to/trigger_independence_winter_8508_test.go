package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_winter_8508_test.go — #8508: Winter, Cynical
// Opportunist's end-step pick keeps asking, on purpose. It exiles any number
// of cards from a graveyard and puts any permanent card among them onto the
// battlefield, both chosen as it resolves. So a card milled first, or a
// hidden card a manifest shows its controller first, can change the pick, and
// what enters can be any permanent card there.
func TestWintersEndStepPickStillAsks(t *testing.T) {
	for _, c := range []struct{ name, other, typeLine string }{
		{"beside a mill", "Demonic Covenant", "Kindred Enchantment — Demon"},
		{"beside a manifest", "Whisperwood Elemental", "Creature — Elemental"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t8508Asks(t, "", func(t *testing.T, mode game.TriggerOrderMode) *game.Game {
				g, me := t8508Table(t, mode)
				t8508Graveyard(me, t8508FourTypes...)
				pushByName(t, g, me, t8508Winter, "Legendary Creature — Human Warlock")
				pushByName(t, g, me, c.other, c.typeLine)
				effectstest.AdvanceToEndStep(t, g)
				return g
			})
		})
	}
}
