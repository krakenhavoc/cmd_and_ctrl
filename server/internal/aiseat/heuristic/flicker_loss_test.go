package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #8223 (bot122): a declared flicker of the bot's own permanent pays for
// what the new object loses (flicker_loss.go).

func cloudshiftIn(id string) protocol.CardView {
	c := spell(id, 0, "Cloudshift", "{W}")
	c.Purpose = &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, Flickers: true}}}
	return c
}

func flickerLossPolicy(on bool) *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.OwnFlickerChargesLoss = on
	return heuristic.NewWithConfig(cfg)
}

func TestOwnFlickerPaysForCountersAndAuras(t *testing.T) {
	// Hangarback Walker: a printed 0/0 with three +1/+1 counters comes
	// back with none and dies.
	hangarback := creature(cardID(20), 0, "Hangarback Walker", 3, 3)
	hangarback.ManaCost = "{X}{X}"
	hangarback.Counters = map[string]int{"+1/+1": 3}
	// A 2/2 wearing the bot's own Aura.
	bear := creature(cardID(21), 0, "Bear", 2, 2)
	aura := protocol.CardView{InstanceID: cardID(22), Name: "Ethereal Armor", TypeLine: "Enchantment — Aura", ManaCost: "{W}",
		Owner: seatID(0).String(), Controller: seatID(0).String(), KnownByYou: true,
		AttachedTo: &protocol.TargetRefView{Kind: "card", ID: bear.InstanceID}}
	// A plain 2/2 with nothing to lose.
	plain := creature(cardID(23), 0, "Plain Bear", 2, 2)
	cs := cloudshiftIn(cardID(10))
	for _, tc := range []struct {
		name   string
		target protocol.CardView
	}{{"Hangarback Walker", hangarback}, {"an enchanted Bear", bear}} {
		v := newView([]protocol.PlayerView{newSeat(0, withHand(cs)), newSeat(1)},
			withBattlefield(append(manaLands(1, 0, 100), hangarback, bear, aura, plain)...), withTurn(5, 0, "postcombat_main"))
		m := castMove(t, 0, cs.InstanceID, "Cast Cloudshift targeting "+tc.target.Name, cardTarget(tc.target.InstanceID))
		other := castMove(t, 0, cs.InstanceID, "Cast Cloudshift targeting Plain Bear", cardTarget(plain.InstanceID))
		in := input(0, v, passMove(0), m, other)
		on := rankValue(t, flickerLossPolicy(true), in, m.Label)
		off := rankValue(t, flickerLossPolicy(false), in, m.Label)
		if on >= rankValue(t, flickerLossPolicy(true), in, other.Label) || on >= off {
			t.Errorf("%s: flicker scores %g with the switch (%g without), want below the plain Bear's and below the old price", tc.name, on, off)
		}
	}
}
