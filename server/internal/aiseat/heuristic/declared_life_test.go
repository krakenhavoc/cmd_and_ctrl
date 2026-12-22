package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// declared_life_test.go is #7117's Config.DeclaredRowsPayLife
// (declared_life.go).

const staffDraw = "Staff of Compleation: {T}, Pay 4 life: Draw a card."

func lifeProxyStack() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.DeclaredRowsPayLife = false })
}

// staffTable is the bot's main phase at `life` with Staff of Compleation,
// against the given creatures of one opponent.
func staffTable(t *testing.T, life int, theirs ...protocol.CardView) aiseat.Input {
	t.Helper()
	staff := protocol.CardView{
		InstanceID: cardID(1), Name: "Staff of Compleation", TypeLine: "Artifact", ManaCost: "{3}",
		Owner: seatID(0).String(), Controller: seatID(0).String(), KnownByYou: true,
		ActivatedAbilities: []protocol.ActivatedAbilityView{{
			Index: 0, Label: "{T}, Pay 4 life: Draw a card.", LifeCost: 4, TapCost: true,
			Purpose: &protocol.PurposeView{Answers: &[]string{"value"}, Draws: 1},
		}},
	}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(life)), newSeat(1), newSeat(2)},
		withBattlefield(append(theirs, staff)...), withTurn(9, 0, "postcombat_main"))
	return input(0, v, passMove(0), activateMove(t, 0, cardID(1), staffDraw, payLife(4)))
}

// 54508 A, T9: at 24 life facing about 37 power the bot paid 4 for a
// card, and died with 8 points too few.
func TestDeclaredDrawIsNotPaidForUnderALethalBoard(t *testing.T) {
	in := staffTable(t, 24,
		creature(cardID(10), 1, "Artisan of Kozilek", 10, 9), creature(cardID(11), 1, "Tarmogoyf", 7, 8),
		creature(cardID(12), 1, "Tarmogoyf", 7, 8), creature(cardID(13), 1, "Hellkite", 7, 7, keywords("flying")))
	if got := chose(t, in, decide(t, lifeProxyStack(), in)); got != staffDraw {
		t.Fatalf("with DeclaredRowsPayLife off chose %q; the test no longer shows the difference", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("chose %q, want to keep the life", got)
	}
}

func TestDeclaredDrawIsPaidForOnAnEmptyBoard(t *testing.T) {
	in := staffTable(t, 37)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != staffDraw {
		t.Errorf("chose %q, want the card at 37 life with nothing attacking", got)
	}
	on, off := rankValue(t, heuristic.New(), in, staffDraw), rankValue(t, lifeProxyStack(), in, staffDraw)
	if on >= off {
		t.Errorf("priced %.2f with the switch on and %.2f off, want the life to be a cost", on, off)
	}
}
