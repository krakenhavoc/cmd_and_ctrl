package testsr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// "If a spell or ability copies Return to Dust, the copy exiles only the
// first target artifact or enchantment. This is because the copy wasn't cast
// at all." (its ruling; CR 707.10)
func TestACopyOfReturnToDustExilesOnlyItsFirstTarget(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	var rocks []uuid.UUID
	for i := 0; i < 2; i++ {
		rocks = append(rocks, effectstest.PushCatalogPermanent(g, opp.ID, "Rock", "Artifact", "", false))
	}
	effectstest.AdvanceToMain(t, g)
	spell := effectstest.CastCatalogSpell(t, g, "Return to Dust", "Instant", effectstest.OracleByName("Return to Dust"),
		[]game.TargetRef{{Kind: game.TargetCard, ID: rocks[0], Slot: 0}, {Kind: game.TargetCard, ID: rocks[1], Slot: 1}})
	g.WithWriteLock(func() {
		if err := g.CopySpellForEffect(spell, me.ID, false, nil); err != nil {
			t.Fatal(err)
		}
	})
	effectstest.ResolveTopOfStack(t, g)
	if !g.Stack.Contains(spell) {
		t.Fatal("setup: the spell itself resolved")
	}
	if g.Battlefield.Contains(rocks[0]) || !g.Battlefield.Contains(rocks[1]) {
		t.Fatal("the copy: want the first target exiled and the second left alone")
	}
	effectstest.ResolveTopOfStack(t, g)
	if g.Battlefield.Contains(rocks[1]) {
		t.Error("the spell that was cast did not exile its second target")
	}
}
