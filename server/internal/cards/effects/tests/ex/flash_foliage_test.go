package testsex

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const flashFoliageOracle = "ee79b00d-9b2a-454d-a20c-edb073ef69cf"

func TestFlashFoliageMakesABlockingSaprolingAndDraws(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	atk := g.Seats[g.Turn.ActiveSeat]
	me := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	raider := effectstest.PushVanillaCreature(g, atk.ID, "Raider", 3, 3)
	effectstest.StockLibraryFor(g, me, 5)
	effectstest.DeclareAttack(t, g, me.ID, raider)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	effectstest.FloatForTest(g, me, "CGG")
	id := effectstest.HandCardOf(g, me, "Flash Foliage", "Instant", "{2}{G}", flashFoliageOracle)
	hand := me.Hand.Size()
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: raider}}}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	var sap game.Card
	found := false
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Saproling" && c.Controller == me.ID {
			sap, found = c, true
		}
	}
	if !found {
		t.Fatal("no Saproling token was created")
	}
	if !sap.IsBlockingAttacker(raider) {
		t.Error("the Saproling is not blocking the target creature")
	}
	if got := me.Hand.Size(); got != hand {
		t.Errorf("hand %d, want %d (one cast, one drawn)", got, hand)
	}
}

func TestFlashFoliageIsRefusedBeforeBlockersAndForCreaturesNotAttackingYou(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	atk := g.Seats[g.Turn.ActiveSeat]
	me := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	other := g.Seats[(g.Turn.ActiveSeat+2)%len(g.Seats)]
	raider := effectstest.PushVanillaCreature(g, atk.ID, "Raider", 3, 3)
	effectstest.DeclareAttack(t, g, other.ID, raider)
	effectstest.FloatForTest(g, me, "CGG")
	id := effectstest.HandCardOf(g, me, "Flash Foliage", "Instant", "{2}{G}", flashFoliageOracle)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: raider}}}); err == nil {
		t.Error("cast before blockers were declared")
	}
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: raider}}}); err == nil {
		t.Error("targeted a creature attacking another player")
	}
}
