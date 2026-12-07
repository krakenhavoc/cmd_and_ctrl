package testsav

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	cardsb "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/cards/b"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// bicycle_elemental_test.go — S82 GAP9 seam S9-16 (#6479): a hand grant
// that reads S8-35's chosen word.

func TestBicycleElementalIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(cardsb.BicycleElementalOracle)
	if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("registered=%v completeness=%s caveats=%v", ok, spec.Completeness, spec.Caveats)
	}
}

func TestBicycleElementalGivesCyclingToCardsWithTheChosenWord(t *testing.T) {
	effectstest.InstallRulesTexts(t, map[string]string{
		"bicycle-fixture-text": "Whenever this creature attacks, scry 1.",
		"bicycle-fixture-none": "Trample",
	})
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	hand := func(name, typeLine, oracle string) uuid.UUID {
		c := game.Card{InstanceID: uuid.New(), Name: name, TypeLine: typeLine, OracleID: oracle, Owner: me.ID, Controller: me.ID}
		g.WithWriteLock(func() { me.Hand.PushTop(c) })
		return c.InstanceID
	}
	byName := hand("Scry Bird", "Creature — Bird", "bicycle-fixture-none")
	byType := hand("Old Owl", "Creature — Scry", "bicycle-fixture-none")
	byText := hand("Lookout", "Creature — Human", "bicycle-fixture-text")
	partial := hand("Scryer", "Creature — Human", "bicycle-fixture-none")
	none := hand("Bear", "Creature — Bear", "bicycle-fixture-none")

	elemental := effectstest.CastCatalogSpell(t, g, "Bicycle Elemental", "Artifact Creature — Elemental", cardsb.BicycleElementalOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if rows, _ := effectstest.ZgRows(g, byName); len(rows) != 0 {
		t.Errorf("a card has cycling before a word is chosen: %v", effectstest.ZgLabels(rows))
	}
	effectstest.AnswerWord(t, g, me.ID, "SCRY")

	for _, id := range []uuid.UUID{byName, byType, byText} {
		if rows, _ := effectstest.ZgRows(g, id); len(rows) != 1 || !strings.HasPrefix(rows[0].Label, "Cycling {2}") {
			t.Errorf("card %s rows = %v, want Cycling {2}", id, effectstest.ZgLabels(rows))
		}
	}
	for _, id := range []uuid.UUID{partial, none} {
		if rows, _ := effectstest.ZgRows(g, id); len(rows) != 0 {
			t.Errorf("card %s without the whole word has rows %v", id, effectstest.ZgLabels(rows))
		}
	}

	effectstest.ApaMana(me, "C", "C")
	if err := g.ActivateCatalogAbility(me.ID, byText, 0, game.ActivateAbilityParams{Ref: "grant:bicycle-elemental/cycling:0:0"}); err != nil {
		t.Fatalf("cycle: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Graveyard.Contains(byText) {
		t.Error("the cycled card is not in the graveyard")
	}
	if got := effectstest.CountersOn(g, elemental, game.CounterPlusOne); got != 1 {
		t.Errorf("%d +1/+1 counters after a cycle, want 1", got)
	}
}
