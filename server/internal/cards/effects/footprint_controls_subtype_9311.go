package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// CondControlsSubtype is "if you control a <Subtype>", or with None "if you
// control no <Subtype>s" (Ophiomancer's Snakes, #9311): whether the item's
// controller controls a permanent of that subtype as the source's text
// names it (CR 612.2), read as the item resolves, as B05ControlsSubtype
// reads it. Its read is game.FootprintCondControlsSubtype, the set of those
// permanents, so a token of another type entering can't change it.
type CondControlsSubtype struct {
	Subtype string
	None    bool
}

func (c CondControlsSubtype) Holds(ctx *Context) bool {
	word := ctx.Game.TextReaderForEffect(ctx.Item).TextSubtype(c.Subtype)
	return B05ControlsSubtype(ctx.Game, ctx.Controller(), word) != c.None
}

func (c CondControlsSubtype) Condition() (game.FootprintStep, bool) {
	s := CondStep(game.FootprintCondControlsSubtype, 0)
	s.Subtypes = []string{c.Subtype}
	return s, c.Subtype != ""
}
