package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// footprint_closures_trig164.go — closures #10063 left asking where the
// trigger order can't matter, as Do steps that declare their footprints.
// Each does what the closure it replaces did.

// RoomsBCardTypesMilledInBatch counts the card types among the cards of
// one library-to-graveyard batch that went to controller's graveyard (CR
// 603.2c: "those cards"). The types are each card's printed type line, so
// the count is the same whenever it is read once the batch has happened.
func RoomsBCardTypesMilledInBatch(g *game.Game, controller uuid.UUID, batch uint64) int {
	types := map[string]bool{}
	for _, ev := range g.EventsThisTurn() {
		if ev.Batch != batch || !RoomsBCardPutIntoYourGraveyardFromLibrary(ev, &game.Card{Controller: controller}, game.Characteristic{}, g) {
			continue
		}
		c, ok := g.LookupCardForEffect(ev.CardID)
		if !ok {
			continue
		}
		_, ts, _ := game.ParseTypeLine(c.TypeLine)
		for _, t := range ts {
			types[t] = true
		}
	}
	return len(types)
}

// RoomsBFreezeCardTypesMilled is the Build of Polluted Cistern's row: it
// counts the batch's card types as the trigger is put on the stack, once
// every move of the batch has happened, into Params.Amount. The count is a
// constant of the item, as Lurking Spinecrawler's colour count is, so the
// trigger-order check reads the loss off the item (#10063).
func RoomsBFreezeCardTypesMilled(label string) func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
	return func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
		item := game.NewTriggeredItem(source, label)
		item.Params.Amount = RoomsBCardTypesMilledInBatch(g, source.Controller, ev.Batch)
		return item
	}
}

// EachOpponentLosesCardTypesMilled is Polluted Cistern's "each opponent
// loses 1 life for each card type among those cards": the count its Build
// froze (RoomsBFreezeCardTypesMilled). An item put on the stack before the
// count was frozen carries none and counts its batch as it resolves, as
// the closure did. Its footprint is each opponent's loss of the item's
// amount (game.FootprintStep.AmountFromItem).
type EachOpponentLosesCardTypesMilled struct{}

func (EachOpponentLosesCardTypesMilled) Apply(ctx *Context) error {
	if ctx.Item == nil {
		return nil
	}
	n := ctx.Item.Params.Amount
	if n <= 0 && ctx.Item.Trigger != nil {
		n = RoomsBCardTypesMilledInBatch(ctx.Game, ctx.Item.Controller, ctx.Item.Trigger.Event.Batch)
	}
	if n <= 0 {
		return nil
	}
	return EachOpponentLosesLifeNow(ctx.Game, ctx.Item, n)
}

func (EachOpponentLosesCardTypesMilled) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintLoseLifeEachOpponent, AmountFromItem: true}, true
}
