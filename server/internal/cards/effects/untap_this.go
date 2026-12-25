package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// UntapThis is "untap this <permanent>" in a triggered ability's effect
// (Thermo-Alchemist's "whenever you cast an instant or sorcery spell,
// untap this creature", #8151): the item's source, if it is still on the
// battlefield and still the object that triggered (CR 400.7). It is
// B31UntapSelf as a Do step.
//
// Its footprint (game.FootprintUntapSource) writes the source and emits
// the untap.
type UntapThis struct{}

func (UntapThis) Apply(ctx *Context) error {
	if ctx.Item == nil {
		return nil
	}
	return B31UntapSelf(ctx.Game, ctx.Item)
}

// Footprint: an untap of the item's source.
func (UntapThis) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintUntapSource}, true
}
