package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// ExileDeadCardReturnOthers is Mimic Vat's imprint: "exile that card. If
// you do, return each other card exiled with this artifact to its owner's
// graveyard", where that card is the one whose death triggered the item.
// The card is exiled only while it is still in the graveyard it went to
// (CR 400.7), linked to the item's source (CR 607.2a). Its footprint is
// game.FootprintExileDeadCardWithSource (ADR 0018's forty-third
// amendment, #8298).
type ExileDeadCardReturnOthers struct{}

// exileDeadCardReturnOthersTail is the "if you do": every other card
// exiled with the source goes to its owner's graveyard. Its key is the one
// Mimic Vat's own closure registered, an on-disk identity.
var exileDeadCardReturnOthersTail = CardTail("mimic-vat/return-others", func(ctx *Context, o game.TailOutcome) error {
	if !OneWentThisWay(o) {
		return nil
	}
	ref, ok := ctx.SourceRef()
	if !ok {
		return nil
	}
	var others []uuid.UUID
	for _, c := range ctx.Game.ExiledWithForEffect(game.PermissionCardRef(ref)) {
		if c.InstanceID != o.IDs[0] {
			others = append(others, c.InstanceID)
		}
	}
	for _, id := range others {
		if err := ctx.Game.PutIntoGraveyardForEffect(id); err != nil {
			return err
		}
	}
	return nil
})

func (ExileDeadCardReturnOthers) Apply(ctx *Context) error {
	if ctx.Item == nil || ctx.Item.Trigger == nil {
		return nil
	}
	dead := ctx.Item.Trigger.Event.CardID
	if !DiedCardStillInGraveyard(ctx, dead) {
		return nil
	}
	return ExileTarget{Target: dead, Linked: true, ThenTail: ctx.ItemTail(exileDeadCardReturnOthersTail)}.Apply(ctx)
}

func (ExileDeadCardReturnOthers) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintExileDeadCardWithSource}, true
}

// ExileTheDiscardedCard is "exile that card from your graveyard" on a
// "whenever you discard a card" row (Bag of Holding, Currency Converter):
// the card the triggering discard names, exiled linked to the item's
// source while it is still the object that was discarded
// (ExileFromGraveyardIfStillThere, CR 400.7, CR 607.2a). Its footprint is
// game.FootprintExileDiscardedCard (ADR 0018, #8508).
type ExileTheDiscardedCard struct{}

func (ExileTheDiscardedCard) Apply(ctx *Context) error {
	if ctx.Item == nil || ctx.Item.Trigger == nil || ctx.Item.Trigger.Event.Kind != game.EventDiscardCard {
		return nil
	}
	return ExileFromGraveyardIfStillThere(ctx.Game, ctx.Item, ctx.Item.Trigger.Event.CardID)
}

func (ExileTheDiscardedCard) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintExileDiscardedCard}, true
}
