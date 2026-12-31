package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// copy_retarget_ward_test.go is data197's Thousand-Year Storm copy (seed
// 19710903, round 10, seq 2172): on 1 life, after paying Valgavoth's ward
// for the original Incinerate, the bot aimed a copy at Valgavoth too. The
// copy's ward asked for 2 life the bot didn't have, so it was countered,
// and the original fizzled when Valgavoth's controller died to the other
// copies. copyRetargetValue priced the pick before PriceUnpaidWard's
// filter (#6896) ran, so a warded permanent the bot can't pay for still
// looked like a kill.
func TestACopyIsNotAimedAtAWardTheBotCannotPay(t *testing.T) {
	burn := &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, Damage: 3}}}
	valg := wardedValgavoth()
	orig := stackSpell(cardID(10), 0, "Incinerate", burn)
	cp := stackSpell(cardID(11), 0, "Incinerate", burn)
	v := newView([]protocol.PlayerView{newSeat(0, withLife(1)), newSeat(1, withLife(5)), newSeat(2, withLife(20))},
		withBattlefield(valg), withTurn(10, 0, "precombat_main"),
		withStack(orig, cp), withStackItems(stackItem(orig.InstanceID, 0, valg.InstanceID)),
		withChoice(copyChoice(cp.InstanceID, "Choose new any target for the copy (or re-pick the same)")))
	in := input(0, v,
		choiceMove(t, 0, "copy", "Valgavoth", map[string]any{"target": cardTarget(valg.InstanceID)}),
		choiceMove(t, 0, "copy", "seat 2", map[string]any{"target": playerTarget(2)}),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "seat 2" {
		t.Errorf("the heuristic chose %q, want the opponent's face: Valgavoth's ward asks 2 life of a bot on 1", got)
	}

	// On 10 life it can pay, and the copy still finishes Valgavoth.
	v.Seats[0].Life = 10
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Valgavoth" {
		t.Errorf("on 10 life the heuristic chose %q, want Valgavoth, whose ward it can pay", got)
	}
}
