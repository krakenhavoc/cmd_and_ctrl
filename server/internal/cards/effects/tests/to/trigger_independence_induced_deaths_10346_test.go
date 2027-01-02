package teststo

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_induced_deaths_10346_test.go — #10346 row 6
// (trig201's audit, 201007 T4): Bastion of Remembrance beside Mulldrifter's
// evoke sacrifice and its draw asked, because Bastion watches creatures
// leaving and the sacrifice kills one. Bastion's "whenever a creature you
// control dies" now declares the controller in its leave filter, and its
// trigger for the sacrificed Mulldrifter is read as one more item of the
// batch, as #9791 reads an entry watcher's: a drain beside a draw.

func t208EvokedMulldrifter(t *testing.T, g *game.Game, me, _ *game.Player) {
	t.Helper()
	effectstest.PushLands(g, me.ID, 3)
	effectstest.CastWithAltCost(t, g, "Mulldrifter", "Creature — Elemental", effectstest.MulldrifterOracle, "evoke")
}

func TestBastionBesideAnEvokedMulldrifterDoesNotAsk10346(t *testing.T) {
	b := t10126Board{
		setup: func(_ *testing.T, g *game.Game, me, _ *game.Player) {
			t10126Push(g, me, "Bastion of Remembrance", "Enchantment", "{2}{B}", 0, 0)
		},
		act: t208EvokedMulldrifter,
	}
	k8089Same(t, func(mode string) (bool, string) { return t10126Play(t, b, mode) })
	_, final := t10126Play(t, b, "")
	if !strings.Contains(final, "seat 0: life 41") {
		t.Errorf("Bastion's drain didn't resolve:\n%s", final)
	}
}

// Blood Artist's death trigger targets a player, chosen as it goes on the
// stack, so it isn't read as an item: still asks.
func TestEvokedMulldrifterBesideBloodArtistStillAsks10346(t *testing.T) {
	t10126Asks(t, t10126Board{
		setup: func(_ *testing.T, g *game.Game, me, _ *game.Player) {
			t10126Push(g, me, "Blood Artist", "Creature — Vampire", "{1}{B}", 0, 1)
		},
		act: t208EvokedMulldrifter,
	})
}
