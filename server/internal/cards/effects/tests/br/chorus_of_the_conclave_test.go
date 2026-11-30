package testsbr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// chorus_of_the_conclave_test.go — Chorus of the Conclave and the granted
// "pay any amount of mana" cost whose payments become +1/+1 counters
// (#5574, S82 seam optional-variable-extra-cost).

const (
	chorusOracle   = "e4e6ffab-3f0c-43f8-b1c3-b59c7fcb095d"
	chorusTypeLine = "Legendary Creature — Dryad"
	chorusBearName = "Chorus Test Bear"
)

func TestChorusOfTheConclaveIsRegisteredAndWhole(t *testing.T) {
	spec, ok := effects.Lookup(chorusOracle)
	if !ok {
		t.Fatal("not registered")
	}
	if spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("Completeness = %v, Caveats = %v", spec.Completeness, spec.Caveats)
	}
	if len(spec.PrintedKeywords) != 1 || spec.PrintedKeywords[0] != "forestwalk" {
		t.Errorf("PrintedKeywords = %v, want [forestwalk]", spec.PrintedKeywords)
	}
}

func chorusOnBattlefield(t *testing.T, g *game.Game) (*game.Player, uuid.UUID) {
	t.Helper()
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	return me, effectstest.PushCatalogPermanent(g, me.ID, "Chorus of the Conclave", chorusTypeLine, chorusOracle, false)
}

func chorusBearInHand(g *game.Game, p *game.Player) uuid.UUID {
	id := uuid.New()
	g.WithWriteLock(func() {
		p.Hand.PushTop(game.Card{InstanceID: id, Name: chorusBearName, TypeLine: "Creature — Bear", ManaCost: "{G}{G}",
			Power: 2, Toughness: 2, Colors: []string{"G"}, Owner: p.ID, Controller: p.ID})
	})
	return id
}

func chorusSettle(t *testing.T, g *game.Game) {
	t.Helper()
	for i := 0; i < 24; i++ {
		if effectstest.TriggerOrderPrompt(g) != nil {
			effectstest.AnswerTriggerOrderInOfferedOrder(t, g)
			continue
		}
		if effectstest.StackFullyEmpty(g) && len(g.PendingChoices) == 0 {
			return
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	t.Fatal("the stack did not settle")
}

// times is the announcement "pay the granted cost at index 0 n times"
// (CR 601.2b: the caster announces the amount).
func chorusTimes(n int) []int {
	return make([]int, n)
}

// CR 601.2b, 601.2f, 614.1c: paying three mana of any colour on top of
// the creature's cost makes it enter with three +1/+1 counters.
func TestChorusPaidAmountBecomesThatManyCounters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, _ := chorusOnBattlefield(t, g)
	bear := chorusBearInHand(g, me)
	effectstest.FloatMana(t, g, me, "{G}{G}{W}{U}{C}")
	if err := g.CastSpell(me.ID, bear, game.CastSpellParams{OptionalCosts: chorusTimes(3), Strict: true}); err != nil {
		t.Fatalf("cast paying 3: %v", err)
	}
	if n := me.ManaPool.Total(); n != 0 {
		t.Errorf("%d mana left, want 0: {3} is paid on top of {G}{G}", n)
	}
	chorusSettle(t, g)
	if !g.Battlefield.Contains(bear) {
		t.Fatal("the bear did not resolve")
	}
	if got := effectstest.CountersOn(g, bear, game.CounterPlusOne); got != 3 {
		t.Errorf("%d +1/+1 counters, want 3", got)
	}
	g.RunStateChecksForTest()
	c, _ := effectstest.BattlefieldCard(g, bear)
	if p, _, tough := c.PowerToughness(); p != 5 || tough != 5 {
		t.Errorf("the bear is %d/%d, want 5/5", p, tough)
	}
}

// CR 107.1c: "any number" may be zero; declining puts no counters on.
func TestChorusDeclinedMeansNoCounters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, _ := chorusOnBattlefield(t, g)
	bear := chorusBearInHand(g, me)
	effectstest.FloatMana(t, g, me, "{G}{G}")
	if err := g.CastSpell(me.ID, bear, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	chorusSettle(t, g)
	if got := effectstest.CountersOn(g, bear, game.CounterPlusOne); got != 0 {
		t.Errorf("%d +1/+1 counters, want 0", got)
	}
}

// CR 601.2h: the announced amount must be paid; a pool one short refuses
// the cast.
func TestChorusAmountMustBePaid(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, _ := chorusOnBattlefield(t, g)
	bear := chorusBearInHand(g, me)
	effectstest.FloatMana(t, g, me, "{G}{G}{C}")
	if err := g.CastSpell(me.ID, bear, game.CastSpellParams{OptionalCosts: chorusTimes(2), Strict: true}); err == nil {
		t.Fatal("paid {2} extra from a pool holding {G}{G}{C}")
	}
}

// Only creature spells, and only its controller's.
func TestChorusGrantsOnlyItsControllersCreatureSpells(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushCatalogPermanent(g, g.Seats[1].ID, "Chorus of the Conclave", chorusTypeLine, chorusOracle, false)
	bear := chorusBearInHand(g, me)
	effectstest.FloatMana(t, g, me, "{G}{G}{C}")
	if err := g.CastSpell(me.ID, bear, game.CastSpellParams{OptionalCosts: chorusTimes(1), Strict: true}); err == nil {
		t.Fatal("an opponent's Chorus gave this player's creature spell the cost")
	}
	effectstest.PushCatalogPermanent(g, me.ID, "Chorus of the Conclave", chorusTypeLine, chorusOracle, false)
	bolt := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: bolt, Name: "Lightning Bolt", TypeLine: "Instant", ManaCost: "{R}",
			OracleID: effectstest.LightningBoltOracle, Owner: me.ID, Controller: me.ID})
	})
	effectstest.FloatMana(t, g, me, "{R}{C}")
	if err := g.CastSpell(me.ID, bolt, game.CastSpellParams{
		Targets:       []game.TargetRef{{Kind: game.TargetPlayer, ID: g.Seats[1].ID}},
		OptionalCosts: chorusTimes(1), Strict: true,
	}); err == nil {
		t.Error("an instant spell was given the cost")
	}
}

// The amount was announced as the spell was cast (CR 601.2b), so the
// counters arrive though Chorus has left the battlefield.
func TestChorusCountersArriveAfterChorusLeaves(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, chorus := chorusOnBattlefield(t, g)
	bear := chorusBearInHand(g, me)
	effectstest.FloatMana(t, g, me, "{G}{G}{C}{C}")
	if err := g.CastSpell(me.ID, bear, game.CastSpellParams{OptionalCosts: chorusTimes(2), Strict: true}); err != nil {
		t.Fatalf("cast paying 2: %v", err)
	}
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneGraveyard, Owner: me.ID}, chorus); err != nil {
		t.Fatalf("move Chorus: %v", err)
	}
	chorusSettle(t, g)
	if got := effectstest.CountersOn(g, bear, game.CounterPlusOne); got != 2 {
		t.Errorf("%d +1/+1 counters, want 2", got)
	}
}
