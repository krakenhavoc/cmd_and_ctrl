package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #10449 (data203, seed 20310102, round 8, seq 1489): the bot's Deflecting
// Swat was cast at an opponent's Beast Within aimed at its Butcher of
// Malakir. A third seat's Reality Shift exiled the Butcher first, so when
// the Swat resolved, Beast Within's target was a card in exile. "Leave the
// target unchanged" was priced as a pick of that exiled card (+4.98) over
// turning Beast Within on an opponent's Disa the Restless (+4.20), and Beast
// Within was countered for no legal target: the Swat did nothing. Here the
// opposing creature on offer is a 1/1, priced below the exiled 5/4, so the
// window fails whenever "leave it" reads the exiled card.
func retargetGoneWindow(t *testing.T) aiseat.Input {
	butcher := creature(cardID(2), 0, "Butcher of Malakir", 5, 4)
	theirs := creature(cardID(3), 1, "Llanowar Elves", 1, 1)
	beast := spell("beast", 1, "Beast Within", "{2}{G}")
	item := protocol.StackItemView{
		ID: "beast", Kind: "spell", Controller: seatID(1).String(), SourceCardID: "beast",
		Targets: []protocol.TargetRefView{{Kind: "card", ID: butcher.InstanceID}},
	}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(theirs), withExile(butcher), withStack(beast), withStackItems(item),
		withTurn(30, 0, "declare_attackers"),
		withChoice(protocol.PendingChoiceView{
			ID: "swat", Kind: "retarget", Chooser: seatID(0).String(),
			Reason:       "Deflecting Swat — choose a new target",
			PickTarget:   &protocol.LegalTargetsView{Min: 0, Max: 1, Cards: []string{theirs.InstanceID}},
			RetargetItem: "beast",
		}))
	return input(0, v,
		choiceMove(t, 0, "swat", "leave the target unchanged", map[string]any{"targets": []any{}}),
		choiceMove(t, 0, "swat", "Llanowar Elves", map[string]any{"targets": []any{map[string]any{"kind": "card", "id": theirs.InstanceID}}}),
	)
}

func TestDeflectingSwatDoesNotLeaveRemovalOnAGoneTarget10449(t *testing.T) {
	in := retargetGoneWindow(t)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Llanowar Elves" {
		t.Errorf("the heuristic chose %q, want Beast Within turned on the opponent's Llanowar Elves: its exiled target makes it fizzle", got)
	}
	if got := chose(t, in, decide(t, flatRedirects(), in)); got != "leave the target unchanged" {
		t.Errorf("with PriceRedirectChoices off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// A target that is still on the battlefield keeps its price: the
// opponent's removal left on another opponent's creature stays there.
func TestDeflectingSwatStillLeavesRemovalOnALiveOpposingTarget10449(t *testing.T) {
	mine := creature(cardID(2), 0, "Butcher of Malakir", 5, 4)
	other := creature(cardID(3), 1, "Disa the Restless", 5, 6)
	beast := spell("beast", 1, "Beast Within", "{2}{G}")
	item := protocol.StackItemView{
		ID: "beast", Kind: "spell", Controller: seatID(1).String(), SourceCardID: "beast",
		Targets: []protocol.TargetRefView{{Kind: "card", ID: other.InstanceID}},
	}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(mine, other), withStack(beast), withStackItems(item),
		withTurn(30, 0, "declare_attackers"),
		withChoice(protocol.PendingChoiceView{
			ID: "swat", Kind: "retarget", Chooser: seatID(0).String(),
			Reason:       "Deflecting Swat — choose a new target",
			PickTarget:   &protocol.LegalTargetsView{Min: 0, Max: 1, Cards: []string{mine.InstanceID}},
			RetargetItem: "beast",
		}))
	in := input(0, v,
		choiceMove(t, 0, "swat", "Butcher of Malakir", map[string]any{"targets": []any{map[string]any{"kind": "card", "id": mine.InstanceID}}}),
		choiceMove(t, 0, "swat", "leave the target unchanged", map[string]any{"targets": []any{}}),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "leave the target unchanged" {
		t.Errorf("the heuristic chose %q, want the removal left on the opponent's live Disa", got)
	}
}
