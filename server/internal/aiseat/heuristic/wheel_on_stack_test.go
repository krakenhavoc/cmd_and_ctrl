package heuristic_test

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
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

// disputeThroughWheel is seed 37910302's round 5, seq 889-897, in small:
// in seat 1's postcombat main phase, with its Windfall (or a spell that
// leaves the hands alone) on the stack, the bot holds Deadly Dispute and
// an Arcane Signet to sacrifice to it.
func disputeThroughWheel(t *testing.T, wheel bool) aiseat.Input {
	t.Helper()
	return disputeThroughWheelDoing(t, wheel, protocol.PurposeView{Draws: 2, Tokens: 1})
}

// disputeThroughWheelDoing is disputeThroughWheel with the instant doing
// what does.
func disputeThroughWheelDoing(t *testing.T, wheel bool, does protocol.PurposeView) aiseat.Input {
	t.Helper()
	dispute := spell(cardID(20), 0, "Deadly Dispute", "{1}{B}")
	dispute.TypeLine = "Instant"
	dispute.Purpose = &does
	signet := permanent(cardID(2), "Arcane Signet", "Artifact")
	signet.ManaCost = "{2}"
	v := newView([]protocol.PlayerView{newSeat(0, withHand(dispute)), newSeat(1)},
		withBattlefield(signet, land(cardID(10), 0), land(cardID(11), 0), land(cardID(12), 0)),
		withTurn(5, 1, "postcombat_main"))
	theirWheel("Windfall", wheel)(&v)
	return input(0, v, passMove(0),
		legal.Move{Type: legal.TypeCastSpell, Player: seatID(0), Kind: legal.KindCast,
			Label: "Cast Deadly Dispute", Source: uuid.MustParse(cardID(20)),
			Params: mustJSON(t, map[string]any{"instance_id": cardID(20), "from_zone": "hand", "sacrifice_ids": []string{cardID(2)}})})
}

func wheelFreesOff() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.WheelFreesHandCard = false
	return heuristic.NewWithConfig(c)
}

// #10303: a card the wheel discards anyway is cast, not held.
func TestACardTheWheelTakesIsCast(t *testing.T) {
	in := disputeThroughWheel(t, true)
	if got := chose(t, in, decide(t, wheelFreesOff(), in)); got != "Pass priority" {
		t.Fatalf("with WheelFreesHandCard off the heuristic chose %q, want the pass: the test shows nothing", got)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Cast Deadly Dispute" {
		t.Errorf("with Windfall on the stack the heuristic chose %q (%q), want Deadly Dispute", got, d.Reason)
	}
	if off, on := valueOfMove(t, wheelFreesOff(), in, 1), valueOfMove(t, heuristic.New(), in, 1); on <= off {
		t.Errorf("the cast prices %.2f with the switch on and %.2f off, want the card it loses anyway uncharged", on, off)
	}
	// A weaker instant (one card and a Treasure, seed 37910302's +0.95) is under
	// InstantThreshold even uncharged: it goes because it clears the pass
	// bar, the card being lost either way.
	in = disputeThroughWheelDoing(t, true, protocol.PurposeView{Draws: 1, Tokens: 1})
	if v := valueOfMove(t, heuristic.New(), in, 1); v <= heuristic.DefaultConfig().PassThreshold || v > heuristic.DefaultConfig().InstantThreshold {
		t.Fatalf("the one-card instant prices %.2f, want it between the pass and the instant bar: the test shows nothing", v)
	}
	if d := decide(t, heuristic.New(), in); chose(t, in, d) != "Cast Deadly Dispute" || !strings.Contains(d.Reason, "the wheel takes it anyway") {
		t.Errorf("with Windfall on the stack the heuristic chose %q (%q), want the one-card instant at the pass bar", chose(t, in, d), d.Reason)
	}
	// A spell that leaves the hands alone: the card is kept, and so is the hold.
	in = disputeThroughWheel(t, false)
	if d := decide(t, heuristic.New(), in); chose(t, in, d) != "Pass priority" {
		t.Errorf("with a spell that keeps the hands on the stack the heuristic chose %q (%q), want the pass", chose(t, in, d), d.Reason)
	}
	if off, on := valueOfMove(t, wheelFreesOff(), in, 1), valueOfMove(t, heuristic.New(), in, 1); on != off {
		t.Errorf("with no wheel the cast prices %.2f on and %.2f off, want no change", on, off)
	}
}
