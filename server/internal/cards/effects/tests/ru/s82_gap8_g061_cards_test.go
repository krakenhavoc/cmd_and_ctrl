package testsru

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap8_g061_cards_test.go — S82 GAP8 batch g061 (#6479), seam S8-34.

const (
	g061CloneCrafter = "78d5694e-14ec-4e6b-9519-13ba0ccb853b"
	g061VesuvanMist  = "994342ec-9e03-4b67-aa62-ef67d08b12ce"
)

func TestG061CardsAreRegisteredFull(t *testing.T) {
	g06xRegisteredFull(t, map[string]string{
		g061CloneCrafter: "Clone Crafter",
		g061VesuvanMist:  "Vesuvan Mist",
	})
}

// --- Clone Crafter ---------------------------------------------------------

// The controller chooses the opponent; the duplicate is of a creature card
// of THAT library (the only creature there), has prismatic, and the library
// is untouched.
func TestG061CloneCrafterDuplicatesARandomCreatureOfTheChosenOpponent(t *testing.T) {
	g, me, opp := g06xTable(t)
	third := g.Seats[2]
	g06xLibrary(opp, game.Card{Name: "Opt", TypeLine: "Instant", ManaCost: "{U}"},
		game.Card{Name: "Hill Giant", TypeLine: "Creature — Giant", ManaCost: "{3}{R}", Power: 3, Toughness: 3},
		game.Card{Name: "Mountain", TypeLine: "Basic Land — Mountain"})
	g06xLibrary(third, game.Card{Name: "Grizzly Bears", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2})
	crafter := g06xHand(me, game.Card{Name: "Clone Crafter", TypeLine: "Creature — Human Wizard", ManaCost: "{1}{U}", Power: 1, Toughness: 2, OracleID: g061CloneCrafter})
	g06xCast(t, g, me, crafter, "{U}{U}", game.CastSpellParams{})
	g06xSettle(t, g)
	g06xChoosePlayer(t, g, me.ID, opp.ID)
	g06xSettle(t, g)
	g06xOnePrismatic(t, me.Hand, "Hill Giant")
	if n := len(g06xConjured(me.Hand, "Grizzly Bears")); n != 0 {
		t.Errorf("a card of the other opponent's library was duplicated")
	}
	if opp.Library.Size() != 3 {
		t.Errorf("the opponent's library has %d cards, want 3 (a duplicate moves nothing)", opp.Library.Size())
	}
}

// A library with no creature card conjures nothing.
func TestG061CloneCrafterFindsNoCreature(t *testing.T) {
	g, me, opp := g06xTable(t)
	g06xLibrary(opp, game.Card{Name: "Opt", TypeLine: "Instant", ManaCost: "{U}"})
	crafter := g06xHand(me, game.Card{Name: "Clone Crafter", TypeLine: "Creature — Human Wizard", ManaCost: "{1}{U}", Power: 1, Toughness: 2, OracleID: g061CloneCrafter})
	before := me.Hand.Size()
	g06xCast(t, g, me, crafter, "{U}{U}", game.CastSpellParams{})
	g06xSettle(t, g)
	g06xChoosePlayer(t, g, me.ID, opp.ID)
	g06xSettle(t, g)
	if me.Hand.Size() != before-1 {
		t.Errorf("hand %d, want %d: nothing is conjured", me.Hand.Size(), before-1)
	}
}

// --- Vesuvan Mist ----------------------------------------------------------

// Kicked, it returns the permanent and conjures a prismatic duplicate of the
// returned card; unkicked, it only returns it.
func TestG061VesuvanMistKickedDuplicatesTheReturnedCard(t *testing.T) {
	for _, kicked := range []bool{true, false} {
		g, me, opp := g06xTable(t)
		giant := g06xCreature(g, opp.ID, "Hill Giant", "{3}{R}", 3, 3)
		mist := g06xHand(me, game.Card{Name: "Vesuvan Mist", TypeLine: "Instant", ManaCost: "{1}{U}", OracleID: g061VesuvanMist})
		params := game.CastSpellParams{Targets: effectstest.Pr7bTargets(giant)}
		mana := "{U}{U}"
		if kicked {
			params.OptionalCosts = []int{0}
			mana = "{U}{U}{B}{B}"
		}
		g06xCast(t, g, me, mist, mana, params)
		g06xSettle(t, g)
		if !opp.Hand.Contains(giant) {
			t.Fatalf("kicked %v: the creature was not returned to its owner's hand", kicked)
		}
		n := len(g06xConjured(me.Hand, "Hill Giant"))
		if kicked {
			g06xOnePrismatic(t, me.Hand, "Hill Giant")
		} else if n != 0 {
			t.Errorf("unkicked: %d duplicates, want 0", n)
		}
	}
}
