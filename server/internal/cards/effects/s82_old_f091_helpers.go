package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f091_helpers.go — gap7 batch f091 (S82, #6479): the random draws the
// Astral cards share.

// OldF091RandomColors is the population of "a random color": white, blue,
// black, red, green, in WUBRG order.
var OldF091RandomColors = []string{"W", "U", "B", "R", "G"}

// OldF091RandomIndex is a draw in [0, n) from the keyed pick stream (ADR 0054)
// for the resolving ability's controller and source, so a restore and an undo
// replay it. -1 when n is not positive.
func OldF091RandomIndex(ctx *Context, n int) int {
	return ctx.Game.ChooseIndexAtRandomForEffect(game.RandomDraw{Player: ctx.Controller(), Source: ctx.Source()}, n)
}

// OldF091RandomColor is a random one of the five colours, as its letter.
func OldF091RandomColor(ctx *Context) string {
	i := OldF091RandomIndex(ctx, len(OldF091RandomColors))
	if i < 0 {
		return ""
	}
	return OldF091RandomColors[i]
}

// OldF091ThisBecomesARandomColor is "this creature becomes a random color
// permanently": the colour is drawn as the ability resolves and replaces the
// creature's colours with no end but the permanent leaving (a later such
// effect has a later timestamp and wins, CR 613.7).
func OldF091ThisBecomesARandomColor(label string) func(g *game.Game, item *game.StackItem) error {
	return func(g *game.Game, item *game.StackItem) error {
		if !SourceIsStillThisPermanent(g, item) {
			return nil
		}
		ctx := NewContext(g, item)
		color := OldF091RandomColor(ctx)
		if color == "" {
			return nil
		}
		return ScopedEffectFor{
			Target:   item.SourceCardID,
			Mods:     []game.Mod{game.SetColorsMod(color)},
			Duration: g.PinnedTo(game.IndefiniteDuration(), item.SourceCardID),
			Label:    label + " — becomes " + game.ColorName(color),
		}.Apply(ctx)
	}
}
