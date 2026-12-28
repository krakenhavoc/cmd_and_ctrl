package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// doom_ward.go is Config.DoomWaitsForWard (#9176): a spell or ability with
// a ward trigger against it still above it on the stack dooms nothing yet.
//
// On dsc-endless-punishment (seed 9200103, turn 45) an opponent on 3 life
// cast Pongify at the bot's 9/9 Valgavoth (ward—pay 2 life), with Kaervek's
// trigger for 1 damage at that opponent above it. The bot sacrificed
// Valgavoth to Ayara for a card, "dying anyway (+1.50)". The opponent then
// declined the ward and Pongify was countered.
//
// The trigger resolves first, and priority comes back with the removal
// still on the stack if the ward was paid. Whatever the bot can
// make now it can make then, so waiting costs nothing, whether or not the
// opponent can pay. Once the trigger has left the stack the removal dooms
// its target again. The view names the item such a trigger is aimed at
// (counters_item), a granted or face-down ward's included.
//
// An item that can't be countered is not waited for. The ward read is the
// doom read's alone: targetedByAnOpponent, declaredRemovalAt,
// stackSweepShare, itemDooms, and exiledAnyway, which makes a sacrifice
// free under an exile.

// doomWaits reports whether the stack item at index i of the view dooms
// nothing for now: a trigger above it counters it (counteredOnStack) or
// may, unless its controller pays.
func (st *state) doomWaits(i int) bool {
	if st.counteredOnStack(i) {
		return true
	}
	if !st.doomWaitsForWard || st.view == nil || i < 0 || i >= len(st.view.StackItems) {
		return false
	}
	it := &st.view.StackItems[i]
	if it.CantBeCountered {
		return false
	}
	// The view lists the stack bottom first: a later item resolves earlier.
	for j := i + 1; j < len(st.view.StackItems); j++ {
		if c := st.view.StackItems[j].CountersItem; c != "" && c == it.ID {
			return true
		}
	}
	return false
}

// itemDoomWaits is doomWaits for the view's item it.
func (st *state) itemDoomWaits(it *protocol.StackItemView) bool {
	if st.view == nil {
		return false
	}
	for i := range st.view.StackItems {
		if &st.view.StackItems[i] == it {
			return st.doomWaits(i)
		}
	}
	return false
}
