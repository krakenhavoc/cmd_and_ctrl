package testsr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// rock_hydra_test.go — S82 seam "counter-spending-prevention-static"
// (#5458): Rock Hydra (LEA, #5642), driven through the engine, including
// the clause it was skipped for: "For each 1 damage that would be dealt to
// this creature, if it has a +1/+1 counter on it, remove a +1/+1 counter
// from it and prevent that 1 damage."

const rockHydraOracle = "aff84707-f5f8-4f53-869e-feec78da8d8d"

// rockHydraOn puts Rock Hydra under `who` with `n` +1/+1 counters, its
// printed 0/0 base.
func rockHydraOn(g *game.Game, who uuid.UUID, n int) uuid.UUID {
	id := effectstest.PushCatalogPermanent(g, who, "Rock Hydra", "Creature — Hydra", rockHydraOracle, false)
	c := effectstest.FindBattlefieldCardForTest(g, id)
	c.Power, c.Toughness = 0, 0
	c.Counters = map[string]int{game.CounterPlusOne: n}
	return id
}

func rockHydraHit(t *testing.T, g *game.Game, source, to uuid.UUID, n int) {
	t.Helper()
	g.WithWriteLock(func() {
		if err := g.DealDamageToCreatureForEffect(source, to, n); err != nil {
			t.Fatal(err)
		}
	})
	g.RunStateChecksForTest()
}

func rockHydraMarked(g *game.Game, id uuid.UUID) int {
	c := effectstest.FindBattlefieldCardForTest(g, id)
	if c == nil {
		return -1
	}
	return c.DamageMarked
}

// Cast for X = 3 it enters with three counters; 2 damage removes two of
// them and is prevented; 2 more removes the last and deals 1, and the 0/0
// Hydra with 1 damage dies.
func TestRockHydraRemovesACounterForEachDamageInstead(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	hydra := effectstest.CastXSpell(t, g, "Rock Hydra", "Creature — Hydra", rockHydraOracle, "{X}{R}{R}", 3, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.PlusOnes(g, hydra); got != 3 {
		t.Fatalf("Rock Hydra entered with %d counters, want 3", got)
	}
	src := effectstest.Pr7Creature(g, opp.ID, "Pinger", 1, "R")
	rockHydraHit(t, g, src, hydra, 2)
	if effectstest.PlusOnes(g, hydra) != 1 || rockHydraMarked(g, hydra) != 0 {
		t.Fatalf("counters %d (want 1), damage %d (want 0)", effectstest.PlusOnes(g, hydra), rockHydraMarked(g, hydra))
	}
	rockHydraHit(t, g, src, hydra, 2)
	if g.Battlefield.Contains(hydra) {
		t.Fatal("the last counter prevented 1 of 2 and the 0/0 Hydra took 1, yet it survived")
	}
}

// Only damage to Rock Hydra itself spends its counters.
func TestRockHydraDoesNotShieldOtherCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	hydra := rockHydraOn(g, me.ID, 2)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 5)
	src := effectstest.Pr7Creature(g, opp.ID, "Pinger", 1, "R")
	rockHydraHit(t, g, src, bear, 2)
	if rockHydraMarked(g, bear) != 2 || effectstest.PlusOnes(g, hydra) != 2 {
		t.Fatalf("bear %d damage (want 2), Hydra counters %d (want 2)", rockHydraMarked(g, bear), effectstest.PlusOnes(g, hydra))
	}
}

// Blocked by two creatures, their 4 damage at once is more than its three
// counters: its controller chooses which damage the counters prevent (CR
// 615.7), and a division short of the counters is refused.
func TestRockHydraControllerDividesItsCountersAmongBlockers(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	att, def := g.Seats[0], g.Seats[1]
	hydra := rockHydraOn(g, att.ID, 3)
	a := effectstest.B12Creature(g, def.ID, "Wall A", "Creature — Wall", 2, 9)
	b := effectstest.B12Creature(g, def.ID, "Wall B", "Creature — Wall", 2, 9)
	effectstest.DeclareAttack(t, g, def.ID, hydra)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlocker(a, hydra); err != nil {
		t.Fatalf("DeclareBlocker: %v", err)
	}
	if err := g.DeclareBlocker(b, hydra); err != nil {
		t.Fatalf("DeclareBlocker: %v", err)
	}
	effectstest.FinishBlockDeclarations(t, g)
	var c *game.PendingChoice
	for i := 0; i < 40 && g.Turn.Step != game.StepEndCombat; i++ {
		effectstest.B26AnswerDamageAssignments(t, g)
		if c = rockHydraOpenDivide(g); c != nil {
			break
		}
		effectstest.AnswerOpenOrderingIfAny(t, g, att.ID)
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatalf("AdvanceStep: %v", err)
		}
	}
	if c == nil {
		t.Fatal("no divide_shield prompt for two blockers' damage to the Hydra")
	}
	if c.Chooser != att.ID || c.DivideShield.Charge != 3 || len(c.DivideShield.Entries) != 2 {
		t.Fatalf("prompt %+v, want the Hydra's controller dividing 3 between two blockers", c.DivideShield)
	}
	short := map[uuid.UUID]int{}
	full := map[uuid.UUID]int{}
	for _, en := range c.DivideShield.Entries {
		short[en.ID] = 1
		if en.Source == a {
			full[en.ID] = 2
		} else {
			full[en.ID] = 1
		}
	}
	if err := g.ResolveDivideShield(c.ID, att.ID, short); err == nil {
		t.Fatal("a division of 2 of the 3 counters was accepted")
	}
	if err := g.ResolveDivideShield(c.ID, att.ID, full); err != nil {
		t.Fatalf("ResolveDivideShield: %v", err)
	}
	g.RunStateChecksForTest()
	if g.Battlefield.Contains(hydra) {
		t.Fatal("three counters spent and 1 damage dealt to a 0/0, yet the Hydra survived")
	}
}

// CR 615.12: damage that can't be prevented is dealt in full and removes
// no counter.
func TestRockHydraUnpreventableDamageKeepsItsCounters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	hydra := rockHydraOn(g, me.ID, 3)
	src := effectstest.Pr7Creature(g, opp.ID, "Pinger", 1, "R")
	g.WithWriteLock(func() { g.DamageCantBePreventedThisTurnForEffect(uuid.Nil, "Skullcrack") })
	rockHydraHit(t, g, src, hydra, 2)
	if effectstest.PlusOnes(g, hydra) != 3 || rockHydraMarked(g, hydra) != 2 {
		t.Fatalf("counters %d (want 3), damage %d (want 2)", effectstest.PlusOnes(g, hydra), rockHydraMarked(g, hydra))
	}
}

// {R}: the next 1 damage is prevented by the shield, the static takes the
// next from a counter, and the rest is dealt.
func TestRockHydraRedShieldPreventsTheNextOne(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	hydra := rockHydraOn(g, me.ID, 1)
	effectstest.FindBattlefieldCardForTest(g, hydra).Toughness = 5
	effectstest.AdvanceToMain(t, g)
	if err := effectstest.HobActivateStrict(t, g, me.ID, hydra, "{R}"); err != nil {
		t.Fatalf("activate {R}: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	src := effectstest.Pr7Creature(g, opp.ID, "Pinger", 1, "R")
	g.WithWriteLock(func() {
		if err := g.DealDamageToCreatureForEffect(src, hydra, 3); err != nil {
			t.Fatal(err)
		}
	})
	effectstest.AnswerTheOrderingPrompt(t, g)
	g.RunStateChecksForTest()
	if effectstest.PlusOnes(g, hydra) != 0 || rockHydraMarked(g, hydra) != 1 {
		t.Fatalf("counters %d (want 0), damage %d (want 1)", effectstest.PlusOnes(g, hydra), rockHydraMarked(g, hydra))
	}
}

// {R} is a cost: a pool with no red mana can't pay it.
func TestRockHydraRedShieldNeedsRedMana(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	hydra := rockHydraOn(g, me.ID, 1)
	effectstest.AdvanceToMain(t, g)
	if err := effectstest.HobActivateStrict(t, g, me.ID, hydra, "{G}"); err == nil {
		t.Fatal("paid {R} with green mana")
	}
}

// {R}{R}{R}: a +1/+1 counter, only during your upkeep.
func TestRockHydraGrowsOnlyDuringYourUpkeep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	hydra := rockHydraOn(g, me.ID, 1)
	effectstest.AdvanceToMain(t, g)
	effectstest.FillPoolColored(me, "R", 3)
	if err := effectstest.InvB1Activate(g, me.ID, hydra, 1); err == nil {
		t.Fatal("activated outside your upkeep")
	}
	effectstest.StepToSeat(t, g, 0, game.StepUpkeep)
	effectstest.FillPoolColored(me, "R", 2)
	if err := effectstest.InvB1Activate(g, me.ID, hydra, 1); err == nil {
		t.Fatal("activated with only {R}{R}")
	}
	effectstest.FillPoolColored(me, "R", 1)
	if err := effectstest.InvB1Activate(g, me.ID, hydra, 1); err != nil {
		t.Fatalf("activate in upkeep: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.PlusOnes(g, hydra); got != 2 {
		t.Fatalf("counters %d, want 2", got)
	}
}

func rockHydraOpenDivide(g *game.Game) *game.PendingChoice {
	var out *game.PendingChoice
	g.ReadSnapshot(func() {
		for _, c := range g.PendingChoices {
			if c != nil && c.Kind == game.PendingChoiceDivideShield {
				out = c
			}
		}
	})
	return out
}
