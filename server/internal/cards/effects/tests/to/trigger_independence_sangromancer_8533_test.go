package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_sangromancer_8533_test.go — #8533: Sangromancer's
// two "you may gain 3 life" rows applied a hand-written closure, so they
// declared no footprint and every batch with one of them asked. In the
// trig80 audit that was 12 prompts in one game, each beside Elenda, the
// Dusk Rose's counter on herself. Both rows are an effects.Do of
// GainLife now, and the registry derives a gain of 3.

const sangromancerOracle = "920445ab-0ac2-4de7-bc1c-f5e58eb4424c"

func TestSangromancersRowsDeclareTheirGain(t *testing.T) {
	rows := game.CatalogTriggers(sangromancerOracle)
	if len(rows) != 2 {
		t.Fatalf("Sangromancer: %d triggered rows, want 2", len(rows))
	}
	for _, r := range rows {
		if fp := r.Footprint; len(fp) != 1 || fp[0].Kind != game.FootprintGainLife || fp[0].N != 3 {
			t.Errorf("%s: footprint %+v, want one gain of 3", r.Key, fp)
		}
	}
}

// sangromancerBoard is the audit's board: Sangromancer and Elenda on
// your side, and an opponent's Bear that is about to die.
func sangromancerBoard(t *testing.T) (*game.Game, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, "Sangromancer", "Creature — Vampire Shaman", sangromancerOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Elenda, the Dusk Rose", "Legendary Creature — Vampire Knight", elendaOracle, false)
	effectstest.ToMain(t, g)
	bear := effectstest.PushVanillaCreature(g, opp.ID, "Bear B", 2, 2)
	if err := g.DestroyPermanentForEffect(bear); err != nil {
		t.Fatal(err)
	}
	return g, me
}

// An opponent's creature dies: Sangromancer's gain and Elenda's counter
// can't change each other, so no prompt, and both happen.
func TestSangromancerBesideElendaDoesNotAsk(t *testing.T) {
	g, me := sangromancerBoard(t)
	elenda := effectstest.BattlefieldIDsNamed(g, "Elenda, the Dusk Rose")
	life := me.Life
	prompts, mays := settleSayingYes(t, g)
	if prompts != 0 {
		t.Errorf("%d trigger-order prompts, want 0", prompts)
	}
	if mays != 1 {
		t.Errorf("%d \"you may\" questions, want Sangromancer's one", mays)
	}
	if me.Life != life+3 {
		t.Errorf("life %d → %d, want +3", life, me.Life)
	}
	if len(elenda) != 1 {
		t.Fatalf("%d Elendas on the battlefield", len(elenda))
	}
	if n := effectstest.CounterCount(g, elenda[0], game.CounterPlusOne); n != 1 {
		t.Errorf("Elenda has %d +1/+1 counters, want 1", n)
	}
}

// Ajani's Pridemate reacts to the gain. Since #8553 its trigger is read as
// one more item of the batch: a counter on Pridemate, after the gain,
// which commutes with Elenda's counter, so the same death doesn't ask.
// (It asked while Pridemate was read as a reactor to any gain.)
func TestSangromancerBesideElendaUnderAjanisPridemateDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, "Sangromancer", "Creature — Vampire Shaman", sangromancerOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Elenda, the Dusk Rose", "Legendary Creature — Vampire Knight", elendaOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Ajani's Pridemate", "Creature — Cat Soldier", effectstest.B24AjanisPridemateOracle, false)
	effectstest.ToMain(t, g)
	bear := effectstest.PushVanillaCreature(g, opp.ID, "Bear B", 2, 2)
	if err := g.DestroyPermanentForEffect(bear); err != nil {
		t.Fatal(err)
	}
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Errorf("Sangromancer's gain beside Elenda under Ajani's Pridemate asked: %q", ch.TriggerOrderWhy)
	}
}
