package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_body_and_mind_8379_test.go — #8379, ADR 0018's
// forty-fourth amendment: Sword of Body and Mind's "that player mills ten
// cards" declares its footprint (game.FootprintDamagedPlayerMills), so
// the Sword beside Ohran Frostfang's draw doesn't ask for an order. Two
// mills of the damaged player's library still ask.

const t8379BodyAndMindOracle = "fac42229-4f5f-4d04-85dd-5031d4e435aa"

func TestSwordOfBodyAndMindDeclaresAFootprint(t *testing.T) {
	rows := game.CatalogTriggers(t8379BodyAndMindOracle)
	want := []game.FootprintKind{game.FootprintCreateToken, game.FootprintDamagedPlayerMills}
	if len(rows) != 1 || len(rows[0].Footprint) != len(want) {
		t.Fatalf("Sword of Body and Mind: %d rows (first footprint %v), want one row with %v", len(rows), firstFootprint(rows), want)
	}
	for i, k := range want {
		if rows[0].Footprint[i].Kind != k {
			t.Errorf("step %d is %q, want %q", i, rows[0].Footprint[i].Kind, k)
		}
	}
	if rows[0].Footprint[1].N != 10 {
		t.Errorf("the mill is %d cards, want 10", rows[0].Footprint[1].N)
	}
}

// The Wolf, the damaged player's mill and Ohran's draw are the same in
// every order.
func TestBodyAndMindBesideOhranFrostfangDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	t8346Connect(t, g, "Sword of Body and Mind", t8379BodyAndMindOracle)
	myHand, oppLibrary := len(me.Hand.Cards), len(opp.Library.Cards)
	if ch := t8346Settle(t, g, game.TargetRef{}); ch != nil {
		t.Fatalf("Body and Mind beside Ohran Frostfang asked: %q", ch.TriggerOrderWhy)
	}
	if got := len(opp.Library.Cards); got != oppLibrary-10 {
		t.Errorf("the damaged player's library %d → %d, want ten milled", oppLibrary, got)
	}
	if got := len(me.Hand.Cards); got != myHand+1 {
		t.Errorf("my hand %d → %d, want Ohran's draw", myHand, got)
	}
	wolves := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me.ID && c.IsToken() && c.HasSubtype("Wolf") {
			wolves++
		}
	}
	if wolves != 1 {
		t.Errorf("%d Wolves, want 1", wolves)
	}
}

// Body and Mind beside Feast and Famine: the mill and the discard both
// touch the damaged player's cards beyond a draw, so it asks.
func TestBodyAndMindBesideFeastAndFamineAsks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	knight := effectstest.PushVanillaCreature(g, me.ID, "Knight", 2, 2)
	effectstest.NcdAttach(t, g, effectstest.SeedEquipment(g, me.ID, "Sword of Body and Mind", t8379BodyAndMindOracle), knight)
	effectstest.NcdAttach(t, g, effectstest.SeedEquipment(g, me.ID, t8346FeastAndFamineName, trig60FeastAndFamineOracle), knight)
	effectstest.DeclareAttack(t, g, opp.ID, knight)
	if ch := t8346Settle(t, g, game.TargetRef{}); ch == nil {
		t.Fatal("Body and Mind beside Feast and Famine didn't ask")
	}
}
