package teststo

import (
	"errors"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_counter_on_chosen_trig113_test.go — the trig113
// audit (precon tables, seed 11300101 t5): Deeproot Elite's "put a +1/+1
// counter on target Merfolk you control" was B36CounterOnChosenAnimal, a
// closure, so a Merfolk entering beside Topography Tracker's Map asked
// "The game can't yet compare Deeproot Elite's trigger with the others".
// The helper is now a Do of CounterOnChosenTarget, and every triggered row
// built on it declares game.FootprintCounterOnTargets.

func TestCounterOnChosenAnimalRowsDeclareTheirStep(t *testing.T) {
	parallelUnlessRace(t)
	if steps, ok := effects.DoStepsOf(effects.B36CounterOnChosenAnimal); !ok || len(steps) != 1 {
		t.Fatalf("B36CounterOnChosenAnimal is not a Do of one step: %v %v", steps, ok)
	}
	for _, name := range []string{"Deeproot Elite", "Kami of Celebration", "Jenny Flint", "Solitary Sanctuary", "Oath of the Ancient Wood"} {
		o := effectstest.OracleByName(name)
		if o == "" {
			t.Errorf("no catalog row for %s", name)
			continue
		}
		found := false
		for _, r := range game.CatalogTriggers(o) {
			if len(r.Footprint) == 1 && r.Footprint[0].Kind == game.FootprintCounterOnTargets && r.Footprint[0].N == 1 && r.Footprint[0].Counter == game.CounterPlusOne {
				found = true
			}
		}
		if !found {
			t.Errorf("%s: no row declares a +1/+1 counter on its target", name)
		}
	}
}

// Topography Tracker enters beside Deeproot Elite: its Map and the Elite's
// counter don't ask, and both happen.
func TestDeeprootEliteBesideTopographyTrackerDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	elite := effectstest.PushCatalogPermanent(g, me.ID, "Deeproot Elite", "Creature — Merfolk Wizard", effectstest.OracleByName("Deeproot Elite"), false)
	effectstest.SettleWithoutPrompts(t, g)
	tracker := effectstest.EnterCard(t, g, me.ID, game.Card{Name: "Topography Tracker", TypeLine: "Creature — Merfolk Scout", OracleID: effectstest.OracleByName("Topography Tracker"), Power: 2, Toughness: 2})
	for i := 0; ; i++ {
		if i > 64 {
			t.Fatal("the stack never settled")
		}
		if ch := effectstest.TriggerOrderPrompt(g); ch != nil {
			t.Fatalf("an order prompt opened: %q", ch.TriggerOrderWhy)
		}
		if len(g.PendingChoices) > 0 {
			ch := g.PendingChoices[0]
			if ch.Kind != game.PendingChoicePickTarget {
				t.Fatalf("unexpected prompt %s", ch.Kind)
			}
			if err := g.ResolvePickTarget(ch.ID, ch.Chooser, game.TargetRef{Kind: game.TargetCard, ID: tracker}); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if effectstest.StackFullyEmpty(g) {
			break
		}
		if err := g.PassPriority(); err != nil && !errors.Is(err, game.ErrChoicePending) {
			t.Fatal(err)
		}
	}
	maps := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me.ID && c.Name == "Map" {
			maps++
		}
	}
	if maps != 1 {
		t.Errorf("%d Maps, want 1", maps)
	}
	if got := effectstest.PlusOnes(g, tracker); got != 1 || effectstest.PlusOnes(g, elite) != 0 {
		t.Errorf("%d +1/+1 counters on the Tracker, want 1", got)
	}
}
