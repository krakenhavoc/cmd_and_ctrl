package testsu

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const zyymOracle = "fbd4ffd6-1ffb-4822-9ee8-ee2133e03b4b"

func TestZyymMesmericLordIsRegisteredFull(t *testing.T) {
	s, ok := effects.Lookup(zyymOracle)
	if !ok || s.Completeness != effects.CompletenessFull || len(s.Caveats) != 0 || len(s.Triggered) != 1 {
		t.Fatalf("registered %v, spec %+v", ok, s)
	}
}

func zyymTable(t *testing.T, n int) (*game.Game, *game.Player, *game.Player, *game.Player, []uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	other := g.Seats[(g.Turn.ActiveSeat+2)%len(g.Seats)]
	ids := make([]uuid.UUID, n)
	g.WithWriteLock(func() {
		opp.Hand.Cards = nil
		for i := range ids {
			ids[i] = uuid.New()
			opp.Hand.PushTop(game.Card{InstanceID: ids[i], Name: []string{"Opt", "Shock", "Island", "Bear"}[i%4], TypeLine: "Instant", Owner: opp.ID, Controller: opp.ID,
				KnownBy: map[uuid.UUID]bool{opp.ID: true}})
		}
	})
	effectstest.CastHoldCreature(t, g, "Zyym, Mesmeric Lord", "Legendary Creature — Vampire Wizard", zyymOracle, 3, 4)
	effectstest.PickTriggerTargetPlayer(t, g, me.ID, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	return g, me, opp, other, ids
}

func zyymPickNext(t *testing.T, g *game.Game, opp *game.Player, id uuid.UUID) {
	t.Helper()
	c := effectstest.ChooseCardsChoiceFor(g, opp.ID)
	if c == nil {
		t.Fatal("the opponent was not asked for the next card")
	}
	if err := g.ResolveChooseCards(c.ID, opp.ID, []uuid.UUID{id}); err != nil {
		t.Fatalf("pick: %v", err)
	}
}

func zyymKnownTo(g *game.Game, p *game.Player, id, viewer uuid.UUID) bool {
	known := false
	g.ReadSnapshot(func() {
		for _, c := range p.Hand.Cards {
			if c.InstanceID == id {
				known = c.IsKnownTo(viewer)
			}
		}
	})
	return known
}

// The opponent reveals the cards in the order they choose; each revealed
// card is shown to the table and the unrevealed ones are not. When the
// controller says stop, the opponent discards the most recent one.
func TestZyymMesmericLordStopsOnTheChosenCard(t *testing.T) {
	g, me, opp, other, ids := zyymTable(t, 3)
	zyymPickNext(t, g, opp, ids[2])
	if !zyymKnownTo(g, opp, ids[2], me.ID) || !zyymKnownTo(g, opp, ids[2], other.ID) {
		t.Fatal("the first card was not revealed")
	}
	if zyymKnownTo(g, opp, ids[0], me.ID) || zyymKnownTo(g, opp, ids[1], me.ID) {
		t.Fatal("an unrevealed card is known to the controller")
	}
	effectstest.AnswerConfirmFor(t, g, me, false)
	zyymPickNext(t, g, opp, ids[0])
	effectstest.AnswerConfirmFor(t, g, me, true)
	effectstest.PassPriorityAroundTable(t, g)
	if !opp.Graveyard.Contains(ids[0]) || opp.Graveyard.Contains(ids[2]) || !opp.Hand.Contains(ids[2]) || !opp.Hand.Contains(ids[1]) {
		t.Fatal("the opponent should have discarded exactly the most recently revealed card")
	}
	if len(g.PendingChoices) != 0 {
		t.Fatalf("prompts left open: %d", len(g.PendingChoices))
	}
}

// Never saying stop reveals the whole hand (the last card without a
// prompt) and discards the last card revealed.
func TestZyymMesmericLordDiscardsTheLastCardWhenNeverStopped(t *testing.T) {
	g, me, opp, _, ids := zyymTable(t, 2)
	zyymPickNext(t, g, opp, ids[1])
	effectstest.AnswerConfirmFor(t, g, me, false)
	effectstest.PassPriorityAroundTable(t, g)
	if !opp.Graveyard.Contains(ids[0]) || !opp.Hand.Contains(ids[1]) {
		t.Fatal("the last card revealed should have been discarded")
	}
}

// An empty hand: nothing to reveal or discard, and nobody is asked.
func TestZyymMesmericLordEmptyHand(t *testing.T) {
	g, _, opp, _, _ := zyymTable(t, 0)
	if len(g.PendingChoices) != 0 || opp.Graveyard.Size() != 0 {
		t.Fatal("an empty hand asked or discarded")
	}
}
