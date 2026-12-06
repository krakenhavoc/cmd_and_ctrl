package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const f269OnceMore = "da286f5d-6fc9-498f-9629-b4dcb02d1a01"

func TestF269OnceMoreWithFeelingResetsTheTable(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Theirs", "Creature — Bear", 2, 2)
	myGrave := effectstest.PushGraveyardCardTyped(me, "Dead Mine", "Creature — Elf")
	theirGrave := effectstest.PushGraveyardCardTyped(opp, "Dead Theirs", "Creature — Elf")
	oldHand := effectstest.PushHandCardWithManaCost(opp, "Their Card", "Instant", "{U}")
	for i := 0; i < 10; i++ {
		effectstest.PushLibraryCardForTest(me, game.Card{Name: "Pad", TypeLine: "Land"})
		effectstest.PushLibraryCardForTest(opp, game.Card{Name: "Pad", TypeLine: "Land"})
	}
	g.WithWriteLock(func() { opp.Life = 3; me.Life = 40 })
	effectstest.B12PlayFromHand(t, g, "Once More with Feeling", "Sorcery", f269OnceMore, game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)

	for _, id := range []uuid.UUID{mine, theirs} {
		if g.Battlefield.Contains(id) {
			t.Errorf("permanent %s was not exiled", id)
		}
	}
	for _, id := range []uuid.UUID{myGrave, theirGrave} {
		if got := effectstest.B12ZoneOf(g, id); got != game.ZoneExile {
			t.Errorf("graveyard card %s is in %q, want exile", id, got)
		}
	}
	if got := effectstest.B12ZoneOf(g, oldHand); got != game.ZoneLibrary {
		t.Errorf("the old hand card is in %q, want the library", got)
	}
	for _, p := range g.Seats {
		if len(p.Hand.Cards) != 7 {
			t.Errorf("%s has %d cards in hand, want 7", p.Name, len(p.Hand.Cards))
		}
		if p.Life != 10 {
			t.Errorf("%s has %d life, want 10", p.Name, p.Life)
		}
	}
	for _, c := range g.Exile.Cards {
		if c.Name == "Once More with Feeling" {
			return
		}
	}
	t.Error("Once More with Feeling did not exile itself")
}
