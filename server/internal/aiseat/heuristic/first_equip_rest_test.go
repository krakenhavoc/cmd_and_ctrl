package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// first_equip_rest_test.go — #7864: a first equip goes on a host the
// #2449 move rule leaves the Equipment on, so the bot does not equip one
// creature and pay the equip again in the next window to move it.

func withoutFirstEquipAtRest() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.FirstEquipAtRest = false
	return heuristic.NewWithConfig(c)
}

func protectedFrom(colors ...string) cardOpt {
	return func(c *protocol.CardView) {
		for _, q := range colors {
			c.Protection = append(c.Protection, protocol.ProtectionView{Kind: "color", Value: q, Printed: q})
		}
	}
}

// Seed 7862000, seat 2 (boros-voltron), turn 6, postcombat main: Sword of
// Fire and Ice went on Inspiring Overseer, a 2/1, over Aurelia, who already
// had Sword of Feast and Famine's protection, and was moved onto Aurelia
// for {2} more in the next window.
func TestSwordOfFireAndIceGoesWhereItStays(t *testing.T) {
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withTurn(6, 0, "postcombat_main"),
		withBattlefield(
			creature(cardID(1), 0, "Inspiring Overseer", 2, 1, keywords("flying"), sick()),
			creature(cardID(2), 0, "Aurelia, the Law Above", 6, 6, keywords("flying", "vigilance", "haste"), commander(), protectedFrom("black", "green")),
			creature(cardID(3), 0, "Danitha Capashen, Paragon", 2, 2, keywords("first strike", "vigilance", "lifelink")),
			grantingEquipment(cardID(4), "Sword of Fire and Ice", "{2}", "Equipped creature gets +2/+2 and has protection from red and from blue."),
			creature(cardID(20), 1, "Grizzly Bears", 2, 2),
			land(cardID(10), 0),
		))
	in := input(0, v, passMove(0),
		equipOnto(t, cardID(4), cardID(1), "Overseer"),
		equipOnto(t, cardID(4), cardID(2), "Aurelia"),
		equipOnto(t, cardID(4), cardID(3), "Danitha"))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Equip onto Aurelia" {
		t.Errorf("the bot chose %q: the move rule takes the Sword off the Overseer onto Aurelia in the next window (#7864)", got)
	}
	if got := chose(t, in, decide(t, withoutFirstEquipAtRest(), in)); got != "Equip onto Overseer" {
		t.Errorf("with FirstEquipAtRest off the bot chose %q, want the window's Overseer", got)
	}
}

// Seed 7863004, seat 3 (mono-white-weenie), turn 8: Sword of Feast and
// Famine on a 4/4 Monk, then moved onto Loyal Warhound, 8/6, for {2} more.
func TestSwordOfFeastAndFamineGoesWhereItStays(t *testing.T) {
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(
			creature(cardID(1), 0, "Monk", 4, 4, keywords("prowess")),
			creature(cardID(2), 0, "Loyal Warhound", 8, 6, keywords("vigilance")),
			grantingEquipment(cardID(4), "Sword of Feast and Famine", "{2}", "Equipped creature gets +2/+2 and has protection from black and from green."),
			creature(cardID(20), 1, "Grizzly Bears", 2, 2),
			land(cardID(10), 0),
		))
	in := input(0, v, passMove(0),
		equipOnto(t, cardID(4), cardID(1), "Monk"),
		equipOnto(t, cardID(4), cardID(2), "Warhound"))
	on := chose(t, in, decide(t, heuristic.New(), in))
	off := chose(t, in, decide(t, withoutFirstEquipAtRest(), in))
	if on != "Equip onto Warhound" {
		t.Errorf("the bot chose %q: the move rule takes the Sword off the Monk onto the Warhound (#7864)", on)
	}
	t.Logf("with FirstEquipAtRest off the bot chose %q", off)
}

// Seed 7863004, seat 2 (otc-quick-draw), turn 8: Sword of the Animist's
// +1/+1 tied on a Shark 4/4 and a Dragon Elemental 7/7; the first listed
// took it and the move rule moved it to the Dragon for {2} more.
func TestATiedFirstEquipGoesWhereItStays(t *testing.T) {
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(
			creature(cardID(1), 0, "Shark", 4, 4, keywords("flying")),
			creature(cardID(2), 0, "Dragon Elemental", 7, 7, keywords("flying", "prowess")),
			grantingEquipment(cardID(4), "Sword of the Animist", "{2}", "Equipped creature gets +1/+1."),
			creature(cardID(20), 1, "Grizzly Bears", 2, 2),
			land(cardID(10), 0),
		))
	in := input(0, v, passMove(0),
		equipOnto(t, cardID(4), cardID(1), "Shark"),
		equipOnto(t, cardID(4), cardID(2), "Dragon"))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Equip onto Dragon" {
		t.Errorf("the bot chose %q: the move rule takes the Sword off the Shark onto the Dragon (#7864)", got)
	}
	if got := chose(t, in, decide(t, withoutFirstEquipAtRest(), in)); got != "Equip onto Shark" {
		t.Errorf("with FirstEquipAtRest off the bot chose %q, want the first listed", got)
	}
}

// The control: the host it stays on keeps the flat price, so whether to
// equip at all is unchanged.
func TestTheRestHostKeepsTheFlatEquipPrice(t *testing.T) {
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(
			creature(cardID(1), 0, "Shark", 4, 4, keywords("flying")),
			creature(cardID(2), 0, "Dragon Elemental", 7, 7, keywords("flying", "prowess")),
			grantingEquipment(cardID(4), "Sword of the Animist", "{2}", "Equipped creature gets +1/+1."),
			land(cardID(10), 0),
		))
	moves := []legal.Move{passMove(0), equipOnto(t, cardID(4), cardID(1), "Shark"), equipOnto(t, cardID(4), cardID(2), "Dragon")}
	on := valueOf(t, heuristic.New(), v, 2, moves...)
	off := valueOf(t, withoutFirstEquipAtRest(), v, 1, moves...)
	if on != off {
		t.Errorf("the rest host is priced %.4f, the best host without the switch %.4f", on, off)
	}
}
