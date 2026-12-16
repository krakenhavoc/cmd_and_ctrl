package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// wipe_reserve_test.go pins Config.KeepWipeReserve (#6658): a wipe is
// kept for a board worth wiping while the opponents still hold cards.

// wipeWindow is the bot's own main phase, four seats, Day of Judgment in
// hand with four Plains up. Each opponent has `per` 2/2s and holds `hand`
// cards; the bot has no creature.
func wipeWindow(t *testing.T, per, hand int) (on, off string) {
	t.Helper()
	wipe := sorcery(cardID(1), 0, "Day of Judgment", "{2}{W}{W}", nil)
	wipe.Purpose = &protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "creatures", How: "destroy"}}
	var bf []protocol.CardView
	for i := 0; i < 4; i++ {
		bf = append(bf, manaLand(cardID(20+i), 0, "Plains", "Basic Land — Plains", "{W}"))
	}
	n := 0
	for seat := 1; seat <= 3; seat++ {
		for i := 0; i < per; i++ {
			bf = append(bf, creature(cardID(40+n), seat, "Bear", 2, 2))
			n++
		}
	}
	v := newView([]protocol.PlayerView{
		newSeat(0, withHand(wipe)), newSeat(1, withHandCount(hand)), newSeat(2, withHandCount(hand)), newSeat(3, withHandCount(hand)),
	}, withBattlefield(bf...), withTurn(4, 0, "precombat_main"))
	in := input(0, v, passMove(0), castMove(t, 0, wipe.InstanceID, "Cast Day of Judgment"))
	cfg := heuristic.DefaultConfig()
	cfg.KeepWipeReserve = 0
	return chose(t, in, decide(t, heuristic.New(), in)), chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in))
}

// One Bear against full hands: the wipe waits (the knob off casts it).
func TestAWipeWaitsForABoardWorthWiping(t *testing.T) {
	on, off := wipeWindow(t, 1, 6)
	if on != "Pass priority" {
		t.Errorf("one Bear a seat, full hands: chose %q, want the wipe kept", on)
	}
	if off != "Cast Day of Judgment" {
		t.Errorf("knob off chose %q; the test no longer shows the difference", off)
	}
}

// Three Bears a seat: the wipe is worth casting now, reserve or not.
func TestAWipeIsCastIntoABigBoard(t *testing.T) {
	if on, _ := wipeWindow(t, 3, 6); on != "Cast Day of Judgment" {
		t.Errorf("three Bears a seat: chose %q, want the wipe", on)
	}
}

// One Bear a seat but empty hands: nothing more is coming, so the reserve
// is gone and the wipe is priced by what it removes.
func TestTheWipeReserveFallsWithTheOpponentsHands(t *testing.T) {
	if on, _ := wipeWindow(t, 1, 0); on != "Cast Day of Judgment" {
		t.Errorf("empty hands: chose %q, want the wipe", on)
	}
}
