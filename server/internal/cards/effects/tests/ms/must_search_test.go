package testsms

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// "Search your library for ..., then shuffle" with no "you may": the player
// may find nothing (CR 701.23b), but not skip the search and the shuffle.

func mustSearchCheck(t *testing.T, g *game.Game, me *game.Player) {
	t.Helper()
	c := effectstest.SearchChoiceFor(g, me.ID)
	if c == nil {
		t.Fatal("no search prompt")
	}
	from := len(g.Events)
	if err := g.DeclineSearchLibrary(c.ID, me.ID); err == nil {
		t.Fatal("the search was declined, though the card doesn't say \"you may search\"")
	}
	effectstest.AnswerSearchFailToFind(t, g, me.ID)
	if n, shuffled := effectstest.SearchEventsSince(g, from); n != 1 || !shuffled {
		t.Errorf("finding nothing: %d searches, shuffled %v, want 1 and a shuffle", n, shuffled)
	}
}

func TestWargateAndSoulOfMirrodinMustSearch(t *testing.T) {
	rock := game.Card{Name: "Rock", TypeLine: "Artifact", ManaCost: "{1}"}
	t.Run("Wargate", func(t *testing.T) {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		effectstest.SeedSearchLibrary(me, rock)
		effectstest.CastXSpell(t, g, "Wargate", "Sorcery", "26f39abe-ea0b-400d-b11c-03ee4cf50915", "{X}{G}{W}{U}", 2, nil)
		effectstest.PassPriorityAroundTable(t, g)
		mustSearchCheck(t, g, me)
	})
	t.Run("Soul of Mirrodin", func(t *testing.T) {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		effectstest.AdvanceToMain(t, g)
		effectstest.SeedSearchLibrary(me, rock)
		soul := effectstest.B12Push(g, me.ID, "Soul of Mirrodin", "Artifact Creature — Spirit", "f5a9183c-a553-4a4c-b31d-253114db5d76", 6, 6)
		effectstest.B06AddMana(me, "C", "C", "C", "C", "C")
		effectstest.B16Activate(t, g, me.ID, soul, 0, game.ActivateAbilityParams{Strict: true})
		effectstest.PassPriorityAroundTable(t, g)
		mustSearchCheck(t, g, me)
	})
}

func TestTheHuntsmansRedemptionMustSearchOnceACreatureIsSacrificed(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	saga := effectstest.CastCatalogSpell(t, g, "The Huntsman's Redemption", "Enchantment — Saga", "ae63fd5c-46ff-41fb-a1f6-6259336525c1", nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	beast, ok := effectstest.SearchFetchedCard(g, "Beast")
	if !ok {
		t.Fatal("no Beast from chapter I")
	}
	effectstest.SeedSearchLibrary(me, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"})
	g.WithWriteLock(func() {
		if err := g.AddCounterForEffect(saga, game.CounterLore, 1); err != nil {
			t.Fatal(err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerOwnPermanents(t, g, me.ID, beast.InstanceID)
	mustSearchCheck(t, g, me)
}
