package testsg

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const hitRunOracle = "2554a591-8592-4a9f-a4dc-eb9a7e6dc3eb"

func TestHitMakesThePlayerSacrificeAndDealsDamageEqualToItsManaValue(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	big := effectstest.B31Push(g, opp.ID, "Big", "Creature — Wurm", "", "{4}{G}", 5, 5, "G")
	land := effectstest.B12Permanent(g, opp.ID, "Forest", "Basic Land — Forest")
	life := opp.Life
	effectstest.FloatForTest(g, me, "CBR")
	id := effectstest.HandCardForTest(me, "Hit", "Instant", hitRunOracle)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.SacrificeChoiceFor(g, opp.ID)
	if pick == nil || pick.Chooser != opp.ID {
		t.Fatalf("sacrifice prompt %+v, want one for the target player", pick)
	}
	for _, c := range pick.PickTargetCards {
		if c == land {
			t.Error("a land was offered for an artifact or creature sacrifice")
		}
	}
	effectstest.AnswerSacrifice(t, g, opp.ID, big)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(big) {
		t.Error("the creature was not sacrificed")
	}
	if opp.Life != life-5 {
		t.Errorf("life %d, want %d", opp.Life, life-5)
	}
}

func TestHitWithNothingToSacrificeDealsNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	life := opp.Life
	effectstest.FloatForTest(g, me, "CBR")
	id := effectstest.HandCardForTest(me, "Hit", "Instant", hitRunOracle)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life {
		t.Errorf("life %d, want %d", opp.Life, life)
	}
}

func TestRunGivesEachAttackerOnePowerPerOtherAttacker(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	a := effectstest.PushVanillaCreature(g, me.ID, "A", 2, 2)
	b := effectstest.PushVanillaCreature(g, me.ID, "B", 1, 4)
	c := effectstest.PushVanillaCreature(g, me.ID, "C", 3, 3)
	home := effectstest.PushVanillaCreature(g, me.ID, "Home", 2, 2)
	effectstest.DeclareAttack(t, g, opp.ID, a, b, c)
	effectstest.FloatForTest(g, me, "CCCRG")
	id := effectstest.HandCardForTest(me, "Run", "Instant", hitRunOracle+"#1")
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.EffectivePower(t, g, a); got != 4 {
		t.Errorf("A power %d, want 4", got)
	}
	if got := effectstest.EffectivePower(t, g, b); got != 3 {
		t.Errorf("B power %d, want 3", got)
	}
	if got := effectstest.EffectivePower(t, g, c); got != 5 {
		t.Errorf("C power %d, want 5", got)
	}
	if got := effectstest.EffectivePower(t, g, home); got != 2 {
		t.Errorf("a creature that is not attacking has power %d, want 2", got)
	}
}
