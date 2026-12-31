package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_counters_9896_test.go — #9896's "two counter writes
// on one object" row (trig132, seed 13202 t7): Yahenni's own +1/+1 counter
// beside Cordial Vampire's "+1/+1 counter on each Vampire you control" asked
// "These triggers both change Yahenni", though adding +1/+1 counters
// commutes when nothing reads the count between the items.

// yahenniTable seats Yahenni, Cordial Vampire and the named permanents with
// the active player, and a Bear with the next player, and kills the Bear.
func yahenniTable(t *testing.T, names ...[2]string) (g *game.Game, yahenni, cordial uuid.UUID) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	yahenni = effectstest.PushCatalogPermanent(g, me.ID, "Yahenni, Undying Partisan", "Legendary Creature — Zombie Vampire", effectstest.OracleByName("Yahenni, Undying Partisan"), false)
	cordial = effectstest.PushCatalogPermanent(g, me.ID, "Cordial Vampire", "Creature — Vampire", effectstest.OracleByName("Cordial Vampire"), false)
	for _, n := range names {
		effectstest.PushCatalogPermanent(g, me.ID, n[0], n[1], effectstest.OracleByName(n[0]), false)
	}
	bear := effectstest.PushCatalogPermanent(g, opp.ID, "Bear", "Creature — Bear", "", false)
	effectstest.SettleWithoutPrompts(t, g)
	g.WithWriteLock(func() {
		if err := g.SacrificeAllKeyedForEffect(uuid.Nil, []uuid.UUID{bear}, game.KeyedTail{}); err != nil {
			t.Fatalf("SacrificeAllKeyedForEffect: %v", err)
		}
	})
	return g, yahenni, cordial
}

func TestYahenniBesideCordialVampireDoesNotAsk(t *testing.T) {
	g, yahenni, cordial := yahenniTable(t)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if got := effectstest.CounterCount(g, yahenni, game.CounterPlusOne); got != 2 {
		t.Errorf("Yahenni has %d counters, want 2", got)
	}
	if got := effectstest.CounterCount(g, cordial, game.CounterPlusOne); got != 1 {
		t.Errorf("Cordial Vampire has %d counters, want 1", got)
	}
}

// Still asks: a watcher of +1/+1 counters being put (Simic Ascendancy), and
// a static that can change creature types (Arcane Adaptation), which could
// change which creatures are Vampires.
func TestYahenniBesideCordialVampireStillAsksWhenTheCountersShow(t *testing.T) {
	parallelUnlessRace(t)
	for _, n := range [][2]string{
		{"Simic Ascendancy", "Enchantment"},
		{"Arcane Adaptation", "Enchantment"},
	} {
		g, _, _ := yahenniTable(t, n)
		ch := effectstest.SettleUntilOrderPrompt(t, g)
		if ch == nil {
			t.Errorf("%s: no order prompt", n[0])
			continue
		}
		t.Logf("%s: %q", n[0], ch.TriggerOrderWhy)
	}
}
