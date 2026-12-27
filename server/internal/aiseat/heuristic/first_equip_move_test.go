package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// first_equip_move_test.go pins Config.FirstEquipCountsTheMove
// (attach_host.go, #9313): a first equip onto a creature the move rule
// takes the Equipment off again is worth no more than it adds where it
// ends up.

// Seed 25810009, seat 1 (boros-voltron), turn 12, postcombat main:
// Aurelia, recast that turn, already has lifelink, so Shadowspear's grant
// adds more to Selfless Spirit (3.45) than to her (2.70), even after the
// second equip's 0.50. The first equip went on the Spirit for {2} and the
// move rule took it to Aurelia for {2} more.
func TestShadowspearGoesWhereItEndsUp(t *testing.T) {
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withTurn(12, 0, "postcombat_main"),
		withBattlefield(
			creature(cardID(1), 0, "Selfless Spirit", 2, 1, keywords("flying")),
			creature(cardID(2), 0, "Aurelia, the Law Above", 5, 5, keywords("flying", "vigilance", "haste", "lifelink"), commander()),
			creature(cardID(3), 0, "Sram, Senior Edificer", 2, 2),
			grantingEquipment(cardID(4), "Shadowspear", "{2}", "Equipped creature gets +1/+1 and has trample and lifelink."),
			creature(cardID(20), 1, "Grizzly Bears", 2, 2),
			land(cardID(10), 0), land(cardID(11), 0),
		))
	in := input(0, v, passMove(0),
		equipOnto(t, cardID(4), cardID(1), "Spirit"),
		equipOnto(t, cardID(4), cardID(2), "Aurelia"),
		equipOnto(t, cardID(4), cardID(3), "Sram"))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Equip onto Aurelia" {
		t.Errorf("chose %q; the move rule takes Shadowspear on to Aurelia", got)
	}
	off := withConfig(func(c *heuristic.Config) { c.FirstEquipCountsTheMove = false })
	if got := chose(t, in, decide(t, off, in)); got == "Equip onto Aurelia" {
		t.Errorf("switch off: chose %q; the test shows nothing", got)
	}
}

// A host the move rule leaves the Equipment on keeps its gain: with no
// bigger creature to move to, the Spirit still takes Shadowspear over a
// creature it adds less to.
func TestFirstEquipAtRestKeepsItsGain(t *testing.T) {
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withTurn(12, 0, "postcombat_main"),
		withBattlefield(
			creature(cardID(1), 0, "Selfless Spirit", 2, 1, keywords("flying")),
			creature(cardID(3), 0, "Ajani's Pridemate", 2, 2, keywords("lifelink")),
			grantingEquipment(cardID(4), "Shadowspear", "{2}", "Equipped creature gets +1/+1 and has trample and lifelink."),
			creature(cardID(20), 1, "Grizzly Bears", 2, 2),
			land(cardID(10), 0), land(cardID(11), 0),
		))
	in := input(0, v, passMove(0),
		equipOnto(t, cardID(4), cardID(1), "Spirit"),
		equipOnto(t, cardID(4), cardID(3), "Pridemate"))
	on := chose(t, in, decide(t, heuristic.New(), in))
	off := chose(t, in, decide(t, withConfig(func(c *heuristic.Config) { c.FirstEquipCountsTheMove = false }), in))
	if on != off {
		t.Errorf("chose %q on, %q off; nothing moves here", on, off)
	}
}
