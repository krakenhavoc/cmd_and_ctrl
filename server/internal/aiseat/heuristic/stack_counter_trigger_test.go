package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// stack_counter_trigger_test.go is judged163's narrowing of
// Config.HoldRemovalThroughStack: an opponent's trigger that only puts a
// counter on the held removal's pick does not release the removal.

// theirTrigger puts an opponent's triggered ability with printed clause
// text on the stack, targeting the card target.
func theirTrigger(text, target string) func(*protocol.GameView) {
	return func(v *protocol.GameView) {
		item := protocol.StackItemView{
			ID: "item-31", Kind: "triggered", Controller: seatID(1).String(), Owner: seatID(1).String(),
			SourceCardID: cardID(31), Label: "Obsessive Skinner — put a +1/+1 counter on target creature",
			AbilityText: text, Targets: []protocol.TargetRefView{{Kind: "card", ID: target}},
		}
		withStackItems(item)(v)
	}
}

// boltHoldTable is holdTable with a Lightning Bolt (3 damage) in place
// of the Mortify.
func boltHoldTable(t *testing.T, opts ...func(*protocol.GameView)) (aiseat.Input, string) {
	t.Helper()
	ogre := creature(cardID(1), 1, "Ogre", 3, 3)
	mine := cardID(20)
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(myBolt(mine))), newSeat(1), newSeat(2)},
		withBattlefield(append([]protocol.CardView{ogre}, manaLands(3, 0, 100)...)...),
		withTurn(9, 1, "precombat_main"),
	)
	v.Turn.PriorityHolder = 0
	for _, o := range opts {
		o(&v)
	}
	const label = "Bolt the Ogre"
	return input(0, v, passMove(0), castMove(t, 0, mine, label, cardTarget(ogre.InstanceID))), label
}

// mortifyHoldTable is holdTable in an opponent's precombat main phase.
func mortifyHoldTable(t *testing.T, opts ...func(*protocol.GameView)) (aiseat.Input, string) {
	t.Helper()
	return holdTable(t, 1, "precombat_main", opts...)
}

const (
	skinnerText     = "When this creature enters, put a +1/+1 counter on target creature."
	constrictorText = "At the beginning of each opponent's upkeep, they lose 1 life and you put a -1/-1 counter on up to one target creature they control."
	billText        = "Landfall — Whenever a land you control enters, put a +1/+1 counter on target creature."
	shieldText      = "When this creature enters, put a +1/+1 counter on target creature. It gains hexproof until end of turn."
)

func TestHeldRemovalWaitsThroughACounterTriggerAtItsPick(t *testing.T) {
	ogre := cardID(1)
	for _, tc := range []struct {
		name  string
		table func(*testing.T, ...func(*protocol.GameView)) (aiseat.Input, string)
		text  string
		hold  bool
	}{
		// Seeds 16330002 seq 1232 and 16330001 seq 2030: Obsessive
		// Skinner's enter trigger at the pick. The Mortify still destroys
		// it after the counter.
		{"a +1/+1 counter trigger, destroy removal", mortifyHoldTable, skinnerText, true},
		// Seed 16310000 seq 908: Bristly Bill's landfall counter.
		{"a landfall +1/+1 counter trigger, destroy removal", mortifyHoldTable, billText, true},
		// Seed 16330001 seq 1369: Persistent Constrictor's upkeep trigger
		// shrinks the pick.
		{"a -1/-1 counter trigger, destroy removal", mortifyHoldTable, constrictorText, true},
		{"a -1/-1 counter trigger, damage removal", boltHoldTable, constrictorText, true},
		// The counter can take a 3/3 out of the Bolt's 3 damage.
		{"a +1/+1 counter trigger, damage removal", boltHoldTable, skinnerText, false},
		// A trigger that also gives hexproof needs the pick there: go now.
		{"a counter and hexproof", mortifyHoldTable, shieldText, false},
		// No printed clause to read: as before, go now.
		{"an unread trigger", mortifyHoldTable, "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in, label := tc.table(t, theirTrigger(tc.text, ogre))
			off := heuristic.DefaultConfig()
			off.HoldRemovalThroughStack = false
			if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != label {
				t.Fatalf("with the switch off the heuristic chose %q, want %q: the test shows nothing", got, label)
			}
			d := decide(t, heuristic.New(), in)
			got := chose(t, in, d)
			if tc.hold {
				if got != "Pass priority" || !strings.HasPrefix(d.Reason, "hold for an opponent's turn") {
					t.Errorf("chose %q (%q), want a pass that holds the removal", got, d.Reason)
				}
				return
			}
			if got != label {
				t.Errorf("chose %q (%q), want %q", got, d.Reason, label)
			}
		})
	}
}
