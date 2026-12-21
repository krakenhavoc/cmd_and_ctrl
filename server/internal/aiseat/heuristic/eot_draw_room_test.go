package heuristic_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// pullRoomTable is pullLadderTable with `idle` more cards in hand that
// are not offered (ten-drops the lands do not pay), so the hand is near
// its size when Pull from Tomorrow resolves.
func pullRoomTable(t *testing.T, lands, idle int, others ...protocol.CardView) aiseat.Input {
	t.Helper()
	in := pullLadderTable(t, lands, others...)
	seat := &in.View.Seats[0]
	for i := range idle {
		c := creature(cardID(40+i), 0, fmt.Sprintf("Idle %d", i), 9, 9)
		c.ManaCost = "{15}"
		seat.Hand.Cards = append(seat.Hand.Cards, c)
	}
	seat.Hand.Count = len(seat.Hand.Cards)
	return in
}

// #6770 (Config.EndStepDrawRoom): a draw held for the end step before
// the bot's turn was priced as if its cards met this turn's cleanup, so
// eight cards into a hand of two on ten lands were worth less than a 3/3
// for three and five cards. Drawn in that end step, the cards are in
// hand through the bot's whole next turn, with ten lands to play them:
// the draw is held at its largest X.
func TestEndStepDrawIsPricedThroughTheNextTurn(t *testing.T) {
	bear := creature(cardID(21), 0, "Bear", 3, 3)
	bear.ManaCost = "{1}{R}{R}"
	in := pullRoomTable(t, 10, 1, bear)
	off := heuristic.DefaultConfig()
	off.EndStepDrawRoom = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "Cast Bear" {
		t.Fatalf("without the room the heuristic chose %q: the test shows nothing", got)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Pass priority" || !strings.Contains(d.Reason, "Pull from Tomorrow") {
		t.Errorf("chose %q (%q), want Pull from Tomorrow held at X=8", got, d.Reason)
	}
}

// With a fuller hand the cards past the room still count a quarter: on
// twelve lands and a hand of four, a 5/5 is cast beside the held draw.
func TestEndStepDrawRoomStillDevelopsBesideAFullHand(t *testing.T) {
	beast := creature(cardID(21), 0, "Sporemound", 5, 5)
	beast.ManaCost = "{3}{R}{R}"
	in := pullRoomTable(t, 12, 2, beast)
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Cast Sporemound" {
		t.Errorf("chose %q (%q), want the 5/5 cast beside the held draw", got, d.Reason)
	}
}

// BaselineConfig, the pin's, prices the held draw as before.
func TestEndStepDrawRoomIsOffInBaselineConfig(t *testing.T) {
	if heuristic.BaselineConfig().EndStepDrawRoom || !heuristic.DefaultConfig().EndStepDrawRoom {
		t.Error("EndStepDrawRoom: want on in DefaultConfig and off in BaselineConfig")
	}
}
