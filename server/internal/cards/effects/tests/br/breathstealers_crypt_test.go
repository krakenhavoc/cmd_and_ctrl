package testsbr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const breathstealersCryptOracle = "c9a9550c-e6bb-4fe3-930f-6266024dbead"

func TestBreathstealersCryptIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(breathstealersCryptOracle)
	if !ok || spec.Name != "Breathstealer's Crypt" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("spec = %+v, %v", spec, ok)
	}
}

// cryptTable puts `n` Crypts under the active player and returns the game,
// that player and an opponent, in a main phase.
func cryptTable(t *testing.T, n int) (*game.Game, *game.Player, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.AdvanceToMain(t, g)
	for i := 0; i < n; i++ {
		effectstest.PushCatalogPermanent(g, me.ID, "Breathstealer's Crypt", "Enchantment", breathstealersCryptOracle, false)
	}
	return g, me, opp
}

// cryptOrderFor is the open CR 616 ordering prompt addressed to chooser.
func cryptOrderFor(g *game.Game, chooser uuid.UUID) *game.PendingChoice {
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoiceReplacementOrder && c.Chooser == chooser {
			return c
		}
	}
	return nil
}

func cryptRevealsOf(g *game.Game, card uuid.UUID) int {
	n := 0
	for _, ev := range g.Events {
		if ev.Kind == game.EventRevealCards && ev.CardID == card {
			n++
		}
	}
	return n
}

// Every player's draw is replaced: a noncreature card is drawn and
// revealed, and nothing is asked.
func TestBreathstealersCryptDrawsAndRevealsANoncreature(t *testing.T) {
	g, _, opp := cryptTable(t, 1)
	top := effectstest.TopOfLibrary(opp, "Plain Sorcery", "Sorcery", "{1}")
	if err := g.DrawCard(opp.ID); err != nil {
		t.Fatalf("draw: %v", err)
	}
	if !opp.Hand.Contains(top) {
		t.Fatal("the card was not drawn")
	}
	if cryptRevealsOf(g, top) == 0 {
		t.Error("the drawn card was not revealed")
	}
	if effectstest.HasPayUnlessFor(g, opp.ID) {
		t.Error("a noncreature card asked for life")
	}
}

// A creature card is discarded unless its drawer pays 3 life.
func TestBreathstealersCryptCreatureIsDiscardedUnlessThreeLifeIsPaid(t *testing.T) {
	g, _, opp := cryptTable(t, 1)
	bear := effectstest.TopOfLibrary(opp, "Top Bear", "Creature — Bear", "{1}{G}")
	if err := g.DrawCard(opp.ID); err != nil {
		t.Fatalf("draw: %v", err)
	}
	if !opp.Hand.Contains(bear) || cryptRevealsOf(g, bear) == 0 {
		t.Fatal("the creature card was not drawn and revealed")
	}
	effectstest.AnswerPayUnless(t, g, opp.ID, false)
	if !opp.Graveyard.Contains(bear) {
		t.Fatal("the declined creature card was not discarded")
	}

	life := opp.Life
	ox := effectstest.TopOfLibrary(opp, "Top Ox", "Creature — Ox", "{2}")
	if err := g.DrawCard(opp.ID); err != nil {
		t.Fatalf("draw: %v", err)
	}
	effectstest.AnswerPayUnless(t, g, opp.ID, true)
	if !opp.Hand.Contains(ox) || opp.Life != life-3 {
		t.Fatalf("paid: in hand %v, life %d (want %d)", opp.Hand.Contains(ox), opp.Life, life-3)
	}
}

// "Draw two" waits on the first card's question (CR 121.6b): the second
// card is drawn only once it is answered, and it too is revealed.
func TestBreathstealersCryptHoldsTheRestOfTheDrawBehindTheQuestion(t *testing.T) {
	g, me, _ := cryptTable(t, 1)
	second := effectstest.TopOfLibrary(me, "Second", "Instant", "{U}")
	first := effectstest.TopOfLibrary(me, "First Bear", "Creature — Bear", "{1}{G}")
	g.WithWriteLock(func() {
		if err := g.DrawNForEffect(me.ID, 2); err != nil {
			t.Fatalf("draw two: %v", err)
		}
	})
	if !me.Hand.Contains(first) || me.Hand.Contains(second) {
		t.Fatal("the second card was drawn before the first was answered")
	}
	effectstest.AnswerPayUnless(t, g, me.ID, false)
	if !me.Graveyard.Contains(first) || !me.Hand.Contains(second) {
		t.Fatal("after the answer: the bear is discarded and the second card drawn")
	}
	if cryptRevealsOf(g, second) == 0 {
		t.Error("the second card was not revealed")
	}
}

// A second Crypt applies to the first one's modified draw (CR 614.5
// bars only the Crypt that made it): the card is revealed by both, and
// its drawer is asked twice.
func TestTwoBreathstealersCryptsAskTwice(t *testing.T) {
	g, _, opp := cryptTable(t, 2)
	bear := effectstest.TopOfLibrary(opp, "Top Bear", "Creature — Bear", "{1}{G}")
	life := opp.Life
	if err := g.DrawCard(opp.ID); err != nil {
		t.Fatalf("draw: %v", err)
	}
	for i := 0; i < 4 && cryptOrderFor(g, opp.ID) != nil; i++ {
		c := cryptOrderFor(g, opp.ID)
		if err := g.ResolveReplacementOrder(c.ID, opp.ID, c.ReplacementEffectIDs); err != nil {
			t.Fatalf("order the replacements: %v", err)
		}
	}
	effectstest.AnswerPayUnless(t, g, opp.ID, true)
	effectstest.AnswerPayUnless(t, g, opp.ID, true)
	if !opp.Hand.Contains(bear) || opp.Life != life-6 {
		t.Fatalf("two payments: in hand %v, life %d (want %d)", opp.Hand.Contains(bear), opp.Life, life-6)
	}
	if n := cryptRevealsOf(g, bear); n < 2 {
		t.Errorf("revealed %d times, want 2", n)
	}
}

// A drawer who can't pay 3 life discards the creature card.
func TestBreathstealersCryptCantPayDiscards(t *testing.T) {
	g, _, opp := cryptTable(t, 1)
	g.WithWriteLock(func() { opp.Life = 2 })
	bear := effectstest.TopOfLibrary(opp, "Top Bear", "Creature — Bear", "{1}{G}")
	if err := g.DrawCard(opp.ID); err != nil {
		t.Fatalf("draw: %v", err)
	}
	if effectstest.HasPayUnlessFor(g, opp.ID) {
		effectstest.AnswerPayUnless(t, g, opp.ID, true)
	}
	if !opp.Graveyard.Contains(bear) || opp.Life != 2 {
		t.Fatalf("a player at 2 life kept the creature card or paid: graveyard %v, life %d", opp.Graveyard.Contains(bear), opp.Life)
	}
}
