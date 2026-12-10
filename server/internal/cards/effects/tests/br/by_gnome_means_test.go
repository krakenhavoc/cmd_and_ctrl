package testsbr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// By Gnome Means (S82 gap8 g024, seam S8-12): a Gnome for a counter, and a
// counter of any kind a printed card refers to for an artifact.

const byGnomeMeansOracle = "bc827191-e7ed-45ae-a084-a19d16b936e3"

func TestByGnomeMeansIsFull(t *testing.T) {
	spec, ok := effects.Lookup(byGnomeMeansOracle)
	if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("spec = %+v", spec)
	}
}

func TestByGnomeMeansRemovesACounterForAGnome(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	ench := effectstest.PushCatalogPermanent(g, me.ID, "By Gnome Means", "Enchantment", byGnomeMeansOracle, false)
	mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Theirs", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() {
		effectstest.FindBattlefieldCardForTest(g, mine).Counters = map[string]int{"charge": 1}
		effectstest.FindBattlefieldCardForTest(g, theirs).Counters = map[string]int{"charge": 1}
	})
	effectstest.FloatForTest(g, me, "CW")
	// Not from a permanent an opponent controls.
	if err := g.ActivateCatalogAbility(me.ID, ench, 0, game.ActivateAbilityParams{Strict: true, CounterSourceIDs: []uuid.UUID{theirs}, CounterKind: "charge"}); err == nil {
		t.Fatal("removed a counter from an opponent's permanent")
	}
	if err := g.ActivateCatalogAbility(me.ID, ench, 0, game.ActivateAbilityParams{Strict: true, CounterSourceIDs: []uuid.UUID{mine}, CounterKind: "charge"}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.FindBattlefieldCardForTest(g, mine).Counters["charge"]; n != 0 {
		t.Errorf("charge counters left %d, want 0", n)
	}
	gnomes := 0
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Gnome" && c.Controller == me.ID {
			gnomes++
		}
	}
	if gnomes != 1 {
		t.Errorf("gnomes = %d, want 1", gnomes)
	}
}

func TestByGnomeMeansPutsAChosenPrintedKindOnTheTarget(t *testing.T) {
	effectstest.InstallOracleFacts(t, effectstest.FakeOracleFacts{
		"a": {Name: "A", Text: "Put a stroopwafel counter on target creature."},
		"b": {Name: "B", Text: "Remove a charge counter from this."},
	})
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	ench := effectstest.PushCatalogPermanent(g, me.ID, "By Gnome Means", "Enchantment", byGnomeMeansOracle, false)
	art := effectstest.B12Permanent(g, me.ID, "Bauble", "Artifact")
	target := effectstest.B12Creature(g, opp.ID, "Theirs", "Creature — Bear", 2, 2)
	effectstest.FloatForTest(g, me, "CW")
	if err := g.ActivateCatalogAbility(me.ID, ench, 1, game.ActivateAbilityParams{
		Strict:       true,
		Targets:      []game.TargetRef{{Kind: game.TargetCard, ID: target}},
		SacrificeIDs: []uuid.UUID{art},
	}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.LatestOptionPickFor(g, me.ID)
	if pick == nil || len(pick.PickOptions) != 2 {
		t.Fatalf("kind prompt = %+v, want the two printed kinds", pick)
	}
	effectstest.BlbSTPickOption(t, g, me.ID, "stroopwafel")
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.FindBattlefieldCardForTest(g, target).Counters["stroopwafel"]; n != 1 {
		t.Errorf("stroopwafel counters = %d, want 1", n)
	}
	if _, ok := effectstest.BattlefieldCard(g, art); ok {
		t.Error("the artifact was not sacrificed")
	}
}
