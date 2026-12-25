package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// enter_destroy_permanent_test.go pins #8050: an enters trigger that
// destroys any target permanent (Spine of Ish Sah) declares every permanent
// type on EntersDestroys, and Config.PriceEnterDestroys prices it by the best
// opposing pick. In data80's seed 8080205, turn 10, blc-family-matters held
// Spine at a flat +3.50 beside an opponent's Nevinyrral's Disk and cast
// Kykar, Wind's Fury (+4.60) instead.

const (
	castSpine = "Cast Spine of Ish Sah"
	castKykar = "Cast Kykar"
)

func spineWindow(t *testing.T) aiseat.Input {
	t.Helper()
	spineID, kykarID := cardID(20), cardID(21)
	spine := protocol.CardView{InstanceID: spineID, Name: "Spine of Ish Sah", TypeLine: "Artifact", ManaCost: "{7}",
		Owner: seatID(0).String(), Controller: seatID(0).String(), KnownByYou: true,
		Purpose: &protocol.PurposeView{EntersDestroys: "artifact,battle,creature,enchantment,land,planeswalker"}}
	kykar := creature(kykarID, 0, "Kykar, Wind's Fury", 3, 3)
	kykar.ManaCost = "{1}{U}{R}{W}"
	kykar.TypeLine = "Legendary Creature — Bird Wizard"
	disk := protocol.CardView{InstanceID: cardID(30), Name: "Nevinyrral's Disk", TypeLine: "Artifact", ManaCost: "{4}",
		Owner: seatID(1).String(), Controller: seatID(1).String(), KnownByYou: true}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(spine, kykar)), newSeat(1)},
		withBattlefield(append([]protocol.CardView{disk}, manaLands(7, 0, 100)...)...),
		withTurn(10, 0, "precombat_main"),
	)
	return input(0, v, passMove(0), castMove(t, 0, spineID, castSpine), castMove(t, 0, kykarID, castKykar))
}

func TestEnterDestroyPricesAnyOpposingPermanent(t *testing.T) {
	in := spineWindow(t)
	on, off := rankValue(t, heuristic.New(), in, castSpine), rankValue(t, noEnterDestroys(), in, castSpine)
	if on <= off {
		t.Errorf("Spine of Ish Sah with an opposing Nevinyrral's Disk is %.2f, %.2f with the switch off: want the removal added", on, off)
	}
	if kykar := rankValue(t, heuristic.New(), in, castKykar); on <= kykar {
		t.Errorf("Spine of Ish Sah is %.2f beside an opposing Nevinyrral's Disk, Kykar %.2f: want Spine first", on, kykar)
	}
}
