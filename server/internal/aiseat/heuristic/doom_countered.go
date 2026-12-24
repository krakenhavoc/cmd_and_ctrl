package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// doom_countered.go is Config.DoomSkipsCounteredSpells (#7855): a spell
// that a pending trigger above it will counter dooms nothing.
//
// judged59's judged-87d7bae7-1325-s0: seat 1 cast Swords to Plowshares at
// the bot's Drowner of Hope, and seat 2's Chalice of the Void, on one
// counter, triggered above it ("counter that spell"). The doom read saw
// Swords' target and sacrificed Drowner to its own ability, "activate,
// dying anyway" (+0.50). The Chalice countered the Swords, and the bot
// lost its best creature for nothing. Chalice's trigger has no target;
// the stack view now names the spell it counters (counters_spell).
//
// With the switch on, a spell item that some item above it names in
// counters_spell is left out of the doom read (targetedByAnOpponent,
// stackSweepShare, itemDooms), unless the spell can't be countered. The
// trigger above resolves first, so the spell is gone before it would.
// A targeted counterspell is not read here: what it does is up to the
// player who cast it, and it can be answered in turn.

// counteredOnStack reports whether the stack item at index i of the view
// will be countered by an item above it.
func (st *state) counteredOnStack(i int) bool {
	if !st.doomSkipsCountered || st.view == nil || i < 0 || i >= len(st.view.StackItems) {
		return false
	}
	it := &st.view.StackItems[i]
	if it.Kind != "spell" || it.CantBeCountered {
		return false
	}
	// The view lists the stack bottom first: an item later in the list
	// resolves earlier.
	for j := i + 1; j < len(st.view.StackItems); j++ {
		if c := st.view.StackItems[j].CountersSpell; c != "" && (c == it.ID || c == it.SourceCardID) {
			return true
		}
	}
	return false
}

// counteredItem is counteredOnStack for the view's item it.
func (st *state) counteredItem(it *protocol.StackItemView) bool {
	if !st.doomSkipsCountered || st.view == nil {
		return false
	}
	for i := range st.view.StackItems {
		if &st.view.StackItems[i] == it {
			return st.counteredOnStack(i)
		}
	}
	return false
}
