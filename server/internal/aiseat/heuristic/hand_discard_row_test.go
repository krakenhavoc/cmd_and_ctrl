package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// hand_discard_row_test.go is Config.PriceHandDiscardRows (#8649): a hand
// row that discards its own card pays for the card.

func noHandDiscardRows() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PriceHandDiscardRows = false
	return heuristic.NewWithConfig(cfg)
}

// discardRowCard is a 6-mana 3/6 flier in hand whose row is "{W}, Discard
// this card: …" with purpose pv.
func discardRowCard(pv *protocol.PurposeView) protocol.CardView {
	c := creature(cardID(1), 0, "Radiant Solar", 3, 6, keywords("flying", "lifelink"))
	c.ManaCost = "{5}{W}"
	c.ZoneAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Label: "{W}, Discard this card: Venture into the dungeon and you gain 3 life.",
		ManaCost: "{W}", DiscardSelf: true, Purpose: pv,
	}}
	return c
}

// bot208's position: two Plains on turn 5, the row's purpose anything or
// nothing. Off, the discard is +0.50 over passing; on, the 6-drop is kept.
func TestAHandRowDoesNotPitchASixDropForNothing(t *testing.T) {
	for _, pv := range []*protocol.PurposeView{nil, {Answers: &[]string{"value"}}} {
		c := discardRowCard(pv)
		v := newView([]protocol.PlayerView{newSeat(0, withHand(c)), newSeat(1), newSeat(2), newSeat(3)},
			withBattlefield(plainsBoard(2)...), withTurn(5, 0, "precombat_main"))
		moves := []legal.Move{passMove(0), activate(t, 0, c.InstanceID, "Activate Radiant Solar: discard", nil)}
		in := input(0, v, moves...)
		if got := chose(t, in, decide(t, noHandDiscardRows(), in)); got != moves[1].Label {
			t.Fatalf("purpose %v, switch off: chose %q, want the old flat discard (the bug)", pv, got)
		}
		if got := chose(t, in, decide(t, heuristic.New(), in)); got != moves[0].Label {
			t.Errorf("purpose %v: chose %q, want to keep the card and pass", pv, got)
		}
	}
}

// handCycler is a card in hand with "Cycling {2}" declared Draws 1, as
// effects.Cycling declares it.
func handCycler(name, cost string, power, toughness int) protocol.CardView {
	c := creature(cardID(1), 0, name, power, toughness)
	c.ManaCost = cost
	c.ZoneAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Label: "Cycling {2}", ManaCost: "{2}", DiscardSelf: true,
		Purpose: &protocol.PurposeView{Answers: &[]string{"value"}, Draws: 1},
	}}
	return c
}

func cycleValue(t *testing.T, pol *heuristic.Policy, c protocol.CardView, lands int) float64 {
	t.Helper()
	v := newView([]protocol.PlayerView{newSeat(0, withHand(c)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(plainsBoard(lands)...), withTurn(10, 0, "precombat_main"))
	return valueOf(t, pol, v, 1, passMove(0), activate(t, 0, c.InstanceID, "Activate "+c.Name+": cycling", nil))
}

// A dead card still cycles: a 1/1 for one on turn 10 is worth less than
// the card cycling draws.
func TestADeadCardStillCycles(t *testing.T) {
	on := cycleValue(t, heuristic.New(), handCycler("Drifting Meadow Scout", "{W}", 1, 1), 8)
	t.Logf("dead cycler: on %.2f, off %.2f", on, cycleValue(t, noHandDiscardRows(), handCycler("Drifting Meadow Scout", "{W}", 1, 1), 8))
	if on <= 0 {
		t.Errorf("cycling a 1/1 on turn 10 scored %.2f, want above passing", on)
	}
}

// A good card cycles near even, below a dead card's cycle.
func TestAGoodCardCyclesNearEven(t *testing.T) {
	big := cycleValue(t, heuristic.New(), handCycler("Big Cycler", "{5}{W}", 6, 6), 8)
	dead := cycleValue(t, heuristic.New(), handCycler("Drifting Meadow Scout", "{W}", 1, 1), 8)
	t.Logf("good cycler: on %.2f, dead %.2f", big, dead)
	if big >= dead {
		t.Errorf("cycling a 6/6 scored %.2f, a 1/1 %.2f: want the good card to cost more to cycle", big, dead)
	}
}

func TestPriceHandDiscardRowsDefaults(t *testing.T) {
	if !heuristic.DefaultConfig().PriceHandDiscardRows {
		t.Error("DefaultConfig has PriceHandDiscardRows off")
	}
	if heuristic.BaselineConfig().PriceHandDiscardRows {
		t.Error("BaselineConfig has PriceHandDiscardRows on")
	}
}

// A channel land is the turn's land drop, not a bounce at a 2/2: with no
// other land in hand on turn 4, the land is played.
func TestAChannelLandIsPlayedAsTheLand(t *testing.T) {
	ota := land(cardID(1), 0)
	ota.Name, ota.TypeLine = "Otawara, Soaring City", "Legendary Land"
	ota.ZoneAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Label: "Channel — {3}{U}, Discard this card: Return target artifact, creature, enchantment, or planeswalker to its owner's hand.",
		ManaCost: "{3}{U}", DiscardSelf: true, Purpose: &protocol.PurposeView{Answers: &[]string{"removal"}},
	}}
	bear := creature(cardID(9), 1, "Grizzly Bears", 2, 2)
	bf := append(plainsBoard(4), bear)
	v := newView([]protocol.PlayerView{newSeat(0, withHand(ota)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(bf...), withTurn(4, 0, "precombat_main"))
	moves := []legal.Move{passMove(0), landMove(t, 0, ota.InstanceID),
		rowMove(t, ota.InstanceID, "Channel Otawara", map[string]string{"kind": "card", "id": bear.InstanceID})}
	in := input(0, v, moves...)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != moves[1].Label {
		t.Errorf("chose %q, want the land drop", got)
	}
	on, off := valueOf(t, heuristic.New(), v, 2, moves...), valueOf(t, noHandDiscardRows(), v, 2, moves...)
	t.Logf("channel: on %.2f, off %.2f", on, off)
	if on >= off {
		t.Errorf("the channel scored %.2f on, %.2f off: want the land charged", on, off)
	}
}

// A row that declares a venture is #8338's to price: this switch leaves it
// as it was.
func TestAVentureHandRowIsLeftToItsOwnPrice(t *testing.T) {
	c := discardRowCard(&protocol.PurposeView{Answers: &[]string{"value"}, Ventures: 1})
	v := newView([]protocol.PlayerView{newSeat(0, withHand(c)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(plainsBoard(2)...), withTurn(5, 0, "precombat_main"))
	moves := []legal.Move{passMove(0), activate(t, 0, c.InstanceID, "Activate Radiant Solar: discard", nil)}
	if on, off := valueOf(t, heuristic.New(), v, 1, moves...), valueOf(t, noHandDiscardRows(), v, 1, moves...); on != off {
		t.Errorf("a venture row scored %.2f with the switch, %.2f without: want it left alone", on, off)
	}
}
