package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_ophiomancer_9311_test.go — #9311: Ophiomancer's
// "at the beginning of each upkeep, if you control no Snakes, create a
// 1/1 black Snake" was a closure, so its upkeep asked "The game can't yet
// compare Ophiomancer's trigger with the others" beside every other upkeep
// trigger of its controller's (35 same-board prompts in trig118's audit).
// It now declares a read of the board and the token. Beside another token
// maker, which may make the Snake it checks for, it still asks.

const (
	t9311OphiomancerOracle = "55eca80c-dcd8-4c2f-aa0f-fb0aec7b80f7"
	t9311ArenaOracle       = "ee579a32-a048-4335-b966-231ba731cdea"
	t9311BitterOracle      = "fb868840-09fa-49b1-85cb-b08ad065e972"
)

// t9311Upkeep puts Ophiomancer and the other permanents under a seat and
// walks to its upkeep. It returns the order prompt, if one opened.
func t9311Upkeep(t *testing.T, others ...func(g *game.Game, me *game.Player)) (*game.PendingChoice, *game.Game, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	seat := (g.Turn.ActiveSeat + 1) % len(g.Seats)
	me := g.Seats[seat]
	me.TriggerOrder = game.TriggerOrderWhenItMatters
	effectstest.PushCatalogPermanent(g, me.ID, "Ophiomancer", "Creature — Human Shaman", t9311OphiomancerOracle, false)
	for _, f := range others {
		f(g, me)
	}
	effectstest.AdvanceToUpkeepOf(t, g, seat)
	return effectstest.TriggerOrderPromptFor(g, me.ID), g, me
}

func t9311Snakes(g *game.Game, me *game.Player) int {
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me.ID && c.IsToken() && c.HasSubtype("Snake") {
			n++
		}
	}
	return n
}

func TestOphiomancerBesidePhyrexianArenaDoesNotAsk(t *testing.T) {
	ch, g, me := t9311Upkeep(t, func(g *game.Game, me *game.Player) {
		effectstest.PushCatalogPermanent(g, me.ID, "Phyrexian Arena", "Enchantment", t9311ArenaOracle, false)
	})
	if ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	hand := me.Hand.Size()
	for i := 0; i < 8 && !effectstest.StackFullyEmpty(g); i++ {
		effectstest.PassPriorityAroundTable(t, g)
	}
	if t9311Snakes(g, me) != 1 || me.Hand.Size() != hand+1 {
		t.Errorf("snakes %d, hand %d → %d: want one Snake and one card drawn", t9311Snakes(g, me), hand, me.Hand.Size())
	}
}

// The condition is re-checked on resolution (CR 603.4): with a Snake
// already there by then, no second one.
func TestOphiomancerMakesNoSnakeWhenOneArrivedFirst(t *testing.T) {
	_, g, me := t9311Upkeep(t, func(g *game.Game, me *game.Player) {
		effectstest.PushCatalogPermanent(g, me.ID, "Ophiomancer", "Creature — Human Shaman", t9311OphiomancerOracle, false)
	})
	effectstest.AnswerAnyTriggerOrderPrompt(t, g, me.ID)
	for i := 0; i < 8 && !effectstest.StackFullyEmpty(g); i++ {
		effectstest.PassPriorityAroundTable(t, g)
	}
	if n := t9311Snakes(g, me); n != 1 {
		t.Errorf("two Ophiomancers made %d Snakes, want 1", n)
	}
}

// Beside another token maker the board the condition reads can change:
// it asks.
func TestOphiomancerBesideATokenMakerStillAsks(t *testing.T) {
	ch, _, _ := t9311Upkeep(t, func(g *game.Game, me *game.Player) {
		effectstest.PushCatalogPermanent(g, me.ID, "Bitterblossom", "Kindred Enchantment — Faerie", t9311BitterOracle, false)
	})
	if ch == nil {
		t.Fatal("Ophiomancer beside Bitterblossom did not ask")
	}
}
