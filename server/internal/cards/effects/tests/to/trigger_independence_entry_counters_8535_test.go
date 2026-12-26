package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_entry_counters_8535_test.go — #8535: Grumgully,
// the Generous ("each other non-Human creature you control enters with
// an additional +1/+1 counter on it") was read as a reactor, so with him
// in play every batch that moved a card asked "Grumgully watches cards
// changing zones". The counter is part of each creature's entry, so it
// arrives the same way in either order.

const (
	t82GrumgullyOracle = "fa4afcf7-9cf7-4f67-95b9-1f7fe66bf332"
	t82MossPitOracle   = "edf0e7c0-d9a1-4d29-9cee-5267d3a3978f"
)

func t82GrumgullyBoard(t *testing.T) (*game.Game, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "Grumgully, the Generous", "Legendary Creature — Goblin Shaman", t82GrumgullyOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Murmuring Mystic", "Creature — Human Wizard", t65MysticOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Third Path Iconoclast", "Creature — Human Monk", t65IconoclastOracle, false)
	return g, me
}

// Two token makers under Grumgully make a Bird and a Soldier, each with
// its +1/+1 counter, in either order, with no prompt.
func TestAnEntryCounterReplacementBesideTwoTokenMakersDoesNotAsk(t *testing.T) {
	g, me := t82GrumgullyBoard(t)
	effectstest.ToMain(t, g)
	effectstest.CastCatalogSpell(t, g, "Sandbox Instant", "Instant", "", nil)
	if ch := t61Settle(t, g); ch != nil {
		t.Fatalf("Murmuring Mystic and Third Path Iconoclast under Grumgully asked: %q", ch.TriggerOrderWhy)
	}
	for _, c := range g.Battlefield.Cards {
		if c.Controller != me.ID || !c.IsToken() {
			continue
		}
		if n := c.Counters[game.CounterPlusOne]; n != 1 {
			t.Errorf("%s has %d +1/+1 counters, want 1 from Grumgully", c.Name, n)
		}
	}
}

// A row that sees counters being put on a creature still sees the
// entering tokens' counters (CR 122.6), so the batch keeps its prompt.
func TestAnEntryCounterReplacementStillAsksWhereItsCounterIsSeen(t *testing.T) {
	g, me := t82GrumgullyBoard(t)
	me.Graveyard.PushTop(game.Card{InstanceID: uuid.New(), Name: "Moss-Pit Skeleton", TypeLine: "Creature — Plant Skeleton", OracleID: t82MossPitOracle, Owner: me.ID, Controller: me.ID})
	effectstest.ToMain(t, g)
	effectstest.CastCatalogSpell(t, g, "Sandbox Instant", "Instant", "", nil)
	if ch := t82FirstOrderPrompt(t, g); ch == nil {
		t.Fatal("Moss-Pit Skeleton in the graveyard sees the tokens' counters, and the batch did not ask")
	}
}

// t82FirstOrderPrompt passes priority until the first prompt, and returns
// it if it is a trigger-order prompt.
func t82FirstOrderPrompt(t *testing.T, g *game.Game) *game.PendingChoice {
	t.Helper()
	for i := 0; i < 32; i++ {
		for _, c := range g.PendingChoices {
			if c == nil {
				continue
			}
			if c.Kind == game.PendingChoiceTriggerOrder {
				return c
			}
			return nil
		}
		if effectstest.StackFullyEmpty(g) {
			return nil
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("pass %d: %v", i, err)
		}
	}
	return nil
}
