package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// item_text_destroy.go is Config.IndestructibleReadsItemText (#9886): an
// opposing activated or triggered ability whose printed text neither
// destroys nor deals damage is a threat indestructible does not answer.
//
// threatsTo reads any opposing item that targets a permanent as removal,
// and item_beyond_destroy.go (#8196) marks it beyond destroy only when its
// declarations exile or bounce. Oko, Thief of Crowns' +1 ("loses all
// abilities and becomes a green Elk creature with base power and toughness
// 3/3") declares nothing, so it was read as a destroy. In bot288's seed
// 288104, turn 5, Yahenni, Undying Partisan sacrificed a Vampire token for
// indestructible in answer to it and became an Elk anyway.
//
// Indestructible keeps a permanent from being destroyed and from dying of
// lethal damage, nothing else (CR 702.12b), and a regeneration shield
// replaces only its destruction (CR 701.19a). An ability's text that says
// neither "destroy" nor "damage" removes, shrinks, steals or neuters
// some other way: a sacrifice, a −N/−N, an exile, a library tuck, a control
// change, a become-an-Elk. With the switch on such an item is marked
// beyond destroy, so surviveSave (indestructible and regeneration rows),
// grantShare's indestructible and ShieldSkipsExile's indestructible
// shield price no save from it. A
// hexproof, protection or phasing answer is unaffected.
//
// Only activated and triggered items: they carry the ability's printed
// text (StackItemView.AbilityText, else the engine's Label, which for a
// catalog row is that text or a summary of it). A spell's text is not on
// its stack item, and its card declares what it removes. Text that says
// "destroy" or "damage" anywhere keeps the old reading, so "can't be
// destroyed" or a damage clause beside an exile is still read as one.

// itemTextBeyondDestroy reports whether opposing stack item it is an
// activated or triggered ability whose text says neither "destroy" nor
// "damage".
func (st *state) itemTextBeyondDestroy(it *protocol.StackItemView) bool {
	if !st.itemTextKnown || it == nil || (it.Kind != "activated" && it.Kind != "triggered") {
		return false
	}
	text := it.AbilityText
	if text == "" {
		text = it.Label
	}
	if text == "" {
		return false
	}
	text = strings.ToLower(text)
	return !strings.Contains(text, "destroy") && !strings.Contains(text, "damage")
}
