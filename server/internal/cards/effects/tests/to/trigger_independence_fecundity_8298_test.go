package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_fecundity_8298_test.go — #8298, ADR 0018's
// fifty-sixth amendment: Fecundity's "that creature's controller may draw
// a card" is a Do of TheLeaverControllerDraws, and a "may" another player
// decides is described by its "yes", its chooser read off the item it was
// stamped on. A wipe over Fecundity beside drains goes on with no prompt
// when one player decides every draw; two players' draws still ask.

func TestFecundityDeclaresAFootprint(t *testing.T) {
	rows := game.CatalogTriggers(effectstest.G2FecundityOracle)
	if len(rows) != 1 || len(rows[0].Footprint) != 1 || rows[0].Footprint[0].Kind != game.FootprintLeaverControllerDraws || rows[0].Footprint[0].N != 1 {
		t.Errorf("Fecundity: %d rows (first footprint %v), want one row where the dead creature's controller draws 1", len(rows), firstFootprint(rows))
	}
}

func handSize(g *game.Game, p *game.Player) int {
	n := 0
	g.WithWriteLock(func() { n = len(p.Hand.Cards) })
	return n
}

// The issue's board, with Blood Artist for the drains: every creature that
// dies is mine, so I decide each of Fecundity's draws, and each one only
// has me draw a card. In any order I make the same decisions, the first
// blind; the drains read no card.
func TestAWipeOverFecundityAndBloodArtistDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushPermanentForTest(g, me.ID, "Fecundity", effectstest.G2FecundityOracle, "Enchantment")
	effectstest.PushCatalogPermanent(g, me.ID, "Blood Artist", "Creature — Vampire", bloodArtistOracle, false)
	effectstest.PushVanillaCreature(g, me.ID, "Bear A", 2, 2)
	effectstest.PushVanillaCreature(g, me.ID, "Bear B", 2, 2)
	effectstest.ToMain(t, g)
	effectstest.CastCatalogSpell(t, g, "Wrath of God", "Sorcery", effectstest.WrathOfGodOracle, nil)
	life, oppLife, hand := me.Life, opp.Life, handSize(g, me)

	if ch := t8298Settle(t, g); ch != nil {
		t.Fatalf("a wipe over Fecundity beside Blood Artist asked: %q", ch.TriggerOrderWhy)
	}
	if me.Life != life+3 || opp.Life != oppLife-3 {
		t.Errorf("life %d → %d and %d → %d, want +3 and -3", life, me.Life, oppLife, opp.Life)
	}
	if got := handSize(g, me); got != hand+3 {
		t.Errorf("hand %d → %d, want three of Fecundity's draws", hand, got)
	}
}

// One of the dead creatures is an opponent's: they decide that draw and I
// decide mine. Each of us draws a hidden card, and a draw before the other
// player's decision is one more thing they may know, so it asks.
func TestAWipeOverFecundityWithTwoPlayersCreaturesAsks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushPermanentForTest(g, me.ID, "Fecundity", effectstest.G2FecundityOracle, "Enchantment")
	effectstest.PushCatalogPermanent(g, me.ID, "Blood Artist", "Creature — Vampire", bloodArtistOracle, false)
	effectstest.PushVanillaCreature(g, opp.ID, "Bear B", 2, 2)
	effectstest.ToMain(t, g)
	effectstest.CastCatalogSpell(t, g, "Wrath of God", "Sorcery", effectstest.WrathOfGodOracle, nil)
	oppHand := handSize(g, opp)

	ch := t8298Settle(t, g)
	if ch == nil {
		t.Fatal("Fecundity's draws for two players didn't ask")
	}
	if ch.TriggerOrderWhy == "" {
		t.Error("the prompt gives no reason")
	}
	if got := handSize(g, opp); got != oppHand+1 {
		t.Errorf("the opponent's hand %d → %d, want their Bear's draw", oppHand, got)
	}
}
