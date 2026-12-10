package testsl

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const (
	louvaqOracle     = "6068fe7b-2b44-4472-a001-e35dfe52251e"
	louvaqSerraAngel = "4b7ac066-e5c7-43e6-9e7e-2739b24a905d"
)

func louvaqTable(t *testing.T) (*game.Game, *game.Player, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	louvaq := effectstest.PushCatalogPermanent(g, me.ID, "Louvaq, the Aberrant", "Legendary Creature — Mutant", louvaqOracle, false)
	g.WithWriteLock(func() {
		c := effectstest.FindBattlefieldCardForTest(g, louvaq)
		c.Power, c.Toughness = 3, 10
	})
	g.BumpLayerVersionForTest()
	return g, me, opp, louvaq
}

// louvaqHit deals 1 damage from `src` to Louvaq and reports whether it was
// dealt (not prevented by the protection).
func louvaqHit(t *testing.T, g *game.Game, src, louvaq uuid.UUID) bool {
	t.Helper()
	before := effectstest.Pr6Marked(g, louvaq)
	effectstest.Pr6Damage(t, g, src, louvaq, 1)
	return effectstest.Pr6Marked(g, louvaq) > before
}

func TestLouvaqIsProtectedFromModifiedCreaturesOnly(t *testing.T) {
	g, me, opp, louvaq := louvaqTable(t)
	if !effectstest.HasKeywordOnBattlefield(t, g, louvaq, game.ProtectionFromModifiedCreatures) {
		t.Fatal("no protection from modified creatures")
	}
	plain := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	angel := effectstest.PushCatalogPermanent(g, opp.ID, "Serra Angel", "Creature — Angel", louvaqSerraAngel, false)
	g.WithWriteLock(func() {
		c := effectstest.FindBattlefieldCardForTest(g, angel)
		c.Power, c.Toughness = 4, 4
	})
	g.BumpLayerVersionForTest()
	if !louvaqHit(t, g, plain, louvaq) {
		t.Fatal("an unmodified vanilla Bear's damage was prevented")
	}
	if !louvaqHit(t, g, angel, louvaq) {
		t.Fatal("an unmodified Serra Angel (printed flying and vigilance) was read as modified")
	}

	// A +1/+1 counter: its power and toughness differ from printed.
	countered := effectstest.B12Creature(g, opp.ID, "Countered Bear", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() {
		if err := g.AddCounterForEffect(countered, game.CounterPlusOne, 1); err != nil {
			t.Fatal(err)
		}
	})
	// A granted keyword: an ability different from printed.
	flier := effectstest.B12Creature(g, opp.ID, "Flying Bear", "Creature — Bear", 2, 2)
	// A pump until end of turn: its power differs.
	pumped := effectstest.B12Creature(g, opp.ID, "Pumped Bear", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() {
		g.RegisterScopedEffectForEffect(uuid.Nil, g.PinnedObjectsLocked(flier), []game.Mod{game.AddKeywordsMod("flying")}, g.UntilEndOfTurnDuration(), "test: gains flying")
		g.RegisterScopedEffectForEffect(uuid.Nil, g.PinnedObjectsLocked(pumped), []game.Mod{game.ModifyPTMod(1, 0)}, g.UntilEndOfTurnDuration(), "test: +1/+0")
	})
	// The table's layer pass, as any action that put these there runs.
	g.WithWriteLock(func() { g.RecomputeLayersIfStaleLocked() })
	for name, id := range map[string]uuid.UUID{"countered": countered, "flying": flier, "pumped": pumped} {
		if louvaqHit(t, g, id, louvaq) {
			t.Errorf("a %s creature's damage reached Louvaq", name)
		}
	}

	// Blocking: a modified creature can't block it; an unmodified one can.
	var byPumped, byPlain game.BlockRefusal
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		l, _ := g.LookupCardForEffect(louvaq)
		p, _ := g.LookupCardForEffect(pumped)
		b, _ := g.LookupCardForEffect(plain)
		byPumped = g.BlockPairRefusalLocked(&l, &p)
		byPlain = g.BlockPairRefusalLocked(&l, &b)
	})
	if byPumped.Reason != game.BlockReasonProtection || !byPlain.Legal() {
		t.Fatalf("block by pumped: %q (want protection), by plain: %q (want legal)", byPumped.Reason, byPlain.Reason)
	}
	_ = me
}

// The end-step trigger: on each player's end step, a +1/+1 counter on a
// creature that player controls, if Louvaq's controller wants.
func TestLouvaqPutsACounterOnACreatureOfThePlayerWhoseEndStepItIs(t *testing.T) {
	g, me, opp, _ := louvaqTable(t)
	mine := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToStepInTurn(t, g, game.StepEnd)
	effectstest.PickTriggerTarget(t, g, me.ID, mine)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.LayeredCard(t, g, mine); c.Counters[game.CounterPlusOne] != 1 {
		t.Fatalf("counters %v, want one +1/+1", c.Counters)
	}
}
