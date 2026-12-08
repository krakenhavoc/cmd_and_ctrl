package testsru

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap9_h005_test.go — S82 GAP9 batch h005 (#6479).

const gap9H005BarrysLand = "195287aa-cdb6-496f-b796-2bfdc7a6e0c9"

func TestGap9H005CardsAreRegisteredFull(t *testing.T) {
	effectstest.StdRegisteredFull(t, gap9H005BarrysLand, "Barry's Land")
}

// Barry's Land: "{T}: Add {C}." — a Cloud has no intrinsic ability, so the
// printed one is the only one, and it adds exactly one colourless mana.
func TestGap9H005BarrysLandTapsForOneColorless(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	land := effectstest.PushCatalogPermanent(g, me.ID, "Barry's Land", "Basic Land — Cloud", gap9H005BarrysLand, false)
	effectstest.AdvanceToMain(t, g)
	effectstest.ActivateManaFor(t, g, me.ID, land, 0, game.ManaAbilityParams{})
	if me.ManaPool.Total() != 1 || effectstest.PoolColors(me)[0] != "C" {
		t.Fatalf("pool %v (%d), want one {C}", effectstest.PoolColors(me), me.ManaPool.Total())
	}
	if !effectstest.IsTapped(g, land) {
		t.Error("Barry's Land did not tap")
	}
	if err := g.ActivateManaAbility(me.ID, land, 0, game.ManaAbilityParams{}); err == nil {
		t.Error("a tapped Barry's Land made mana again")
	}
}
