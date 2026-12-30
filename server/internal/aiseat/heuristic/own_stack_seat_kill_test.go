package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// own_stack_seat_kill_test.go is #10290 (own_stack_seat_kill.go).

func TestBurnSkipsASeatItsOwnBoltOnTheStackKills(t *testing.T) {
	build := func(life int) (protocol.GameView, string) {
		bolt := stackSpell(cardID(10), 0, "Lightning Bolt", &protocol.PurposeView{
			Targets: &[]protocol.TargetPurposeView{{Slot: 0, Damage: 3}}, Answers: &[]string{"remove"}})
		item := protocol.StackItemView{
			ID: "item-bolt", Kind: "spell", Controller: seatID(0).String(), Owner: seatID(0).String(),
			SourceCardID: bolt.InstanceID, Targets: []protocol.TargetRefView{{Kind: "player", ID: seatID(1).String()}},
		}
		wanderer := creature(cardID(2), 2, "The Eternal Wanderer", 0, 0, func(c *protocol.CardView) {
			c.TypeLine = "Legendary Planeswalker"
			c.ManaCost = "{4}{W}{W}"
			c.Counters = map[string]int{"loyalty": 4}
		})
		v := newView([]protocol.PlayerView{
			newSeat(0, withLife(19), withHand(burnSpell(cardID(21), "Incinerate", "{1}{R}", 3))),
			newSeat(1, withLife(life), withHandCount(3)),
			newSeat(2, withLife(24), withHandCount(3)),
		},
			withBattlefield(append([]protocol.CardView{wanderer}, mountains(2, 100)...)...),
			withTurn(8, 0, "precombat_main"),
			withStack(bolt), withStackItems(item))
		return v, wanderer.InstanceID
	}
	v, wanderer := build(3)
	in := input(0, v, passMove(0),
		castMove(t, 0, cardID(21), "Incinerate the seat", playerTarget(1)),
		castMove(t, 0, cardID(21), "Incinerate the Wanderer", cardTarget(wanderer)))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == "Incinerate the seat" {
		t.Errorf("seat on 3 with the bot's Bolt (3) at it: chose %q, want anything but burn at the seat the Bolt kills", got)
	}
	if got := chose(t, in, decide(t, noStackDoom(), in)); got != "Incinerate the seat" {
		t.Errorf("with PriceStackDoom off the heuristic chose %q; the test no longer shows the difference", got)
	}
	// On 6 the Bolt leaves 3 and doesn't kill the seat alone, so the
	// switch changes nothing there.
	v, wanderer = build(6)
	in = input(0, v, passMove(0),
		castMove(t, 0, cardID(21), "Incinerate the seat", playerTarget(1)),
		castMove(t, 0, cardID(21), "Incinerate the Wanderer", cardTarget(wanderer)))
	if got, off := chose(t, in, decide(t, heuristic.New(), in)), chose(t, in, decide(t, noStackDoom(), in)); got != off {
		t.Errorf("seat on 6 with the Bolt (3) at it: chose %q, and %q with PriceStackDoom off; want the same", got, off)
	}
}
