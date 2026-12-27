package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// footprint_closures_8659.go — a triggered closure from #8659 (the data122
// audit) as a Do step that declares its footprint.

// ThisDealsDamageEqualToItsPowerToEachOpponent is "it deals damage equal to
// its power to each opponent" (Giggling Skitterspike): the item's source
// deals damage equal to its power as the item resolves, or its last-known
// power if it has left the battlefield (CR 608.2h), to each opponent as one
// damage instance. A power of zero or less deals none.
//
// Its footprint is game.FootprintDamageEachOpponent with
// AmountFromSourcePower: the check reads the source's power through the
// layers, so a pump or a counter on the source in the same batch still
// asks.
type ThisDealsDamageEqualToItsPowerToEachOpponent struct{}

func (ThisDealsDamageEqualToItsPowerToEachOpponent) Apply(ctx *Context) error {
	power := PowerNowOrLastKnown(ctx.Game, ctx.Item.SourceCardID)
	if power <= 0 {
		return nil
	}
	return OriginOfThorDealToEachOpponent(ctx, ctx.Item.SourceCardID, power)
}

func (ThisDealsDamageEqualToItsPowerToEachOpponent) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintDamageEachOpponent, AmountFromSourcePower: true}, true
}
