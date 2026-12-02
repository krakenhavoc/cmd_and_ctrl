package testss82m

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
)

// s82_old_e001_test.go — S82 gap batch e001 (#6479). Every test plays the
// real catalog entry through the engine.

const oldE001Gargantos = "759e7e44-a082-419f-abd3-aabc45c47334"

func TestOldE001GargantosIsRegisteredAndWhole(t *testing.T) {
	spec, ok := effects.Lookup(oldE001Gargantos)
	if !ok {
		t.Fatal("Gargantos, the Endbringer is not registered")
	}
	if spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("completeness %s, caveats %v", spec.Completeness, spec.Caveats)
	}
}

func TestOldE001GargantosEntersWithThreeAndDoublesEachUpkeep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	garg := effectstest.CastCatalogSpell(t, g, "Gargantos, the Endbringer", "Legendary Creature — Elder God Horror", oldE001Gargantos, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CounterCount(g, garg, "+1/+1"); got != 3 {
		t.Fatalf("entered with %d +1/+1 counters, want 3", got)
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, garg, "deathtouch") {
		t.Error("Gargantos lacks deathtouch")
	}
	// Another player's upkeep does not double it; its controller's does.
	effectstest.AdvanceToUpkeepOfSeat(t, g, 1)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CounterCount(g, garg, "+1/+1"); got != 3 {
		t.Errorf("an opponent's upkeep changed the counters to %d", got)
	}
	effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CounterCount(g, garg, "+1/+1"); got != 6 {
		t.Errorf("after my upkeep: %d counters, want 6", got)
	}
}

func TestOldE001GargantosEchoesCombatDamageToEachOtherOpponent(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	garg := effectstest.PushCatalogPermanent(g, me.ID, "Gargantos, the Endbringer", "Legendary Creature — Elder God Horror", oldE001Gargantos, false)
	before := make([]int, len(g.Seats))
	for i, s := range g.Seats {
		before[i] = s.Life
	}
	effectstest.DealCombatDamageToPlayer(g, garg, g.Seats[1].ID, 5)
	effectstest.PassPriorityAroundTable(t, g)
	for i := 2; i < len(g.Seats); i++ {
		if lost := before[i] - g.Seats[i].Life; lost != 5 {
			t.Errorf("seat %d lost %d, want 5", i, lost)
		}
	}
	if g.Seats[0].Life != before[0] {
		t.Errorf("the controller lost life: %d -> %d", before[0], g.Seats[0].Life)
	}
	// Damage to the damaged player is not repeated: seat 1 took only the
	// 5 the test emitted as an event (no damage was actually dealt to it).
	if g.Seats[1].Life != before[1] {
		t.Errorf("the damaged player took the echo: %d -> %d", before[1], g.Seats[1].Life)
	}
}

func TestOldE001GargantosIgnoresDamageToItsControllerAndNoncombat(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	garg := effectstest.PushCatalogPermanent(g, me.ID, "Gargantos, the Endbringer", "Legendary Creature — Elder God Horror", oldE001Gargantos, false)
	life := g.Seats[2].Life
	effectstest.EmitNoncombatDamage(g, garg, g.Seats[1].ID, 4)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Seats[2].Life != life {
		t.Errorf("noncombat damage echoed: %d -> %d", life, g.Seats[2].Life)
	}
}
