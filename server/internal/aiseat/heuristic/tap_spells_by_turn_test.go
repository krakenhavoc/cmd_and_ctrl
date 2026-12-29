package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// tap_spells_by_turn_test.go is #9479's Config.TapSpellsByTurn: a tap spell
// keeps the removal price only at an untapped creature that could block, on
// the bot's own turn before blocks, and is priced by what the tap stops
// everywhere else.

func tapByTurnPolicies() (on, off *heuristic.Policy) {
	return heuristic.New(), withConfig(func(c *heuristic.Config) { c.TapSpellsByTurn = false })
}

func TestTapSpellsByTurnIsOnByDefault(t *testing.T) {
	if !heuristic.DefaultConfig().TapSpellsByTurn || heuristic.BaselineConfig().TapSpellsByTurn {
		t.Error("TapSpellsByTurn should be on in DefaultConfig and off in BaselineConfig")
	}
}

// The issue's positions, with a bigger creature already tapped offered beside
// the right one: the removal price takes the tapped one.
func TestATapSpellByTurnPicksWhatTheTapStops(t *testing.T) {
	on, off := tapByTurnPolicies()
	giant := creature(cardID(10), 1, "Hill Giant", 5, 5)
	done := creature(cardID(11), 1, "Tapped Giant", 9, 9, tapped())
	mine := creature(cardID(1), 0, "Bear", 4, 4)
	for _, tc := range []struct {
		name          string
		active        int
		step          string
		board         []protocol.CardView
		targets       []string
		want, wantOff int
	}{
		{"the attacker before attacks", 1, "begin_combat", []protocol.CardView{giant, done}, []string{cardID(11), cardID(10)}, 2, 1},
		{"the same creature already tapped", 1, "begin_combat", []protocol.CardView{done}, []string{cardID(11)}, 0, 1},
		{"the blocker before its own attack", 0, "precombat_main", []protocol.CardView{mine, giant, done}, []string{cardID(11), cardID(10)}, 2, 1},
		{"its own turn, only the tapped one", 0, "precombat_main", []protocol.CardView{mine, done}, []string{cardID(11)}, 0, 1},
	} {
		in := tapSpellInput(t, tc.active, tc.step, 1, duelAt(8), tc.board, tc.targets...)
		if got := decide(t, on, in).Index; got != tc.want {
			t.Errorf("%s: chose move %d, want %d", tc.name, got, tc.want)
		}
		if got := decide(t, off, in).Index; got != tc.wantOff {
			t.Errorf("%s: with the switch off chose move %d, want %d", tc.name, got, tc.wantOff)
		}
	}
}

// On the bot's own turn before blocks, an untapped blocker keeps the removal
// price: the earlier version's lower price held these cards there and lost.
func TestATapSpellByTurnKeepsTheRemovalPriceBeforeItsAttack(t *testing.T) {
	on, off := tapByTurnPolicies()
	in := tapSpellInput(t, 0, "precombat_main", 1, duelAt(8), []protocol.CardView{creature(cardID(1), 0, "Bear", 4, 4), creature(cardID(10), 1, "Hill Giant", 5, 5)}, cardID(10))
	if a, b := moveValue(t, on, in, 1), moveValue(t, off, in, 1); a != b {
		t.Errorf("the tap is worth %.2f, want the removal price %.2f", a, b)
	}
	// After combat the same tap stops nothing.
	in = tapSpellInput(t, 0, "postcombat_main", 1, duelAt(8), []protocol.CardView{creature(cardID(1), 0, "Bear", 4, 4), creature(cardID(10), 1, "Hill Giant", 5, 5)}, cardID(10))
	if v := moveValue(t, on, in, 1); v > 0.01 {
		t.Errorf("after combat the tap is worth %.2f, want nothing", v)
	}
}

// On another player's turn the tap counts the bot's life.
func TestATapSpellByTurnCountsTheBotsLife(t *testing.T) {
	on, off := tapByTurnPolicies()
	giant := creature(cardID(10), 1, "Hill Giant", 5, 5)
	at := func(p *heuristic.Policy, life int) float64 {
		return moveValue(t, p, tapSpellInput(t, 1, "begin_combat", 0, duelAt(life), []protocol.CardView{giant}, cardID(10)), 1)
	}
	if low, high := at(on, 8), at(on, 40); low <= high+1 {
		t.Errorf("the tap is worth %.2f at 8 life and %.2f at 40; want well more at 8", low, high)
	}
	if low, high := at(off, 8), at(off, 40); low != high {
		t.Errorf("with the switch off it is worth %.2f at 8 life and %.2f at 40; want the same", low, high)
	}
}
