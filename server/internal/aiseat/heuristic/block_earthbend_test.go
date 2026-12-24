package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_earthbend_test.go pins #7724 (Config.BlockEarthbendReturns): an
// earthbent land that dies in a block comes back, and its return
// triggers the bot's landfall.

// earthbendInput is judged-2b0cd995-1635-s1 at a readable size: Teysa
// Karlov (2/4) attacks a seat on 2 at a four-seat table, so one of its
// two creatures chumps: an earthbent Smoldering Marsh (a 2/2 land
// creature with two +1/+1 counters) or Delighted Halfling (1/2). Bristly
// Bill and Druid Class pay for a land entering. returns false leaves the
// earthbend's return off the view.
func earthbendInput(t *testing.T, returns bool) aiseat.Input {
	t.Helper()
	teysa := creature(cardID(900), 1, "Teysa Karlov", 2, 4)
	teysa.IsCommander = true
	teysa.Tapped = true
	teysa.AttackingTarget = seatID(0).String()
	marsh := creature(cardID(1), 0, "Smoldering Marsh", 2, 2)
	marsh.TypeLine = "Land Creature — Swamp Mountain"
	marsh.Counters = map[string]int{"+1/+1": 2}
	bill := creature(cardID(2), 0, "Bristly Bill, Spine Sower", 5, 5)
	bill.Tapped = true
	bill.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "A +1/+1 counter on target creature",
		Purpose: &protocol.PurposeView{LandfallPayoff: &protocol.LandfallPayoffView{TargetCounters: 1}}}}
	halfling := creature(cardID(4), 0, "Delighted Halfling", 1, 2)
	druid := enchantment(cardID(3), 0, "Druid Class", "{G}")
	druid.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Landfall: you gain 1 life",
		Purpose: &protocol.PurposeView{LandfallPayoff: &protocol.LandfallPayoffView{LifeGain: 1}}}}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(2)), newSeat(1, withLife(28)), newSeat(2, withLife(34)), newSeat(3, withLife(35))},
		withBattlefield(teysa, marsh, halfling, bill, druid), withTurn(14, 1, "declare_blockers"))
	if returns {
		v.DelayedTriggers = []protocol.DelayedTriggerView{{
			ID: "dt-1", Controller: seatID(0).String(), Label: "earthbend — when it dies or is exiled, return it to the battlefield tapped",
			On: []string{"ltb"}, Cards: []string{marsh.InstanceID}, Returns: protocol.DelayedReturnsTapped,
		}}
	}
	return input(0, v, blockMove(t, 0, marsh.InstanceID, teysa.InstanceID), blockMove(t, 0, halfling.InstanceID, teysa.InstanceID), finishBlocksMove(0))
}

func TestAnEarthbentLandBlocksAndComesBack(t *testing.T) {
	in := earthbendInput(t, true)
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); !strings.Contains(got, cardID(1)) {
		t.Fatalf("chose %q (%s); want the Marsh's chump: it returns", got, d.Reason)
	}
	off := decideWith(t, in, func(c *heuristic.Config) { c.BlockEarthbendReturns = false })
	if got := chose(t, in, off); !strings.Contains(got, cardID(4)) {
		t.Fatalf("knob off: chose %q (%s); want the old Halfling chump", got, off.Reason)
	}
}

// Without the return on the view the Marsh is a land lost, and the
// Halfling chumps.
func TestALandThatStaysDeadIsNotThrownIn(t *testing.T) {
	in := earthbendInput(t, false)
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); !strings.Contains(got, cardID(4)) {
		t.Fatalf("chose %q (%s); want the Halfling chump", got, d.Reason)
	}
}
