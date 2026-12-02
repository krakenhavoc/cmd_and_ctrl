package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// s82_old_d074_helpers.go — shared bodies for the Dissension gap batch d074.

// ReturnTheFirstClausesCardToHand is "return target card from a graveyard to
// its owner's hand" for the first target clause of a spell with several
// (Crawl from the Cellar, Rise): the card the clause still names, from
// whichever graveyard holds it. A clause whose card has left is skipped
// (CR 608.2b), and the other clauses read their own targets.
func ReturnTheFirstClausesCardToHand(ctx *Context) error {
	t, ok := ctx.ClauseTarget(0)
	if !ok || t.Kind != game.TargetCard {
		return nil
	}
	return ReturnFromGraveyard{Target: t.ID, Dest: game.ZoneHand}.Apply(ctx)
}
