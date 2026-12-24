package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// An optional land out of a mill is left when the hand is over its limit
// with lands to spare and the drop is used (judged-eb12c1ed-2233-s1), and
// still taken when the hand has room.
func TestGraveyardLandsByHand(t *testing.T) {
	pick := func(on bool, inHand int) string {
		cfg := heuristic.DefaultConfig()
		cfg.GraveyardLandsByHand = on
		stadium := land(cardID(50), 0)
		stadium.Name = "Stadium"
		hand := make([]protocol.CardView, inHand)
		for i := range hand {
			hand[i] = land(cardID(60+i), 0)
		}
		const id = "choice-mill"
		ch := libraryChoice(id, "Six — you may put a land card from among them into your hand", 0, 1, stadium)
		seat := newSeat(0, withGraveyard(stadium), withHand(hand...))
		seat.LandDropsPerTurn, seat.LandsPlayedThisTurn = 1, 1
		v := newView([]protocol.PlayerView{seat, newSeat(1), newSeat(2), newSeat(3)},
			withBattlefield(manaLands(8, 0, 100)...), withTurn(9, 0, "declare_attackers"), withChoice(ch))
		in := input(0, v, choiceMove(t, 0, id, "nothing", ids()), choiceMove(t, 0, id, "Stadium", ids(stadium.InstanceID)))
		return chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in))
	}
	if got := pick(true, 8); got != "nothing" {
		t.Errorf("on, eight in hand: chose %q, want nothing", got)
	}
	if got := pick(false, 8); got != "Stadium" {
		t.Errorf("off, eight in hand: chose %q, want Stadium", got)
	}
	if got := pick(true, 2); got != "Stadium" {
		t.Errorf("guard, two in hand: chose %q, want Stadium", got)
	}
}
