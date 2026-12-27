package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// cleanup_held_mana_test.go is #8622's Config.LastMainKeepsDoomedHeld.

// doomedHoldTable is data120's seed 12000103 round 6 in small: the bot's
// own postcombat main phase, three lands, a Mortify held for an opposing
// Ogre, a cheaper creature that would spend Mortify's mana, and enough cards
// worth more to keep that the cleanup discards Mortify. extra is the rest of the hand.
func doomedHoldTable(t *testing.T, extra []protocol.CardView) (aiseat.Input, string, string) {
	t.Helper()
	ogre := creature(cardID(1), 1, "Ogre", 3, 3)
	mort, bear := cardID(20), cardID(21)
	hand := append([]protocol.CardView{myMortify(mort), skyBear(bear)}, extra...)
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1, withHandCount(5)), newSeat(2, withHandCount(5))},
		withBattlefield(append([]protocol.CardView{ogre}, manaLandsAnyColour(3)...)...),
		withTurn(9, 0, "postcombat_main"),
	)
	v.Turn.PriorityHolder = 0
	const mortL, bearL = "Mortify the Ogre", "Cast Bear"
	return input(0, v, passMove(0),
		castMove(t, 0, mort, mortL, cardTarget(ogre.InstanceID)),
		castMove(t, 0, bear, bearL)), mortL, bearL
}

// skyBear is a 3/3 flier for {1}{W}: worth less than Mortify at the Ogre,
// and more to keep at cleanup.
func skyBear(id string) protocol.CardView {
	return creature(id, 0, "Bear", 3, 3, func(c *protocol.CardView) {
		c.ManaCost = "{1}{W}"
		c.Abilities = []string{"flying"}
	})
}

// skyBears is n more of them.
func skyBears(n int) []protocol.CardView {
	var out []protocol.CardView
	for i := 0; i < n; i++ {
		out = append(out, skyBear(cardID(40+i)))
	}
	return out
}

func TestSecondMainKeepsTheManaOfADoomedHeldInstant(t *testing.T) {
	in, mortL, bearL := doomedHoldTable(t, skyBears(7))
	off := heuristic.DefaultConfig()
	off.LastMainKeepsDoomedHeld = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != bearL {
		t.Fatalf("with the switch off chose %q, want %q: the test shows nothing", got, bearL)
	}
	if b, m := rankValue(t, heuristic.New(), in, bearL), rankValue(t, heuristic.New(), in, mortL); b >= m {
		t.Fatalf("Bear priced %.2f, Mortify %.2f: the table needs the held card worth more", b, m)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Pass priority" {
		t.Errorf("chose %q (%q), want the mana kept for Mortify's end-step release", got, d.Reason)
	}
	if heuristic.BaselineConfig().LastMainKeepsDoomedHeld {
		t.Fatal("baseline must spend the mana as before")
	}
}

// With room in hand Mortify isn't discarded, and the switch changes
// nothing: the hold is priced at its share, as before.
func TestSecondMainSpendsAsBeforeWhenTheHeldCardKeeps(t *testing.T) {
	in, _, _ := doomedHoldTable(t, skyBears(5))
	off := heuristic.DefaultConfig()
	off.LastMainKeepsDoomedHeld = false
	on, was := chose(t, in, decide(t, heuristic.New(), in)), chose(t, in, decide(t, heuristic.NewWithConfig(off), in))
	if on != was {
		t.Errorf("chose %q, want %q as with the switch off: Mortify stays in hand at cleanup", on, was)
	}
}
