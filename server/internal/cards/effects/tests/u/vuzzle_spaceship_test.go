package testsu

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const vuzzleOracle = "e2470cf2-7640-416d-a7b6-c6c272803212"

func TestVuzzleSpaceshipIsRegisteredAndWhole(t *testing.T) {
	spec, ok := effects.Lookup(vuzzleOracle)
	if !ok || spec.Name != "Vuzzle Spaceship" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("spec = %+v, %v", spec, ok)
	}
}

// vuzzleCast casts the Spaceship and resolves it.
func vuzzleCast(t *testing.T, g *game.Game, me *game.Player) uuid.UUID {
	t.Helper()
	effectstest.AdvanceToMain(t, g)
	id := effectstest.CastFromHandForTest(t, g, me, "Vuzzle Spaceship", "Artifact Creature — Construct", "{4}{R}{R}", vuzzleOracle, game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	return id
}

// It enters with six +1/+1 counters, a 6/6 with flying.
func TestVuzzleSpaceshipEntersWithSixCountersAndFlies(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	id := vuzzleCast(t, g, me)
	if n := effectstest.CountersOn(g, id, game.CounterPlusOne); n != 6 {
		t.Fatalf("%d +1/+1 counters, want 6", n)
	}
	if c, _ := g.LookupCardForEffect(id); c.CurrentPower() != 6 || c.CurrentToughness() != 6 {
		t.Errorf("%d/%d, want 6/6 (a 0/0 with six counters)", c.CurrentPower(), c.CurrentToughness())
	}
	if !effectstest.HasKeywordOf(g, id, "flying") {
		t.Error("with six counters it has no flying")
	}
}

// Damage removes that many counters instead of being dealt: none is
// marked, and below six counters it loses flying.
func TestVuzzleSpaceshipDamageRemovesCountersInstead(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%4]
	id := vuzzleCast(t, g, me)
	src := effectstest.B12Creature(g, opp.ID, "Pinger", "Creature — Wizard", 1, 1)
	effectstest.DealDamageTo(t, g, src, id, 2)
	g.RunStateChecksForTest()
	if n := effectstest.CountersOn(g, id, game.CounterPlusOne); n != 4 {
		t.Errorf("%d counters after 2 damage, want 4", n)
	}
	if d := effectstest.DamageMarkedOn(g, id); d != 0 {
		t.Errorf("%d damage marked, want none: the damage was replaced", d)
	}
	if effectstest.HasKeywordOf(g, id, "flying") {
		t.Error("with four counters it still has flying")
	}
	// More damage than counters removes them all, and the 0/0 dies.
	effectstest.DealDamageTo(t, g, src, id, 9)
	g.RunStateChecksForTest()
	if g.Battlefield.Contains(id) {
		t.Error("a Spaceship with no counters left is still on the battlefield")
	}
}

// Lasers [3]: attacking with three or more counters it deals 1 damage to
// any target; with fewer the ability doesn't exist.
func TestVuzzleSpaceshipLasersNeedThreeCounters(t *testing.T) {
	for _, tc := range []struct {
		damage int
		want   int
	}{{3, 1}, {4, 0}} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		opp := g.Seats[(g.Turn.ActiveSeat+1)%4]
		id := vuzzleCast(t, g, me)
		src := effectstest.B12Creature(g, opp.ID, "Pinger", "Creature — Wizard", 1, 1)
		effectstest.DealDamageTo(t, g, src, id, tc.damage)
		g.WithWriteLock(func() { effectstest.BattlefieldCardPtr(t, g, id).SummonedThisTurn = false })
		victim := effectstest.B12Creature(g, opp.ID, "Victim", "Creature — Bear", 2, 2)
		target := victim
		if tc.want == 0 {
			target = uuid.Nil
		}
		effectstest.AttackWithTrigger(t, g, id, opp.ID, target)
		if got := effectstest.DamageMarkedOn(g, victim); got != tc.want {
			t.Errorf("with %d counters the Lasers dealt %d, want %d", 6-tc.damage, got, tc.want)
		}
	}
}
