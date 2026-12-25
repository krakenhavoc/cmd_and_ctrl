package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// item_beyond_destroy.go is Config.ThreatReadsItemRemoval (#8196): a
// targeted threat on the stack that exiles or bounces by its declarations
// is marked beyondDestroy, whatever kind of item it is.
//
// threatsTo marked a targeted threat beyondDestroy only for a spell whose
// card declares RemovesByExile (#6789). #8046's ShieldSkipsExile, the
// indestructible grants (grant_save.go) and answerSaveOthers read that
// mark, and indestructible answers neither an exile nor a bounce (CR
// 702.12b names only destroy and lethal damage). So boros-voltron cast a
// free Flawless Maneuver into Bronzebeak Foragers' exile trigger at
// Aurelia in three games (seeds 11600015, 11600006, 11600007), and lost
// the commander anyway. #7088's bounceRemovalKnown was set for threatsTo
// and read nowhere.
//
// With the switch on, the mark also comes from:
//   - a spell's statement purpose for that target (castStatementPurpose:
//     the chosen mode's, else the card's) declaring RemovesByExile, or
//     RemovesByBounce with Config.BounceIgnoresIndestructible (Into the
//     Roil). A spell's card view on the stack carries no modes, so
//     Cryptic Command's bounce mode (11600212) is still read as a
//     destroy;
//   - an activated item's row purpose declaring either;
//   - a triggered item's row purpose declaring either, or a trigger of
//     the source's own enters row when the source's card declares
//     EntersExilesEachOpponent (#7986, Bronzebeak Foragers).

// itemBeyondDestroy reports whether opposing stack item it, through its
// target in slot and mode, removes it by exile or bounce.
func (st *state) itemBeyondDestroy(it *protocol.StackItemView, slot, mode int, card *protocol.CardView) bool {
	if !st.itemRemovalKnown {
		return false
	}
	beyond := func(pv *protocol.PurposeView) bool {
		return pv != nil && (pv.RemovesByExile || st.bounceRemovalKnown && pv.RemovesByBounce)
	}
	switch it.Kind {
	case "spell":
		if card == nil {
			return false
		}
		cp := castParams{AlternativeCost: it.AltCost, Modes: it.Modes}
		return beyond(castStatementPurpose(card, cp, targetRef{Slot: slot, Mode: mode}))
	case "activated":
		_, row := st.stackItemRow(it)
		return row != nil && beyond(row.Purpose)
	case "triggered":
		if _, trig := st.stackItemTrigger(it); beyond(trig) {
			return true
		}
		src := st.bf[it.SourceCardID]
		return src != nil && src.Purpose != nil && src.Purpose.EntersExilesEachOpponent && st.entersRowItem(src, it)
	}
	return false
}

// entersRowItem reports whether triggered item it is src's own enters row.
func (st *state) entersRowItem(src *protocol.CardView, it *protocol.StackItemView) bool {
	want := triggerRowLabel(it.Label, src.Name)
	for i := range src.AbilityRows {
		if r := &src.AbilityRows[i]; r.Kind == "triggered" && r.Enters && r.Label == want {
			return true
		}
	}
	return false
}
