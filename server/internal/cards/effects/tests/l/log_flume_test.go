package testsl

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// log_flume_test.go pins Log Flume (S82 GAP12, #6479) and ADR 0240's
// creatures in a log: the visit, the target rule (owner answer Q37), the
// block rule and the end of turn.

const logFlumeOracle = "24981a69-c5a2-4e79-877c-eccc179efa03"

// logFlumeLog visits Log Flume for seat 0 and puts `picks` in a log.
func logFlumeLog(t *testing.T, g *game.Game, picks ...uuid.UUID) {
	t.Helper()
	me := g.Seats[0]
	effectstest.PushAttraction(g, me.ID, "Log Flume", logFlumeOracle, effectstest.EveryNumber...)
	effectstest.RollToVisit(t, g, me.ID)
	effectstest.FrSettle(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID, picks...)
	effectstest.FrSettle(t, g)
}

func logMembers(g *game.Game) [][]uuid.UUID {
	var out [][]uuid.UUID
	for _, l := range g.Logs {
		var ids []uuid.UUID
		for _, m := range l.Members {
			ids = append(ids, m.ID)
		}
		out = append(out, ids)
	}
	return out
}

func TestLogFlumeVisitPutsTheChosenCreaturesInOneLog(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me := g.Seats[0]
	a := effectstest.PushVanillaCreature(g, me.ID, "A", 2, 2)
	b := effectstest.PushVanillaCreature(g, me.ID, "B", 2, 2)
	effectstest.PushVanillaCreature(g, me.ID, "C", 2, 2)
	logFlumeLog(t, g, a, b)
	got := logMembers(g)
	if len(got) != 1 || !slices.Equal(got[0], []uuid.UUID{a, b}) {
		t.Fatalf("logs %v, want one log of A and B", got)
	}
	if g.Logs[0].Controller != me.ID {
		t.Errorf("the log is %v's, want the visiting player's", g.Logs[0].Controller)
	}
	if mates := g.InALogWithForEffect(a); !slices.Equal(mates, []uuid.UUID{b}) {
		t.Errorf("A is in a log with %v, want B", mates)
	}
}

// "Until end of turn": the cleanup step ends the log (CR 514.2).
func TestLogFlumeLogEndsAtEndOfTurn(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me := g.Seats[0]
	a := effectstest.PushVanillaCreature(g, me.ID, "A", 2, 2)
	b := effectstest.PushVanillaCreature(g, me.ID, "B", 2, 2)
	logFlumeLog(t, g, a, b)
	effectstest.AdvanceTo(t, g, game.StepCleanup)
	if g.Turn.Step == game.StepCleanup {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatal(err)
		}
	}
	if len(g.Logs) != 0 {
		t.Errorf("logs %v survived the turn", logMembers(g))
	}
}

// Q37: a spell you control that targets one creature in the log targets
// them all, and an effect that can hit many objects (damage) hits each.
// A creature outside the log is untouched.
func TestLogFlumeSpellThatTargetsOneHitsTheWholeLog(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me := g.Seats[0]
	a := effectstest.PushVanillaCreature(g, me.ID, "A", 2, 2)
	b := effectstest.PushVanillaCreature(g, me.ID, "B", 2, 2)
	c := effectstest.PushVanillaCreature(g, me.ID, "C", 2, 2)
	logFlumeLog(t, g, a, b)
	before := len(g.Events)
	bolt := effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.OracleByName("Lightning Bolt"), []game.TargetRef{effectstest.FrCard(a)})
	item := g.StackItemForEffect(bolt)
	if item == nil || len(item.Targets) != 1 || len(item.LogTargets) != 1 || item.LogTargets[0].ID != b {
		t.Fatalf("the spell's targets: %+v, log targets %+v; want A picked and B with it", item.Targets, item.LogTargets)
	}
	became := map[uuid.UUID]bool{}
	for _, ev := range g.Events[before:] {
		if ev.Kind == game.EventBecomesTarget {
			became[ev.Target] = true
		}
	}
	if !became[a] || !became[b] || became[c] {
		t.Errorf("became targets %v, want A and B only", became)
	}
	effectstest.FrSettle(t, g)
	if effectstest.FindBattlefieldCardForTest(g, a) != nil || effectstest.FindBattlefieldCardForTest(g, b) != nil {
		t.Error("Lightning Bolt did not deal 3 to both creatures in the log")
	}
	if effectstest.FindBattlefieldCardForTest(g, c) == nil {
		t.Error("the creature outside the log was hit")
	}
}

// Giant Growth, a card body moved onto the contract: every creature in the
// log gets +3/+3.
func TestLogFlumeGiantGrowthPumpsTheWholeLog(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me := g.Seats[0]
	a := effectstest.PushVanillaCreature(g, me.ID, "A", 2, 2)
	b := effectstest.PushVanillaCreature(g, me.ID, "B", 2, 2)
	logFlumeLog(t, g, a, b)
	effectstest.CastCatalogSpell(t, g, "Giant Growth", "Instant", effectstest.OracleByName("Giant Growth"), []game.TargetRef{effectstest.FrCard(b)})
	effectstest.FrSettle(t, g)
	for _, id := range []uuid.UUID{a, b} {
		if p := effectstest.FindBattlefieldCardForTest(g, id).CurrentPower(); p != 5 {
			t.Errorf("power %d, want 5", p)
		}
	}
}

// Heroic sees a creature that became a target for being in the log.
func TestLogFlumeHeroicTriggersForACreatureInTheLog(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me := g.Seats[0]
	a := effectstest.PushVanillaCreature(g, me.ID, "A", 2, 2)
	hoplite := effectstest.PushCatalogPermanent(g, me.ID, "Battlewise Hoplite", "Creature — Human Soldier", effectstest.OracleByName("Battlewise Hoplite"), false)
	logFlumeLog(t, g, a, hoplite)
	effectstest.CastCatalogSpell(t, g, "Giant Growth", "Instant", effectstest.OracleByName("Giant Growth"), []game.TargetRef{effectstest.FrCard(a)})
	effectstest.FrSettle(t, g)
	if n := effectstest.FindBattlefieldCardForTest(g, hoplite).Counters[game.CounterPlusOne]; n != 1 {
		t.Errorf("Battlewise Hoplite has %d +1/+1 counters, want 1 from heroic", n)
	}
}

// "A spell or ability YOU control": an opponent's spell targets only what
// it picked.
func TestLogFlumeOpponentsSpellTargetsOnlyItsPick(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me, them := g.Seats[0], g.Seats[1]
	a := effectstest.PushVanillaCreature(g, me.ID, "A", 2, 2)
	b := effectstest.PushVanillaCreature(g, me.ID, "B", 2, 2)
	logFlumeLog(t, g, a, b)
	g.WithWriteLock(func() { g.Logs[0].Controller = them.ID })
	bolt := effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.OracleByName("Lightning Bolt"), []game.TargetRef{effectstest.FrCard(a)})
	if item := g.StackItemForEffect(bolt); item == nil || len(item.LogTargets) != 0 {
		t.Fatalf("a spell of a player other than the log's targeted the log: %+v", item)
	}
	effectstest.FrSettle(t, g)
	if effectstest.FindBattlefieldCardForTest(g, b) == nil {
		t.Error("B was hit by a spell that did not target it")
	}
}

// The block rule: a block on one creature of the log is taken back as
// the declaration completes; blocking every one of them stands.
func TestLogFlumeCreaturesCantBeBlockedUnlessAllAreBlocked(t *testing.T) {
	for _, tc := range []struct {
		name     string
		blockAll bool
	}{{"one blocked", false}, {"all blocked", true}} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.InMainPhase(t)
			me, them := g.Seats[0], g.Seats[1]
			a := effectstest.PushVanillaCreature(g, me.ID, "A", 2, 2)
			b := effectstest.PushVanillaCreature(g, me.ID, "B", 2, 2)
			w1 := effectstest.PushVanillaCreature(g, them.ID, "Wall 1", 0, 4)
			w2 := effectstest.PushVanillaCreature(g, them.ID, "Wall 2", 0, 4)
			logFlumeLog(t, g, a, b)
			effectstest.DeclareAttack(t, g, them.ID, a, b)
			effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
			if err := g.DeclareBlocker(w1, a); err != nil {
				t.Fatalf("DeclareBlocker: %v", err)
			}
			if tc.blockAll {
				if err := g.DeclareBlocker(w2, b); err != nil {
					t.Fatalf("DeclareBlocker: %v", err)
				}
			}
			if err := g.FinishBlocks(them.ID); err != nil {
				t.Fatalf("FinishBlocks: %v", err)
			}
			blocking := effectstest.FindBattlefieldCardForTest(g, w1).BlockingTarget == a
			if blocking != tc.blockAll {
				t.Errorf("Wall 1 blocking A = %v, want %v", blocking, tc.blockAll)
			}
		})
	}
}

// A creature of the log that is not attacking can't be blocked, so the
// one that is can't be either.
func TestLogFlumeAnAttackerWhoseLogMateStaysHomeIsUnblockable(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me, them := g.Seats[0], g.Seats[1]
	a := effectstest.PushVanillaCreature(g, me.ID, "A", 2, 2)
	b := effectstest.PushVanillaCreature(g, me.ID, "B", 2, 2)
	w := effectstest.PushVanillaCreature(g, them.ID, "Wall", 0, 4)
	logFlumeLog(t, g, a, b)
	effectstest.DeclareAttack(t, g, them.ID, a)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlocker(w, a); err != nil {
		t.Fatalf("DeclareBlocker: %v", err)
	}
	if err := g.FinishBlocks(them.ID); err != nil {
		t.Fatalf("FinishBlocks: %v", err)
	}
	if effectstest.FindBattlefieldCardForTest(g, w).BlockingTarget != uuid.Nil {
		t.Error("the block on A stood while B stayed home")
	}
}

// Outside a log nothing changes: a spell carries no log targets.
func TestNoLogNoLogTargets(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me := g.Seats[0]
	a := effectstest.PushVanillaCreature(g, me.ID, "A", 2, 2)
	effectstest.PushVanillaCreature(g, me.ID, "B", 2, 2)
	bolt := effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.OracleByName("Lightning Bolt"), []game.TargetRef{effectstest.FrCard(a)})
	if item := g.StackItemForEffect(bolt); item == nil || item.LogTargets != nil {
		t.Fatalf("log targets without a log: %+v", item)
	}
}
