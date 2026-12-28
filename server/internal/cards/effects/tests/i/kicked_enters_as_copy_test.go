package testsi

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const kickCopyReflection = "491dc110-b459-412e-8a0b-45e5744ee8d1"

// kickCopyReflect casts a creature spell and, in response, Mystic Reflection on
// `onto`, and returns the creature that entered as a copy.
func kickCopyReflect(t *testing.T, g *game.Game, name, oracle string, params game.CastSpellParams, onto uuid.UUID) game.Card {
	t.Helper()
	me := g.Seats[g.Turn.ActiveSeat]
	id := effectstest.HandCardFull(me, name, "Creature — Elemental", "{X}{G}", oracle, nil)
	if err := g.CastSpell(me.ID, id, params); err != nil {
		t.Fatalf("cast %s: %v", name, err)
	}
	effectstest.CastCatalogSpell(t, g, "Mystic Reflection", "Instant", kickCopyReflection, effectstest.CardTarget(onto))
	effectstest.PassPriorityAroundTable(t, g)
	c, ok := g.LookupCardForEffect(id)
	if want, _ := g.LookupCardForEffect(onto); !ok || c.Name != want.Name {
		t.Fatalf("%s entered as %q, want %q", name, c.Name, want.Name)
	}
	return c
}

// CR 607.5: "for each time it was kicked" on the copied card is not linked to
// the bargain cost of the card this was.
func TestABargainedCreatureEnteringAsAKickerCreatureWasNotKicked(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	food := effectstest.B12Permanent(g, me.ID, "Food", "Token Artifact — Food")
	wolfbriar := effectstest.PushCatalogPermanent(g, me.ID, "Wolfbriar Elemental", "Creature — Elemental", effectstest.WolfbriarOracle, false)
	c := kickCopyReflect(t, g, "Diminisher Witch", "c2283655-f6b8-4399-ba1f-68a7107f9485",
		game.CastSpellParams{OptionalCosts: []int{0}, SacrificeIDs: []uuid.UUID{food}}, wolfbriar)
	if n := game.CardKickedTimes(c); n != 0 {
		t.Errorf("the copy was kicked %d times, want 0", n)
	}
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Wolf" {
			t.Error("a Wolf was made for a bargain")
		}
	}
}
