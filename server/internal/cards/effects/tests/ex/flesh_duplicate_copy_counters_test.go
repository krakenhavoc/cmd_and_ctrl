package testsex

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// CR 707.9a, 707.5, 702.63a: the vanishing 3 a Flesh Duplicate's copy gained is
// part of its copiable values, and "enters with three time counters" is one of
// vanishing's three abilities, so a Clone of it enters with three as well.

const copyA3FleshDuplicate = "1869eb1e-7786-4fea-8a92-2bd839de47df"

func TestCopyA3ACloneOfAFleshDuplicateEntersWithThreeTimeCounters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	bears := effectstest.SeedCopyableCreature(g, me.ID, "Grizzly Bears", "Creature — Bear", 2, 2)
	dup := effectstest.CastCatalogSpell(t, g, "Flesh Duplicate", "Creature — Shapeshifter Rebel", copyA3FleshDuplicate, nil)
	effectstest.ResolveWithCopyChoice(t, g, bears)
	// Control: the Flesh Duplicate itself.
	if n := effectstest.CountersOn(g, dup, game.CounterTime); n != 3 {
		t.Fatalf("the Flesh Duplicate has %d time counters, want 3", n)
	}

	clone := effectstest.CastCatalogSpell(t, g, "Clone", "Creature — Shapeshifter", effectstest.OracleClone, nil)
	effectstest.ResolveWithCopyChoice(t, g, dup)
	if n := effectstest.CountersOn(g, clone, game.CounterTime); n != 3 {
		t.Errorf("the Clone of the Flesh Duplicate has %d time counters, want 3 (vanishing 3)", n)
	}
	for i := 0; i < 3; i++ {
		effectstest.Cmdr2B17NextUpkeepOfSeat0(t, g)
		// Two vanishing triggers may ask for an order, at the upkeep and
		// again when the last counters go.
		effectstest.B30SettleOrder(t, g)
		effectstest.B30SettleOrder(t, g)
	}
	if _, here := effectstest.BattlefieldCard(g, dup); here {
		t.Error("control: the Flesh Duplicate outlived its three upkeeps")
	}
	if _, here := effectstest.BattlefieldCard(g, clone); here {
		t.Error("the Clone of the Flesh Duplicate has vanishing 3 but never vanished")
	}
}

// Control: a Clone of the plain Bears has no time counters.
func TestCopyA3ACloneOfThePlainCreatureHasNoTimeCounters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	bears := effectstest.SeedCopyableCreature(g, g.Seats[0].ID, "Grizzly Bears", "Creature — Bear", 2, 2)
	clone := effectstest.CastCatalogSpell(t, g, "Clone", "Creature — Shapeshifter", effectstest.OracleClone, nil)
	effectstest.ResolveWithCopyChoice(t, g, bears)
	if n := effectstest.CountersOn(g, clone, game.CounterTime); n != 0 {
		t.Errorf("%d time counters, want 0", n)
	}
}
