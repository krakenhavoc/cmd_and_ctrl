package testss82v

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// CR 714.3c puts the precombat main phase's lore counter on each Saga "with
// one or more chapter abilities". Urza's Saga under Blood Moon has none (CR
// 305.7), so it stops where it is; when Blood Moon leaves it goes on from
// there rather than being sacrificed for counters it should not have.
func TestUrzasSagaUnderBloodMoonStopsAdvancing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	saga := effectstest.PushCatalogHandCard(me, "Urza's Saga", "Enchantment Land — Urza's Saga", effectstest.OracleByName("Urza's Saga"))
	if err := g.CastSpell(me.ID, saga, game.CastSpellParams{}); err != nil {
		t.Fatalf("playing Urza's Saga: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)

	moon := effectstest.PushCatalogPermanent(g, g.Seats[1].ID, "Blood Moon", "Enchantment", effectstest.OracleByName("Blood Moon"), false)
	for turn := 1; turn <= 2; turn++ {
		effectstest.AdvanceToPrecombatMainOf(t, g, me.Seat)
		effectstest.PassPriorityAroundTable(t, g)
		if got := effectstest.LoreCountersOn(g, saga); got != 1 {
			t.Fatalf("lore counters %d turns into Blood Moon = %d, want 1", turn, got)
		}
	}

	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(moon); err != nil {
			t.Fatalf("destroying Blood Moon: %v", err)
		}
	})
	g.RunStateChecksForTest()
	effectstest.AdvanceToPrecombatMainOf(t, g, me.Seat)
	if got := effectstest.LoreCountersOn(g, saga); got != 2 {
		t.Fatalf("lore counters the turn after Blood Moon left = %d, want 2", got)
	}
	if effectstest.TriggerOnStack(g, saga) == nil {
		t.Error("chapter II did not trigger")
	}
}

// The same rule for a Saga creature under Humility.
func TestASummonUnderHumilityStopsAdvancing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.PushCatalogPermanent(g, g.Seats[1].ID, "Humility", "Enchantment", effectstest.OracleByName("Humility"), false)
	saga := effectstest.PushCatalogPermanent(g, me.ID, "Summon: Bahamut", "Enchantment Creature — Saga Dragon", effectstest.OracleByName("Summon: Bahamut"), false)
	effectstest.AdvanceToPrecombatMainOf(t, g, me.Seat)
	if got := effectstest.LoreCountersOn(g, saga); got != 0 {
		t.Errorf("lore counters = %d, want 0", got)
	}
}

// A Saga the catalog does not know prints chapters the engine cannot read,
// so it still advances for its player to resolve by hand.
func TestASagaTheCatalogDoesNotKnowStillAdvances(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	saga := effectstest.PushCatalogPermanent(g, me.ID, "Unknown Saga", "Enchantment — Saga", "", false)
	effectstest.AdvanceToPrecombatMainOf(t, g, me.Seat)
	if got := effectstest.LoreCountersOn(g, saga); got != 1 {
		t.Errorf("lore counters = %d, want 1", got)
	}
}
