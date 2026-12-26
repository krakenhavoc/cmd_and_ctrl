package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_that_many_energy_test.go — #8573: "you get that
// many {E}" (Sphinx of the Revelation's gain, Peema Trailblazer's,
// Empyreal Voyager's and Aurora Shifter's combat damage) was a closure,
// so every batch with one asked "The game can't yet compare …". In the
// trig84 audit Sphinx of the Revelation asked beside its own second
// trigger and beside Ajani's Pridemate. The rows are an effects.Do of
// GetEnergyThatMany now, and declare an energy step.

const sphinxOfTheRevelationOracle = "9b8f6c6a-49a1-4061-a2c4-5be612e138fa"

func TestThatManyEnergyRowsDeclareAnEnergyStep(t *testing.T) {
	for name, oracle := range map[string]string{
		"Sphinx of the Revelation": sphinxOfTheRevelationOracle,
		"Peema Trailblazer":        "88600bd4-4dcc-4788-bba4-78b6cf5ad8f8",
		"Empyreal Voyager":         "e7112d60-1154-4770-9ec4-c7038157be8a",
		"Aurora Shifter":           "d499e473-aed8-4c8b-8cf0-a43bcc5f40cf",
	} {
		found := false
		for _, r := range game.CatalogTriggers(oracle) {
			if r.Key != name+" — you get that many {E}" {
				continue
			}
			found = true
			if fp := r.Footprint; len(fp) != 1 || fp[0].Kind != game.FootprintEnergy {
				t.Errorf("%s: footprint %+v, want one energy step", r.Key, fp)
			}
		}
		if !found {
			t.Errorf("%s: no \"you get that many {E}\" row", name)
		}
	}
}

// One gain under Sphinx of the Revelation and Ajani's Pridemate: the
// energy and the counter can't change each other, so no prompt, and
// both happen.
func TestSphinxOfTheRevelationBesidePridemateDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "Sphinx of the Revelation", "Artifact Creature — Sphinx", sphinxOfTheRevelationOracle, false)
	mate := pushPridemate(g, me.ID)
	effectstest.ToMain(t, g)
	energy := me.Energy
	g.WithWriteLock(func() { _ = g.ChangePlayerLifeForEffect(uuid.Nil, me.ID, 3) })
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if me.Energy != energy+3 {
		t.Errorf("energy %d → %d, want +3", energy, me.Energy)
	}
	if n := effectstest.CounterCount(g, mate, game.CounterPlusOne); n != 1 {
		t.Errorf("Pridemate has %d +1/+1 counters, want 1", n)
	}
}

// Two Sphinxes see one gain: two energy gains of the same amount, which
// commute. No prompt, and both are got.
func TestTwoSphinxesOfTheRevelationDoNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "Sphinx of the Revelation", "Artifact Creature — Sphinx", sphinxOfTheRevelationOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Sphinx of the Revelation", "Artifact Creature — Sphinx", sphinxOfTheRevelationOracle, false)
	mate := pushPridemate(g, me.ID)
	effectstest.ToMain(t, g)
	energy := me.Energy
	g.WithWriteLock(func() { _ = g.ChangePlayerLifeForEffect(uuid.Nil, me.ID, 2) })
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if me.Energy != energy+4 {
		t.Errorf("energy %d → %d, want +4", energy, me.Energy)
	}
	if n := effectstest.CounterCount(g, mate, game.CounterPlusOne); n != 1 {
		t.Errorf("Pridemate has %d +1/+1 counters, want 1", n)
	}
}
