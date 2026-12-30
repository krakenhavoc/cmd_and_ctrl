package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// CopyTheChosenTokenTwiceIf is "create a token that's a copy of target
// token you control. If that token is a <Subtype>, instead create two
// tokens that are copies of it" (Hazel of the Rootbloom's end step, #9883):
// the first card target still legal as the item resolves (CR 608.2b) is
// copied under the item's controller, twice when it has Subtype then, as
// printed or as the source's text names it (CR 612.2). Both copies are
// made by one creation, so they enter together.
//
// Its footprint is game.FootprintCreateTokenCopyOfTarget with Subtype, and
// the row needs a declared target clause.
type CopyTheChosenTokenTwiceIf struct {
	Subtype string
}

func (s CopyTheChosenTokenTwiceIf) Apply(ctx *Context) error {
	g := ctx.Game
	for _, t := range ctx.LegalTargets() {
		if t.Kind != game.TargetCard {
			continue
		}
		n := 1
		if c, ok := g.LookupCardForEffect(t.ID); ok && c.HasSubtype(ctx.TextSubtype(s.Subtype)) {
			n = 2
		}
		return CreateTokenCopiesTogether{Controller: ctx.Controller(), Copies: []uuid.UUID{t.ID}, N: n}.Apply(ctx)
	}
	return nil
}

func (s CopyTheChosenTokenTwiceIf) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintCreateTokenCopyOfTarget, N: 1, Subtype: s.Subtype}, s.Subtype != ""
}
