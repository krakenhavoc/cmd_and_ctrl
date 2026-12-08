package testsi

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const irrefutableEvidenceOracle = "707b30b9-e831-4c3c-b1e9-727ac1955539"

func irrefutableManaValue(t *testing.T, g *game.Game, id uuid.UUID) int {
	t.Helper()
	var mv int
	g.ReadSnapshot(func() {
		c, ok := g.LookupCardForEffect(id)
		if !ok {
			t.Fatal("card not found")
		}
		mv = c.ManaValue()
	})
	return mv
}

// It draws as it resolves, and in the graveyard its mana value is 10, so it
// alone collects evidence 8 for Analyze the Pollen; collected, it draws
// again from exile, where its mana value is 2.
func TestIrrefutableEvidenceIsTenInTheGraveyardAndDrawsWhenCollected(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	for i := 0; i < 5; i++ {
		effectstest.PushLibraryCardForTest(me, game.Card{Name: "Island", TypeLine: "Basic Land — Island"})
	}
	ev := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: ev, Name: "Irrefutable Evidence", TypeLine: "Instant", ManaCost: "{1}{U}",
		OracleID: irrefutableEvidenceOracle, Owner: me.ID, Controller: me.ID})
	if mv := irrefutableManaValue(t, g, ev); mv != 2 {
		t.Fatalf("in hand its mana value is %d, want 2", mv)
	}
	hand := me.Hand.Size()
	if err := g.CastSpell(me.ID, ev, game.CastSpellParams{}); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size(); got != hand {
		t.Fatalf("hand %d after it resolved, want %d (cast one, drew one)", got, hand)
	}
	if !me.Graveyard.Contains(ev) {
		t.Fatal("it is not in the graveyard")
	}
	if mv := irrefutableManaValue(t, g, ev); mv != 10 {
		t.Fatalf("in the graveyard its mana value is %d, want 10", mv)
	}

	forest := effectstest.PushLibraryCardForTest(me, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"})
	pollen := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: pollen, Name: "Analyze the Pollen", TypeLine: "Sorcery", ManaCost: "{G}",
		OracleID: effectstest.MkmCEPollenOracle, Owner: me.ID, Controller: me.ID})
	hand = me.Hand.Size()
	if err := g.CastSpell(me.ID, pollen, game.CastSpellParams{OptionalCosts: []int{0}, ExileIDs: []uuid.UUID{ev}}); err != nil {
		t.Fatalf("collect evidence 8 with Irrefutable Evidence alone: %v", err)
	}
	if !effectstest.InExile(g, ev) {
		t.Fatal("the evidence was not exiled")
	}
	if mv := irrefutableManaValue(t, g, ev); mv != 2 {
		t.Fatalf("in exile its mana value is %d, want 2", mv)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size(); got != hand {
		t.Fatalf("hand %d after the collect trigger, want %d (cast the Pollen, drew one)", got, hand)
	}
	if c := effectstest.SearchChoiceFor(g, me.ID); c != nil {
		effectstest.AnswerSearchByID(t, g, me.ID, forest)
	}
}

// A collection that leaves it in the graveyard does not trigger it.
func TestIrrefutableEvidenceDoesNotTriggerForOtherEvidence(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	ev := uuid.New()
	g.WithWriteLock(func() {
		me.Graveyard.PushTop(game.Card{InstanceID: ev, Name: "Irrefutable Evidence", TypeLine: "Instant", ManaCost: "{1}{U}",
			OracleID: irrefutableEvidenceOracle, Owner: me.ID, Controller: me.ID})
	})
	gy := effectstest.MkmCEEvidence(me, "{4}", "{4}")
	pollen := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: pollen, Name: "Analyze the Pollen", TypeLine: "Sorcery", ManaCost: "{G}",
		OracleID: effectstest.MkmCEPollenOracle, Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, pollen, game.CastSpellParams{OptionalCosts: []int{0}, ExileIDs: gy}); err != nil {
		t.Fatal(err)
	}
	if g.Stack.Size() != 1 {
		t.Fatalf("stack holds %d items, want only the Pollen", g.Stack.Size())
	}
}
