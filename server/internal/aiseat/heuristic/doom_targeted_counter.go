package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// doom_targeted_counter.go is Config.DoomReadsTargetedCounters (bot241's
// stack-response audit), the targeted half that doom_countered.go left out.
//
// The doom reads bet on the stack resolving. #7855 read a trigger that
// names the spell it counters (Chalice of the Void) and left a targeted
// counterspell alone: "it can be answered in turn". It can, but until it
// is, the spell under it does nothing. In seed 2410100 + 7 (precon lineup
// blc-peace-offering, otc-grand-larceny, dsc-miracle-worker,
// lcc-explorers-of-the-deep; game f45d5410, turn 12) the bot, heads-up at
// 8 life, cast Baleful Mastery at Ms. Bumbleflower, an 8/12 commander;
// Access Denied went on the stack at the Mastery, and the bot then cast
// Beast Within at a Brightcap Badger (+3.32). Beast Within at Bumbleflower
// was priced -6.42, its pick "already" exiled by the Mastery the Denial
// was countering.
//
// With the switch on, a spell is left out of stackHarmTo's read of what
// the stack does to a permanent, and out of OwnSpellTakesPick's "my own
// spell already takes this pick" (own_spell_pick.go), when an item above
// it is a counterspell that a seat other than its controller cast at it,
// unless that counterspell is in turn the target of a counter above it.
// The counter resolves first, so the spell is gone before it would. A
// spell that can't be countered still takes its pick. The other doom
// reads (counteredOnStack's callers) are left as they were: a counter
// war prices the bot's spell as if it resolves, which is the question
// it asks.

// targetCountered reports whether the view's stack item at index i is a
// spell that a counterspell above it will take off the stack.
func (st *state) targetCountered(i int) bool {
	if !st.doomReadsCounters || st.view == nil || i < 0 || i >= len(st.view.StackItems) {
		return false
	}
	it := &st.view.StackItems[i]
	if it.Kind != "spell" || it.CantBeCountered {
		return false
	}
	for j := i + 1; j < len(st.view.StackItems); j++ {
		if st.targetedCounterAt(j, it) {
			return true
		}
	}
	return false
}

// targetedCounterAt reports whether stack item j is a counterspell that
// targets item it from a seat other than its controller and that no item
// above it counters.
func (st *state) targetedCounterAt(j int, it *protocol.StackItemView) bool {
	ci := &st.view.StackItems[j]
	if ci.Kind != "spell" || ci.Controller == it.Controller {
		return false
	}
	card := st.stack[ci.SourceCardID]
	if card == nil || card.Purpose == nil || !card.Purpose.TargetsSpell || card.Purpose.Answers == nil || !slices.Contains(*card.Purpose.Answers, "remove") {
		return false
	}
	if !slices.ContainsFunc(ci.Targets, func(ref protocol.TargetRefView) bool {
		return ref.ID == it.ID || ref.ID == it.SourceCardID
	}) {
		return false
	}
	return !st.targetCountered(j)
}
