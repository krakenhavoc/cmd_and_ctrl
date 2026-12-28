package heuristic_test

import (
	"strconv"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// crack_back_equips_test.go pins Config.CrackBackEquips (crack_back_equips.go,
// #9811, look18 in the #8362 look-ahead series).

// looseGear is seat's Equipment giving "+power/+0", with an equip row of
// cost, attached to host ("" for none).
func looseGear(id string, seat, power int, cost, host string) protocol.CardView {
	e := land(id, seat)
	e.Name, e.TypeLine, e.ManaAbilities = "Warhammer", "Artifact — Equipment", nil
	e.AbilityRows = []protocol.AbilityRowView{{Kind: "static", Label: "Equipped creature gets +" + strconv.Itoa(power) + "/+0."}}
	e.ActivatedAbilities = []protocol.ActivatedAbilityView{{Label: "Equip " + cost, ManaCost: cost, Equip: true}}
	if host != "" {
		e.AttachedTo = &protocol.TargetRefView{Kind: "card", ID: host}
	}
	return e
}

// equipBoard is the bot on 12 with one Bear, seat 1 open with six lands,
// and seat 2 with a tapped 4/4 beside a +8/+0 Equipment (a Colossus Hammer) (equip {3})
// attached to host ("" for none) and `lands` lands. The 4/4 alone is not
// lethal at 12; equipped it is, unless the Bear stays home to block it.
func equipBoard(t *testing.T, lands int, host string) aiseat.Input {
	cards := []protocol.CardView{
		creature(cardID(1), 0, "Bear", 2, 2),
		creature(cardID(900), 2, "Ogre", 4, 4, tapped()),
		looseGear(cardID(800), 2, 8, "{3}", host),
	}
	cards = append(cards, manaLands(lands, 2, 200)...)
	cards = append(cards, manaLands(6, 1, 400)...)
	v := newView([]protocol.PlayerView{newSeat(0, withLife(12)), newSeat(1), newSeat(2)},
		withBattlefield(cards...), withTurn(21, 0, "declare_attackers"))
	return input(0, v, passMove(0), attackMove(t, 0, cardID(1), 1))
}

// The Ogre equipped is 12, lethal at 12: the Bear, the one blocker, stays
// home. Read at 4 power it left.
func TestBlockerStaysHomeAgainstLooseEquipment(t *testing.T) {
	in := equipBoard(t, 6, "")
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); !strings.Contains(got, "Pass") {
		t.Fatalf("decided %q (%s); seat 2 equips the +8/+0 onto its 4/4, so the Bear stays home", got, d.Reason)
	}
	off := decideWith(t, in, func(c *heuristic.Config) { c.CrackBackEquips = false })
	if got := chose(t, in, off); !strings.Contains(got, "Attack") {
		t.Fatalf("switch off: decided %q (%s); want the old attack", got, off.Reason)
	}
}

// Two lands don't pay the equip {3}: the Ogre stays a 4/4 and the Bear
// attacks.
func TestLooseEquipmentNeedsItsEquipCost(t *testing.T) {
	in := equipBoard(t, 2, "")
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); !strings.Contains(got, "Attack") {
		t.Fatalf("decided %q (%s); two lands pay no equip {3}, so the Bear attacks", got, d.Reason)
	}
}

// An Equipment already on a creature the crack-back counts is in that
// creature's power: it is not counted twice.
func TestEquipmentOnAnAttackerIsNotCountedTwice(t *testing.T) {
	in := equipBoard(t, 6, cardID(900))
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); !strings.Contains(got, "Attack") {
		t.Fatalf("decided %q (%s); the Equipment is on the 4/4 already, so the Bear attacks", got, d.Reason)
	}
}
