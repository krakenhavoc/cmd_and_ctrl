package teststo

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_amulet_induced_10321_test.go — #10321, trig199's
// audit (seeds 199204 T10 and 199205 T13): a Pirate entering under
// Gemcutter Buccaneer and Marauding Raptor asked "Amulet of Vigor watches
// permanents entering the battlefield". The Buccaneer's Treasure enters
// tapped, so Amulet triggers on it partway through the batch, and its
// untap was refused as an induced item (#9791) because it names what
// entered. The Treasure is a new object that no item of the batch names,
// and an untap commutes with the Raptor's damage to the Pirate.

const (
	t10321AmuletOracle = "dba16032-66c1-4ccb-9d65-d41ac550d182"
	t10321RaptorOracle = "b3fe2f61-c58e-4ebc-a5e3-99d6b6f62caf"
)

func TestAmuletBesideGemcutterTreasureAndRaptorGivesOneGame(t *testing.T) {
	b := t10126Board{
		setup: func(_ *testing.T, g *game.Game, me, _ *game.Player) {
			effectstest.PushCatalogPermanent(g, me.ID, "Amulet of Vigor", "Artifact", t10321AmuletOracle, false)
			effectstest.B12Push(g, me.ID, "Gemcutter Buccaneer", "Creature — Orc Pirate Artificer", t10321GemcutterOracle, 1, 3)
			effectstest.B12Push(g, me.ID, "Marauding Raptor", "Creature — Dinosaur", t10321RaptorOracle, 2, 3)
		},
		act: func(t *testing.T, g *game.Game, me, _ *game.Player) {
			effectstest.DcEnter(t, g, me.ID, "Deckhand", "Creature — Human Pirate", 3, 3)
		},
	}
	k8089Same(t, func(mode string) (bool, string) { return t10126Play(t, b, mode) })
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	b.setup(t, g, me, nil)
	b.act(t, g, me, nil)
	t10126Settle(t, g, false)
	treasures := 0
	for _, c := range g.Battlefield.Cards {
		if c.IsToken() && strings.Contains(c.TypeLine, "Treasure") {
			treasures++
			if c.Tapped {
				t.Error("the Treasure is still tapped: Amulet of Vigor didn't untap it")
			}
		}
	}
	if treasures != 1 {
		t.Errorf("%d Treasures, want 1", treasures)
	}
}
