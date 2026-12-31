package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// own_removal_row.go is Config.RemovalRowsHarmOwn (#7274, #3615
// judged27): an activated row that destroys or exiles its pick, and
// declares no purpose for it, treats a pick at a permanent of the bot's
// own as the harm it is.
//
// Seal of Cleansing ("Sacrifice this enchantment: Destroy target artifact
// or enchantment.") declares nothing: no Purpose entry and no Harmful
// clause, because the clause may legally pick either side. Undeclared,
// every pick of the bot's own is priced at the flat OwnPermanentTarget,
// the price a pump gets, so the row kept ActivateBase and was spent as a
// mana sink on the bot's own Arcane Signet, Hot Pursuit and Mastery of
// the Unseen (judged27, seed 286011 round 6). With the switch, such a
// pick goes through harmful_target.go's opponentsChoiceValue: it costs
// what losing the permanent does, so a row whose only picks are the
// bot's own ranks below passing, and a pick at an opponent's permanent
// is priced as before. It is own_removal.go's rule (#6566, a cast that
// declares "remove"), read here from the row's text because the row
// declares nothing.
//
// A row that returns what it exiles (a flicker, Eldrazi Displacer's) is
// left alone: blinking the bot's own creature can be the point.

// removalRowLabel reports whether an activated row's text destroys or
// exiles its target and never returns it.
func removalRowLabel(label string) bool {
	l := strings.ToLower(label)
	hit := false
	for _, verb := range []string{"destroy target", "destroy up to one target", "exile target", "exile up to one target"} {
		if strings.Contains(l, verb) {
			hit = true
			break
		}
	}
	if !hit {
		return false
	}
	return !strings.Contains(l, "return")
}

// removalRowHarmsOwn reports whether pick t of the bot's row `index` on
// src is a removal pick its row declares nothing for, so that a pick of
// the bot's own permanent is harm (Config.RemovalRowsHarmOwn).
func (p *Policy) removalRowHarmsOwn(src *protocol.CardView, index int, t targetRef) bool {
	// data190 (exchange_row.go): and a row that exchanges control.
	if p.exchangeRowHarmsOwn(src, index, t) {
		return true
	}
	if !p.cfg.RemovalRowsHarmOwn || t.Mode != 0 {
		return false
	}
	row := rowAt(src, index)
	if row == nil || !removalRowLabel(row.Label) {
		return false
	}
	return rowEntryFor(src, index, t) == nil
}
