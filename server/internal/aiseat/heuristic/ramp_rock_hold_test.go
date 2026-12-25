package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// ramp_rock_hold_test.go is #8009: on two lands with its mana deficit
// open, the bot casts Fellwar Stone before holding Swords to Plowshares,
// because the rock taps at once for the white an opponent's Plains makes.

func fellwarStone(id string) protocol.CardView {
	c := rockCard(id, "Fellwar Stone", "{2}", "")
	c.ManaAbilities[0].Label = "Add one mana of any color an opponent's land could produce"
	return c
}

// fellwarTable is bot77's seed 7700401, wubrg-dragons in rounds 2 to 4,
// cut down: Plains and Island untapped, Swords to Plowshares held at an
// opposing 3/3, Fellwar Stone and six-drops in hand, and the opponents'
// Plains. `size` is the hand.
func fellwarTable(t *testing.T, size int) (aiseat.Input, string) {
	t.Helper()
	bear := creature(cardID(1), 1, "Fanatic", 3, 3)
	swords := spell(cardID(20), 0, "Swords to Plowshares", "{W}")
	swords.TypeLine = "Instant"
	swords.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	hand := []protocol.CardView{swords, fellwarStone(cardID(21))}
	for i := 0; len(hand) < size; i++ {
		hand = append(hand, bigSpell(cardID(40+i)))
	}
	plains := func(id string, seat int) protocol.CardView {
		return land(id, seat, func(c *protocol.CardView) {
			c.Name, c.TypeLine = "Plains", "Basic Land — Plains"
			c.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{W}"}}
		})
	}
	bf := []protocol.CardView{bear, plains(cardID(100), 0), basicOf(cardID(101), "Island", "{U}"),
		plains(cardID(120), 1), plains(cardID(121), 2)}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(bf...), withTurn(3, 0, "postcombat_main"))
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0), castMove(t, 0, cardID(21), "Cast Fellwar Stone"),
		castMove(t, 0, cardID(20), "Swords the Fanatic", cardTarget(bear.InstanceID))), "Cast Fellwar Stone"
}

func TestFellwarStoneIsCastBeforeTheSwordsHold(t *testing.T) {
	off := heuristic.DefaultConfig()
	off.RampRockBeforeHold = false
	for _, size := range []int{5, 8} {
		in, label := fellwarTable(t, size)
		d := decide(t, heuristic.New(), in)
		t.Logf("hand %d: chose %q (%s)", size, chose(t, in, d), d.Reason)
		if got := chose(t, in, d); got != label {
			t.Errorf("hand %d: chose %q (%s), want %q: its white keeps the Swords payable", size, got, d.Reason, label)
		}
		d = decide(t, heuristic.NewWithConfig(off), in)
		t.Logf("hand %d, switch off: chose %q (%s)", size, chose(t, in, d), d.Reason)
		if got := chose(t, in, d); got == label {
			t.Errorf("hand %d, switch off: chose %q; the test no longer shows #8009", size, got)
		}
	}
}

// With no opposing land that makes white, the Stone's mana can't pay the
// Swords, and the hold stands.
func TestFellwarStoneWithoutWhiteKeepsTheHold(t *testing.T) {
	in, label := fellwarTable(t, 5)
	var bf []protocol.CardView
	for _, c := range in.View.Battlefield.Cards {
		if c.Name == "Plains" && c.Controller != seatID(0).String() {
			c.Name = "Island"
			c.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{U}"}}
		}
		bf = append(bf, c)
	}
	in.View.Battlefield.Cards = bf
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == label {
		t.Errorf("chose %q, which leaves the Swords unpayable", got)
	}
}
