package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// wheel_on_stack_test.go is #10247 (wheel_on_stack.go): a card in hand is
// not held through a spell that takes every hand.

func wheelsOff() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.OnceOfferedCastsSkipHolds = false
	return heuristic.NewWithConfig(c)
}

// theirWheel puts seat 1's untargeted sorcery on the stack; wheel says
// whether it declares that every hand leaves (Timetwister, Memory).
func theirWheel(name string, wheel bool) func(*protocol.GameView) {
	return func(v *protocol.GameView) {
		c := spell(cardID(30), 1, name, "{2}{U}")
		if wheel {
			c.Purpose = &protocol.PurposeView{EachPlayerLosesHand: true}
		}
		withStack(c)(v)
		withStackItems(protocol.StackItemView{ID: "item-30", Kind: "spell", Controller: seatID(1).String(), SourceCardID: c.InstanceID})(v)
	}
}

// Seed 15051601 seq 737 in small: in the opponent's main phase, with its
// Memory on the stack, the bot held Reality Shift for a later window and
// Memory shuffled it away. Mortify at the Ogre stands in for it.
func TestHeldRemovalIsCastThroughAWheel(t *testing.T) {
	in, label := holdTable(t, 1, "precombat_main", theirWheel("Timetwister", true))
	if got, d := chose(t, in, decide(t, wheelsOff(), in)), decide(t, wheelsOff(), in); got != "Pass priority" || !strings.HasPrefix(d.Reason, "hold for an opponent's turn") {
		t.Fatalf("with the switch off the heuristic chose %q (%q), want the hold: the test shows nothing", got, d.Reason)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != label {
		t.Errorf("with Timetwister on the stack the heuristic chose %q (%q), want %q", got, d.Reason, label)
	}
	// An untargeted spell that leaves the hands alone is no reason.
	in, _ = holdTable(t, 1, "precombat_main", theirWheel("Divination", false))
	if d := decide(t, heuristic.New(), in); chose(t, in, d) != "Pass priority" {
		t.Errorf("with Divination on the stack the heuristic chose %q (%q), want to keep holding", chose(t, in, d), d.Reason)
	}
}

// A flash creature held for the end step before the bot's turn goes in
// too: it would be shuffled away before that step.
func TestHeldFlashCreatureIsCastThroughAWheel(t *testing.T) {
	in := flashTable(t, commando(cardID(20)), 1, "precombat_main")
	theirWheel("Echo of Eons", true)(&in.View)
	if got := chose(t, in, decide(t, wheelsOff(), in)); got != "Pass priority" {
		t.Fatalf("with the switch off the heuristic chose %q, want the hold: the test shows nothing", got)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Cast Cathar Commando" {
		t.Errorf("with Echo of Eons on the stack the heuristic chose %q (%q), want the flash creature", got, d.Reason)
	}
}
