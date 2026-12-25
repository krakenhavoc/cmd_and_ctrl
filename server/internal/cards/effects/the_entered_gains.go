package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// TheEnteredGainsUntilEOT is "it gains <keywords> until end of turn" on a
// "whenever another creature you control enters" row (Rapid Augmenter's
// haste, #8128): a layer-6 record pinned to the permanent whose entering
// triggered the item, if it is still that object on the battlefield (CR
// 400.7). An item with no entering object, or one that left, does
// nothing.
//
// Its footprint (game.FootprintKeywordOnSubject) writes that object and
// nothing else: registering the record emits no event.
type TheEnteredGainsUntilEOT struct {
	Keywords []string
	Label    string
}

func (s TheEnteredGainsUntilEOT) Apply(ctx *Context) error {
	item := ctx.Item
	if len(s.Keywords) == 0 || item == nil || item.Trigger == nil || item.Trigger.Event.Kind != game.EventETB {
		return nil
	}
	id := item.Trigger.Event.CardID
	if o := item.Trigger.Object; o != nil {
		c, ok := ctx.Game.LookupCardForEffect(o.ID)
		if !ok || c.ObjectEpoch != o.Epoch {
			return nil
		}
		id = o.ID
	}
	if !OnBattlefield(ctx.Game, id) {
		return nil
	}
	return GrantKeywordUntilEOT{Target: id, Keywords: s.Keywords, Label: s.Label}.Apply(ctx)
}

// Footprint: a write of the entering object; a row with no keyword or
// label declares none.
func (s TheEnteredGainsUntilEOT) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintKeywordOnSubject}, len(s.Keywords) > 0 && s.Label != ""
}
