package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// footprint_closures_trig158.go — closures left asking by trig157's
// trigger-order audit (#10063), as Do steps that declare their footprints.
// Each does what the closure it replaces did.

// ReturnDiedThisToHand is "return it to its owner's hand" on a "when this
// dies" or "is put into a graveyard from the battlefield" row (Eye of
// Nidhogg, Endless Cockroaches, Glistening Oil): the card, while it is
// still the graveyard object it became (CR 400.7). Its footprint is
// FootprintReturnSourceToHand, which writes the card in a graveyard and
// touches its owner's hand; it may describe more than the body does (a card
// that left and came back), never less.
type ReturnDiedThisToHand struct{}

func (ReturnDiedThisToHand) Apply(ctx *Context) error {
	return ReturnSelfFromGraveyardToHand(ctx.Game, ctx.Item)
}

func (ReturnDiedThisToHand) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintReturnSourceToHand}, true
}
