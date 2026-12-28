package testso

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// "Another target" and "one other target" leave the card itself out of what
// is offered, not only out of what the effect does (CR 115.1).

const (
	otherTargetForumFamiliarOracle = "7ea0012b-b90b-43d6-bb5b-e4e92452bea7"
	otherTargetGilGaladOracle      = "c248537f-e28f-47cb-9e47-a6eb05e1af63"
)

func TestAangSwiftSaviorIsNotOfferedToHisOwnAirbend(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	bear := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	aang := effectstest.AangSwiftSaviorCard(me.ID)
	me.Hand.PushTop(aang)
	if err := g.CastSpell(me.ID, aang.InstanceID, game.CastSpellParams{}); err != nil {
		t.Fatalf("CastSpell: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	p := effectstest.LatestPickTarget(g, me.ID)
	if p == nil {
		t.Fatal("no target prompt")
	}
	if effectstest.HasID(p.PickTargetCards, aang.InstanceID) || !effectstest.HasID(p.PickTargetCards, bear) {
		t.Errorf("offered %v, want the Bear and not Aang", p.PickTargetCards)
	}
}

func otherTargetFamiliarTurnedUp(t *testing.T, withBear bool) (*game.Game, *game.Player, uuid.UUID, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	id := effectstest.CastWithAltCost(t, g, "Forum Familiar", "Creature — Cat", otherTargetForumFamiliarOracle, "disguise")
	effectstest.PassPriorityAroundTable(t, g)
	var bear uuid.UUID
	if withBear {
		bear = effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	}
	g.WithWriteLock(func() { me.ManaPool.AddMana(effectstest.ManaTokens("W", "C")...) })
	if err := g.PerformSpecialAction(me.ID, id, game.SpecialActionTurnFaceUp, game.SpecialActionParams{Strict: true}); err != nil {
		t.Fatalf("turn face up: %v", err)
	}
	return g, me, id, bear
}

func TestForumFamiliarIsNotOfferedToItsOwnBounce(t *testing.T) {
	g, me, id, bear := otherTargetFamiliarTurnedUp(t, true)
	if p := effectstest.LatestPickTarget(g, me.ID); p != nil {
		if effectstest.HasID(p.PickTargetCards, id) {
			t.Errorf("offered %v, which includes the Familiar", p.PickTargetCards)
		}
		effectstest.PickCard(t, g, me.ID, bear)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(bear) {
		t.Error("the Bear was not returned")
	}
}

// With no other permanent there is no legal target, so the ability never goes
// on the stack and the Familiar gets no counter (CR 603.3d).
func TestForumFamiliarAloneGetsNoCounter(t *testing.T) {
	g, me, id, _ := otherTargetFamiliarTurnedUp(t, false)
	if p := effectstest.LatestPickTarget(g, me.ID); p != nil {
		t.Fatalf("asked for a target among %v", p.PickTargetCards)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.FindCardAnywhere(t, g, id).Counters[game.CounterPlusOne]; n != 0 {
		t.Errorf("%d +1/+1 counters, want none", n)
	}
}

func TestFallOfGilGaladsCreatureCannotFightItself(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mine := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 5)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 5)
	// The Saga reaches chapter III at this turn's precombat main.
	effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Fall of Gil-galad",
		TypeLine: "Enchantment — Saga", OracleID: otherTargetGilGaladOracle, Owner: me.ID, Controller: me.ID,
		Counters: map[string]int{game.CounterLore: 2}})
	effectstest.AdvanceToPrecombatMainOf(t, g, 0)
	if effectstest.LatestPickTarget(g, me.ID) == nil {
		t.Fatal("no target prompt for chapter III")
	}
	effectstest.PickCard(t, g, me.ID, mine)
	second := effectstest.LatestPickTarget(g, me.ID)
	if second == nil {
		t.Fatal("no prompt for the other creature")
	}
	if err := g.ResolvePickTarget(second.ID, me.ID, game.TargetRef{Kind: game.TargetCard, ID: mine}); err == nil {
		t.Fatal("the creature was accepted as its own opponent")
	}
	effectstest.PickCard(t, g, me.ID, theirs)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.DamageMarkedOn(g, theirs); got != 2 {
		t.Errorf("their Bear has %d damage, want 2", got)
	}
}
