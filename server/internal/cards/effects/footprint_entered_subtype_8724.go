package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// footprint_entered_subtype_8724.go — "if that land is a Forest" as a
// Condition (#8724): Oran-Rief Hydra's landfall puts two +1/+1 counters
// on it for a Forest, one otherwise.

// EnteredHasSubtype holds when the object the item's triggering event
// names has the subtype Subtype, read as the item resolves (a word of the
// source's text, CR 612.2). Its footprint reads that object
// (game.FootprintCondEnteredSubtype), so a step that changes or moves it
// conflicts, and so does the board while a static on it can change
// subtypes.
type EnteredHasSubtype struct{ Subtype string }

func (c EnteredHasSubtype) Holds(ctx *Context) bool {
	if c.Subtype == "" || ctx.Item == nil || ctx.Item.Trigger == nil {
		return false
	}
	card, ok := ctx.Game.LookupCardForEffect(ctx.Item.Trigger.Event.CardID)
	return ok && card.HasSubtype(ctx.TextSubtype(c.Subtype))
}

func (c EnteredHasSubtype) Condition() (game.FootprintStep, bool) {
	return CondStep(game.FootprintCondEnteredSubtype, 0), c.Subtype != ""
}
