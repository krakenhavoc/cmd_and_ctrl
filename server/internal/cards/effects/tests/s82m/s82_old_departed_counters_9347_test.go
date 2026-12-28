package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #9347: "the number of counters on this" as an ability resolves, when the
// permanent left with the ability on the stack: the number it left with
// (CR 608.2h). Each test destroys the source in response.

// departed9347 destroys id with its trigger on the stack, sends the game
// through a restore, and returns it with the trigger resolved.
func departed9347(t *testing.T, g *game.Game, id uuid.UUID) *game.Game {
	t.Helper()
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(id); err != nil {
			t.Fatalf("destroy: %v", err)
		}
	})
	if g.Battlefield.Contains(id) {
		t.Fatal("still on the battlefield")
	}
	g = effectstest.RestoreRoundTrip(t, g, true)
	effectstest.PassPriorityAroundTable(t, g)
	return g
}

func TestDepartedMalignantGrowthStillDrawsAndDamages(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	growth := effectstest.B12Push(g, me.ID, "Malignant Growth", "Enchantment", oldB805Growth, 0, 0)
	effectstest.AddCountersForTest(g, growth, "growth", 2)
	effectstest.Msc18Library(opp, 12)
	effectstest.AdvanceToDrawStepOf(t, g, 1)
	hand, life := opp.Hand.Size(), opp.Life
	g = departed9347(t, g, growth)
	opp = g.Seats[1]
	if opp.Hand.Size() != hand+2 || opp.Life != life-2 {
		t.Errorf("hand %d, life %d, want %d and %d", opp.Hand.Size(), opp.Life, hand+2, life-2)
	}
}

func TestDepartedEnergyVortexStillAsksForThePayment(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	chosen := g.Seats[1]
	vortex := oldB805ChooseOpponent(t, g, chosen.ID)
	effectstest.AddCountersForTest(g, vortex, "vortex", 2)
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	life := chosen.Life
	g = departed9347(t, g, vortex)
	if prompt := effectstest.RemoraUpkeepPrompt(t, g, chosen.ID); prompt.PayCost != "{1}{1}" && prompt.PayCost != "{2}" {
		t.Errorf("cost = %q, want {2}", prompt.PayCost)
	}
	if got := g.Seats[1].Life; got != life {
		t.Errorf("life %d before the answer, want %d", got, life)
	}
}

func TestDepartedSupportMissionStillPutsTwoCounters(t *testing.T) {
	for _, tc := range []struct{ quest, want int }{{5, 2}, {4, 1}} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.AdvanceToMain(t, g)
		mission := effectstest.B12Push(g, me.ID, "Support Mission", "Enchantment", "59a4c4cf-07b4-4009-bbea-7da7b31f09a1", 0, 0)
		effectstest.AddCountersForTest(g, mission, "quest", tc.quest)
		bear := uuid.New()
		me.Hand.PushTop(game.Card{InstanceID: bear, Name: "Plain Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
		if err := g.CastSpell(me.ID, bear, game.CastSpellParams{}); err != nil {
			t.Fatalf("cast: %v", err)
		}
		for i := 0; i < len(g.Seats) && !g.Battlefield.Contains(bear); i++ {
			if err := g.PassPriority(); err != nil {
				t.Fatalf("PassPriority: %v", err)
			}
		}
		g = departed9347(t, g, mission)
		if got := effectstest.CountersOn(g, bear, game.CounterPlusOne); got != tc.want {
			t.Errorf("%d quest counters: %d +1/+1 counters, want %d", tc.quest, got, tc.want)
		}
	}
}

func TestDepartedAnthropologicalMissionStillSparesTheDiscard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	mission := effectstest.B12Push(g, me.ID, "Anthropological Mission", "Enchantment", "535c0280-fdb5-4ff8-8608-c2f98b8a7ffc", 0, 0)
	effectstest.AddCountersForTest(g, mission, "quest", 3)
	effectstest.CastFromHandForTest(t, g, me, "Plain Sorcery", "Sorcery", "", "", game.CastSpellParams{})
	hand := me.Hand.Size()
	g = departed9347(t, g, mission)
	if len(g.PendingChoices) != 0 {
		t.Errorf("asked %+v, want no discard", g.PendingChoices)
	}
	if got := g.Seats[0].Hand.Size(); got != hand+1 {
		t.Errorf("hand %d, want %d", got, hand+1)
	}
}

// Peace in Our Time's second "if" check (CR 603.4) reads the twelve counters
// it left with.
func TestDepartedPeaceInOurTimeStillWins(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[1]
	effectstest.AdvanceTo(t, g, game.StepEnd) // past seat 0's combat, which would ask
	peace := effectstest.B12Push(g, me.ID, "Peace in Our Time", "Enchantment", "b19ce6f2-7778-4779-8173-973eb7ee0b02", 0, 0)
	effectstest.AddCountersForTest(g, peace, "peace", 12)
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	g = departed9347(t, g, peace)
	if g.Outcome == nil || g.Outcome.Winner != me.ID {
		t.Errorf("outcome %+v, want seat 1's win", g.Outcome)
	}
}
