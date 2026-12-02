package testscr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const cytoplastRootKinOracle = "c9ed4397-e7b7-469c-94e3-8fc70d88664f"

func rootKinCounterCreature(t *testing.T, g *game.Game, owner uuid.UUID, name string, n int) uuid.UUID {
	t.Helper()
	id := effectstest.B12Push(g, owner, name, "Creature — Bear", "", 2, 2)
	if n > 0 {
		g.WithWriteLock(func() { _ = g.AddCounterForEffect(id, game.CounterPlusOne, n) })
	}
	return id
}

func TestCytoplastRootKinEntersWithFourCountersAndBoostsCounteredCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	withOne := rootKinCounterCreature(t, g, me.ID, "Counter Bear", 1)
	withTwo := rootKinCounterCreature(t, g, me.ID, "Counter Bear 2", 2)
	plain := rootKinCounterCreature(t, g, me.ID, "Plain Bear", 0)
	theirs := rootKinCounterCreature(t, g, opp.ID, "Their Counter Bear", 1)
	kin := effectstest.CastCatalogSpell(t, g, "Cytoplast Root-Kin", "Creature — Elemental Mutant", cytoplastRootKinOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(kin) {
		t.Fatal("Cytoplast Root-Kin did not resolve")
	}
	if got := effectstest.CountersOn(g, kin, game.CounterPlusOne); got != 4 {
		t.Errorf("Root-Kin has %d counters, want 4 (graft 4; its own trigger skips it)", got)
	}
	for id, want := range map[uuid.UUID]int{withOne: 2, withTwo: 3, plain: 0, theirs: 1} {
		if got := effectstest.CountersOn(g, id, game.CounterPlusOne); got != want {
			t.Errorf("creature %s has %d counters, want %d", id, got, want)
		}
	}
}

func TestCytoplastRootKinMovesACounterOntoItself(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	kin := rootKinCounterCreature(t, g, me.ID, "Cytoplast Root-Kin", 1)
	// Make the pushed permanent the real card.
	g.WithWriteLock(func() {
		if c := effectstest.FindBattlefieldCardForTest(g, kin); c != nil {
			c.OracleID = cytoplastRootKinOracle
		}
	})
	donor := rootKinCounterCreature(t, g, me.ID, "Donor", 2)
	bare := rootKinCounterCreature(t, g, me.ID, "Bare", 0)
	effectstest.ApaMana(me, "C", "C", "C", "C")
	if err := g.ActivateCatalogAbility(me.ID, kin, 0, game.ActivateAbilityParams{
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: donor}},
	}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CountersOn(g, kin, game.CounterPlusOne); got != 2 {
		t.Errorf("Root-Kin has %d counters, want 2", got)
	}
	if got := effectstest.CountersOn(g, donor, game.CounterPlusOne); got != 1 {
		t.Errorf("donor has %d counters, want 1", got)
	}
	// A target with no counter gives nothing.
	if err := g.ActivateCatalogAbility(me.ID, kin, 0, game.ActivateAbilityParams{
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bare}},
	}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CountersOn(g, kin, game.CounterPlusOne); got != 2 {
		t.Errorf("a counterless target changed Root-Kin's counters to %d", got)
	}
}

func TestCytoplastRootKinCannotTakeFromAnOpponentsCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	kin := effectstest.B12Push(g, me.ID, "Cytoplast Root-Kin", "Creature — Elemental Mutant", cytoplastRootKinOracle, 0, 0)
	theirs := rootKinCounterCreature(t, g, opp.ID, "Theirs", 1)
	effectstest.ApaMana(me, "C", "C")
	if err := g.ActivateCatalogAbility(me.ID, kin, 0, game.ActivateAbilityParams{
		Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: theirs}},
	}); err == nil {
		t.Error("an opponent's creature was a legal target")
	}
}
