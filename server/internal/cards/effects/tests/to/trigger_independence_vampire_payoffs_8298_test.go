package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_vampire_payoffs_8298_test.go — #8298, ADR 0018's
// thirty-eighth amendment: Cordial Vampire's "put a +1/+1 counter on each
// Vampire you control" and Elenda, the Dusk Rose's "create X 1/1 Vampire
// tokens, where X is Elenda's power" declare footprints, so a wipe over
// either beside drains goes on with no prompt, and a batch whose order
// shows still asks.

// cordialVampireOracle is declared in
// trigger_order_suggest_departed_power_8285_test.go.
const elendaOracle = "ce35f262-b93f-4409-8b33-26a7ed7abac8"

func TestTheVampirePayoffsDeclareFootprints(t *testing.T) {
	rows := game.CatalogTriggers(cordialVampireOracle)
	if len(rows) != 1 || len(rows[0].Footprint) != 1 || rows[0].Footprint[0].Kind != game.FootprintCounterOnEachSubtype ||
		rows[0].Footprint[0].Subtype != "Vampire" || rows[0].Footprint[0].N != 1 || rows[0].Footprint[0].Counter != game.CounterPlusOne {
		t.Errorf("Cordial Vampire: rows %+v, want one row with a +1/+1 counter on each Vampire", rows)
	}
	rows = game.CatalogTriggers(elendaOracle)
	if len(rows) != 2 {
		t.Fatalf("Elenda: %d rows, want 2", len(rows))
	}
	if fp := rows[0].Footprint; len(fp) != 1 || fp[0].Kind != game.FootprintCounterOnSource {
		t.Errorf("Elenda's counter row: %+v, want a counter on her", fp)
	}
	if fp := rows[1].Footprint; len(fp) != 1 || fp[0].Kind != game.FootprintCreateToken || !fp[0].AmountFromItem {
		t.Errorf("Elenda's token row: %+v, want Vampire tokens counted off the item", fp)
	}
}

// The issue's Cordial board, with Blood Artist for the drains: every
// Vampire died in the wipe, so the counters land nowhere in any order.
func TestAWipeOverCordialVampireAndBloodArtistDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, "Cordial Vampire", "Creature — Vampire", cordialVampireOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Blood Artist", "Creature — Vampire", bloodArtistOracle, false)
	effectstest.PushVanillaCreature(g, me.ID, "Bear A", 2, 2)
	effectstest.PushVanillaCreature(g, opp.ID, "Bear B", 2, 2)
	effectstest.ToMain(t, g)
	life, oppLife := me.Life, opp.Life

	if ch := wrath(t, g); ch != nil {
		t.Fatalf("Cordial Vampire beside Blood Artist after a wipe asked: %q", ch.TriggerOrderWhy)
	}
	if me.Life != life+4 || opp.Life != oppLife-4 {
		t.Errorf("life %d → %d and %d → %d, want +4 and -4", life, me.Life, oppLife, opp.Life)
	}
}

// The issue's Elenda board: Elenda, Blood Artist and a Bear beside an
// opponent's two Bears. Elenda's counters find no Elenda, and her X was
// frozen as her death trigger was put on the stack, so no order differs.
func TestAWipeOverElendaAndBloodArtistDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, "Elenda, the Dusk Rose", "Legendary Creature — Vampire Knight", elendaOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Blood Artist", "Creature — Vampire", bloodArtistOracle, false)
	effectstest.PushVanillaCreature(g, me.ID, "Bear A", 2, 2)
	effectstest.PushVanillaCreature(g, opp.ID, "Bear B", 2, 2)
	effectstest.PushVanillaCreature(g, opp.ID, "Bear C", 2, 2)
	effectstest.ToMain(t, g)
	life, oppLife := me.Life, opp.Life

	if ch := wrath(t, g); ch != nil {
		t.Fatalf("Elenda beside Blood Artist after a wipe asked: %q", ch.TriggerOrderWhy)
	}
	if me.Life != life+5 || opp.Life != oppLife-5 {
		t.Errorf("life %d → %d and %d → %d, want +5 and -5", life, me.Life, oppLife, opp.Life)
	}
	// Elenda's power was 1 as she died: one lifelink Vampire.
	if n := countTokensNamed(g, me.ID, "Vampire"); n != 1 {
		t.Errorf("%d Vampire tokens, want 1", n)
	}
}

// The order still shows where it can.
func TestTheVampirePayoffsStillAskWhenTheOrderShows(t *testing.T) {
	t.Run("Elenda's Vampires under a living Cordial Vampire", func(t *testing.T) {
		// Elenda dies alone. Cordial Vampire's counters land on her
		// tokens only if her trigger resolves first.
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.PushCatalogPermanent(g, me.ID, "Cordial Vampire", "Creature — Vampire", cordialVampireOracle, false)
		elenda := effectstest.PushCatalogPermanent(g, me.ID, "Elenda, the Dusk Rose", "Legendary Creature — Vampire Knight", elendaOracle, false)
		effectstest.ToMain(t, g)
		if err := g.DestroyPermanentForEffect(elenda); err != nil {
			t.Fatal(err)
		}
		ch := effectstest.SettleUntilOrderPrompt(t, g)
		if ch == nil {
			t.Fatal("Elenda's Vampires and Cordial Vampire's counters must ask")
		}
		if ch.TriggerOrderWhy != "Cordial Vampire watches permanents entering the battlefield." {
			t.Errorf("the prompt says %q", ch.TriggerOrderWhy)
		}
	})
}

// Living Vampires take the counters in every order when nothing else in
// the batch touches them: a Bear dies under Cordial Vampire and Blood
// Artist, whose drain reads neither.
func TestCordialVampireOverLivingVampiresBesideADrainDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	cordial := effectstest.PushCatalogPermanent(g, me.ID, "Cordial Vampire", "Creature — Vampire", cordialVampireOracle, false)
	artist := effectstest.PushCatalogPermanent(g, me.ID, "Blood Artist", "Creature — Vampire", bloodArtistOracle, false)
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear A", 2, 2)
	effectstest.ToMain(t, g)
	if err := g.DestroyPermanentForEffect(bear); err != nil {
		t.Fatal(err)
	}
	if ch := settleAnsweringBloodArtist(t, g); ch != nil {
		t.Fatalf("Cordial Vampire's counters beside Blood Artist's drain asked: %q", ch.TriggerOrderWhy)
	}
	for name, id := range map[string]uuid.UUID{"Cordial Vampire": cordial, "Blood Artist": artist} {
		if got := effectstest.CounterCount(g, id, game.CounterPlusOne); got != 1 {
			t.Errorf("%s has %d counters, want 1", name, got)
		}
	}
}

// settleAnsweringBloodArtist passes until an order prompt opens or the
// stack is empty, answering Blood Artist's target with an opponent.
func settleAnsweringBloodArtist(t *testing.T, g *game.Game) *game.PendingChoice {
	t.Helper()
	for i := 0; i < 64; i++ {
		if ch := effectstest.TriggerOrderPrompt(g); ch != nil {
			return ch
		}
		if pickBloodArtistTarget(t, g) {
			continue
		}
		if effectstest.StackFullyEmpty(g) {
			return nil
		}
		if err := g.PassPriority(); err != nil {
			if pickBloodArtistTarget(t, g) {
				continue
			}
			t.Fatalf("pass %d: %v", i, err)
		}
	}
	t.Fatal("the batch did not settle")
	return nil
}

func countTokensNamed(g *game.Game, controller uuid.UUID, subtype string) int {
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == controller && c.IsToken() && c.HasSubtype(subtype) {
			n++
		}
	}
	return n
}
