package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// land_copies.go is Config.LandCopiesReadLegends (#9174): a spell that makes
// the bot's lands copies of its target (`lands_become_copies`) is not cast at
// a legend the bot controls, and names the fewest lands when it is.
//
// March from Velis Vel turns each land the bot controls of a chosen type into
// a copy of a creature it controls. On m3c seed 9200201, turn 31, the bot
// flashed it back at its commander, Omo, Queen of Vesuva, and named Mine, the
// type five of its eight lands had: the legend rule kept one Omo
// and the five lands went to the graveyard. The cast was priced as a plain
// value spell, and the pick by "more lands is better" (land_type_pick.go).
//
// Like the other legend readers (copy_held_legend.go), it doesn't see an
// effect that turns the legend rule off: the view doesn't carry one.

// landCopiesWasted reports that card makes the bot's lands copies of a legend
// the bot already controls, so the legend rule takes every land it changes, or
// the legend itself.
func (p *Policy) landCopiesWasted(st *state, card *protocol.CardView, targets []targetRef) bool {
	if !p.cfg.LandCopiesReadLegends || card == nil || card.Purpose == nil || !card.Purpose.LandsBecomeCopies {
		return false
	}
	for _, t := range targets {
		if c := st.bf[t.ID]; t.Kind != "player" && c != nil && st.copiesKept(c, 1) == 0 {
			return true
		}
	}
	return false
}

// landCopyPickValue prices the land type named for such a spell as it
// resolves, n of the bot's lands having the type: less one for each land the
// legend rule takes, and half of one for a copy it leaves (an opponent's
// legend). ok is false for any other prompt, and when it takes none.
func (st *state) landCopyPickValue(cfg Config, ch *protocol.PendingChoiceView, n int) (float64, string, bool) {
	if !cfg.LandCopiesReadLegends || st.view == nil || ch.Source == "" {
		return 0, "", false
	}
	declares := false
	for i := range st.view.Stack.Cards {
		if c := &st.view.Stack.Cards[i]; c.InstanceID == ch.Source && c.Purpose != nil && c.Purpose.LandsBecomeCopies {
			declares = true
			break
		}
	}
	if !declares {
		return 0, "", false
	}
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.SourceCardID != ch.Source {
			continue
		}
		for _, t := range it.Targets {
			c := st.bf[t.ID]
			if c == nil || !isLegendaryLine(c.TypeLine) {
				continue
			}
			kept := st.copiesKept(c, n)
			lost := n - kept
			return float64(kept)/2 - float64(lost), fmt.Sprintf("land type: the legend rule takes %d of our lands", lost), true
		}
	}
	return 0, "", false
}
