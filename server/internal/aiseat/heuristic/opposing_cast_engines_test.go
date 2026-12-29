package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// opposing_cast_engines_test.go covers Config.PriceOpposingCastEngines
// (#10033): an opposing "whenever you cast" row, and a trigger doubler
// that makes it fire twice, are priced as removal targets with what they
// yield their controller.

func noOpposingCastEngines() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.PriceOpposingCastEngines = false
	return heuristic.NewWithConfig(c)
}

// izzetBoard is judged132's seed 13210404, round 6, seq 1142, as
// heuristic1 had it: Veyran, Voice of Duality (its commander, whose
// instant and sorcery cast triggers trigger twice), Third Path Iconoclast
// (a 1/1 Soldier for each noncreature spell) and the vanilla 3/3
// Elephant Generous Gift had just given it.
func izzetBoard(withIconoclast bool) []protocol.CardView {
	veyran := creature(cardID(41), 1, "Veyran, Voice of Duality", 2, 2)
	veyran.ManaCost = "{1}{U}{R}"
	veyran.TypeLine = "Legendary Creature — Efreet Wizard"
	veyran.IsCommander = true
	veyran.Purpose = &protocol.PurposeView{InstantSorceryExtraTriggers: 1}
	veyran.AbilityRows = []protocol.AbilityRowView{
		{Kind: "triggered", Label: "Gets +1/+1 until end of turn"},
		{Kind: "static", Label: "Abilities of your permanents that trigger when you cast or copy an instant or sorcery spell trigger an additional time."},
	}
	elephant := creature(cardID(42), 1, "Elephant", 3, 3)
	elephant.IsToken = true
	elephant.TypeLine = "Token Creature — Elephant"
	elephant.ManaCost = ""
	out := []protocol.CardView{veyran, elephant}
	if withIconoclast {
		icon := creature(cardID(43), 1, "Third Path Iconoclast", 2, 1)
		icon.ManaCost = "{U}{R}"
		icon.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "A 1/1 Soldier artifact creature",
			Purpose: &protocol.PurposeView{Tokens: 1, CreatureTokens: 1, CreatureTokenPower: 1, CreatureTokenToughness: 1,
				Fires: "you_cast", CastSpells: "noncreature"}}}
		out = append(out, icon)
	}
	return out
}

// The removal goes at the spell engine, Iconoclast or the Veyran that
// doubles it, not at the vanilla token. Off, the token is the biggest
// body and takes it, as it did in the game.
func TestRemovalCountsAnOpposingCastEngine(t *testing.T) {
	in := vindicateWindow(t, nil, nil, izzetBoard(true)...)
	got := chose(t, in, decide(t, heuristic.New(), in))
	if got != "Cast Vindicate targeting Third Path Iconoclast" && got != "Cast Vindicate targeting Veyran, Voice of Duality" {
		t.Errorf("chose %q, want Third Path Iconoclast or Veyran", got)
	}
	if got := chose(t, in, decide(t, noOpposingCastEngines(), in)); got != "Cast Vindicate targeting Elephant" {
		t.Errorf("with PriceOpposingCastEngines off it chose %q; the test no longer shows the difference", got)
	}
}

// A doubler with nothing to double is its body: without Iconoclast the
// switch changes no pick.
func TestDoublerWithoutCastEnginesIsItsBody(t *testing.T) {
	in := vindicateWindow(t, nil, nil, izzetBoard(false)...)
	on := chose(t, in, decide(t, heuristic.New(), in))
	off := chose(t, in, decide(t, noOpposingCastEngines(), in))
	if on != off {
		t.Errorf("chose %q with the switch and %q without; Veyran doubles nothing here", on, off)
	}
}

// The bot's own cast engine is no removal target.
func TestOpposingCastEngineIsNotOurOwn(t *testing.T) {
	board := izzetBoard(true)
	for i := range board {
		if board[i].Name != "Elephant" {
			board[i].Controller, board[i].Owner = seatID(0).String(), seatID(0).String()
		}
	}
	in := vindicateWindow(t, nil, nil, board...)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Vindicate targeting Elephant" {
		t.Errorf("chose %q, want the opponent's Elephant", got)
	}
}
