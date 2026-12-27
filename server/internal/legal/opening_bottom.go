package legal

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// opening_bottom.go is Options.EveryOpeningBottom (#8590): the London
// mulligan's bottom pick (CR 103.5) is offered every answer.
//
// The pick is a choose_cards over the seat's own hand, of exactly the
// cards it owes. filteredCombos walks it in hand order and stops at
// MaxExpansionPerSource, so a pick of 2 of 7 (21 pairs) was offered
// only the pairs holding the hand's first or second card. Seed 10000101
// (lcc-veloci-ramp-tor) could not keep Topography Tracker beside its
// three lands. A pick is never larger than C(7,3) or C(7,4), 35, so the
// whole set fits.

// openingBottomMax bounds the answers offered for one bottom pick: C(7,3),
// with room for an eight-card hand's C(8,2) and C(8,1).
const openingBottomMax = 35

// openingBottomLimit is the walk's limit for c: every answer, up to
// openingBottomMax, for a bot's London mulligan bottom pick, and limit
// for any other prompt or caller.
func (e *enumerator) openingBottomLimit(c *game.PendingChoice, limit int) int {
	if !e.opts.EveryOpeningBottom || e.opts.OrderTargets == nil || !e.g.MulligansOpen ||
		c.Kind != game.PendingChoiceChooseCards || c.ChooseDestination != game.ChooseLibraryBottom ||
		c.ChooseMin <= 0 || c.ChooseMin != c.ChooseMax {
		return limit
	}
	return max(limit, min(binomial(len(c.ChooseCards), c.ChooseMin), openingBottomMax))
}
