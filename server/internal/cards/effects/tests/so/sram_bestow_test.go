package testsso

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// TestSramDrawsForABestowedSpell: a creature card cast for its bestow cost is
// an Aura spell (CR 702.103b), so "whenever you cast an Aura, Equipment, or
// Vehicle spell" sees it. The same card cast for its mana cost is a creature
// spell and draws nothing.
func TestSramDrawsForABestowedSpell(t *testing.T) {
	const (
		sramOracle  = "7e00b0cd-d212-4604-ba07-da21f4fe00b0"
		satyrOracle = "aedcd2fb-813a-4915-b7b9-ac7479863462"
	)
	for _, bestowed := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.B12Push(g, me.ID, "Sram, Senior Edificer", "Legendary Creature — Dwarf Advisor", sramOracle, 2, 2)
		bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
		satyr := effectstest.BestowCard(t, g, "Boon Satyr", "Enchantment Creature — Satyr", satyrOracle, 4, 2)
		effectstest.ToMain(t, g)
		want := me.Hand.Size() - 1
		if bestowed {
			effectstest.CastBestowed(t, g, satyr, bear)
			want++
		} else if err := g.CastSpell(me.ID, satyr, game.CastSpellParams{}); err != nil {
			t.Fatalf("cast Boon Satyr: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.PassPriorityAroundTable(t, g)
		if got := me.Hand.Size(); got != want {
			t.Errorf("bestowed=%v: %d cards in hand, want %d", bestowed, got, want)
		}
	}
}
