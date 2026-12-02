package testsbr

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const brainPryOracle = "94dc9937-91e3-4c38-a544-c1cdb6989222"

func TestBrainPryDrawsACardWhenTheNamedCardIsNotInHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	opp.Hand.Cards = nil
	opt := effectstest.HandCard(opp, "Opt", "Instant")
	effectstest.AdvanceToMain(t, g)
	effectstest.B06AddMana(me, "B", "C")
	effectstest.CastCatalogSpell(t, g, "Brain Pry", "Sorcery", brainPryOracle, []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}})
	handAfterCast := me.Hand.Size()
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.ActNameFor(t, g, me.ID, "Counterspell")
	effectstest.PassPriorityAroundTable(t, g)
	if !opp.Hand.Contains(opt) {
		t.Error("a card was discarded although none had the named name")
	}
	if got := me.Hand.Size(); got != handAfterCast+1 {
		t.Errorf("hand %d, want %d: the caster draws when the player can't discard", got, handAfterCast+1)
	}
}

func TestBrainPryDoesNotDrawWhenTheDiscardHappens(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	opp.Hand.Cards = nil
	opt := effectstest.HandCard(opp, "Opt", "Instant")
	effectstest.AdvanceToMain(t, g)
	effectstest.B06AddMana(me, "B", "C")
	effectstest.CastCatalogSpell(t, g, "Brain Pry", "Sorcery", brainPryOracle, []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}})
	handAfterCast := me.Hand.Size()
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.ActNameFor(t, g, me.ID, "Opt")
	effectstest.PassPriorityAroundTable(t, g)
	if !opp.Graveyard.Contains(opt) {
		t.Error("the named card was not discarded")
	}
	if got := me.Hand.Size(); got != handAfterCast {
		t.Errorf("hand %d, want %d: no draw when the discard happens", got, handAfterCast)
	}
}

// A land card is not a legal "nonland card name" match: nothing is discarded and
// the caster draws.
func TestBrainPryNamingALandDiscardsNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	opp.Hand.Cards = nil
	land := effectstest.HandCard(opp, "Island", "Basic Land — Island")
	effectstest.AdvanceToMain(t, g)
	effectstest.B06AddMana(me, "B", "C")
	effectstest.CastCatalogSpell(t, g, "Brain Pry", "Sorcery", brainPryOracle, []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.ActNameFor(t, g, me.ID, "Island")
	effectstest.PassPriorityAroundTable(t, g)
	if !opp.Hand.Contains(land) {
		t.Error("a land was discarded")
	}
}

// Only one card is discarded, even with two copies in hand.
func TestBrainPryDiscardsExactlyOneCopy(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	opp.Hand.Cards = nil
	one := effectstest.HandCard(opp, "Counterspell", "Instant")
	two := effectstest.HandCard(opp, "Counterspell", "Instant")
	other := effectstest.HandCard(opp, "Opt", "Instant")
	effectstest.AdvanceToMain(t, g)
	effectstest.B06AddMana(me, "B", "C")
	effectstest.CastCatalogSpell(t, g, "Brain Pry", "Sorcery", brainPryOracle, []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.ActNameFor(t, g, me.ID, "Counterspell")
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Graveyard.Contains(one) == opp.Graveyard.Contains(two) {
		t.Errorf("want exactly one Counterspell discarded (first %v, second %v)", opp.Graveyard.Contains(one), opp.Graveyard.Contains(two))
	}
	if !opp.Hand.Contains(other) {
		t.Error("a card with another name was discarded")
	}
}
