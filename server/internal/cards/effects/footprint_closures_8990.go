package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// footprint_closures_8990.go — Wingmantle Chaplain's enter row (#8990,
// the trig113 audit) as a Do step that declares its footprint, so a
// batch it sits in with items that can't change its count no longer
// asks for an order. It does what the closure it replaces did.

// CreateTokensForEachDefenderYouControl is "create a <template> token
// for each creature with defender you control" (Wingmantle Chaplain):
// the item's controller's creatures with defender, read through the
// layers as the item resolves (CmdrB17DefendersControlled). None
// creates nothing.
//
// Its footprint is the token step's, counted off those creatures
// (FootprintStep.AmountFromDefendersYouControl).
type CreateTokensForEachDefenderYouControl struct {
	Template game.Card
}

func (s CreateTokensForEachDefenderYouControl) Apply(ctx *Context) error {
	n := CmdrB17DefendersControlled(ctx.Game, ctx.Controller())
	if n <= 0 {
		return nil
	}
	return CreateToken{Template: s.Template, N: n}.Apply(ctx)
}

func (s CreateTokensForEachDefenderYouControl) Footprint() (game.FootprintStep, bool) {
	step := game.FootprintTokenStep(game.FootprintCreateToken, 0, s.Template)
	step.AmountFromDefendersYouControl = true
	return step, s.Template.Name != ""
}
