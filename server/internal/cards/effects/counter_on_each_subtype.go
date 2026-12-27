package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// CounterOnEachOfTypeYouControl is "put a +1/+1 counter on each <Subtype>
// you control" in a triggered ability's effect (Cordial Vampire, #8298):
// every creature the item's controller controls with the subtype as the
// source's text names it (CR 612.2, #3984), read through the layers as
// the item resolves, so a changeling grows. The set is taken before the
// first counter lands, and each counter is placed as
// B13PutCounterOnEach places it.
//
// Its footprint is game.FootprintCounterOnEachSubtype (ADR 0018's
// thirty-eighth amendment): each such creature is written, and the set
// is read, so another item that can put a permanent onto the
// battlefield under the controller keeps the prompt.
type CounterOnEachOfTypeYouControl struct {
	Subtype string
}

func (s CounterOnEachOfTypeYouControl) Apply(ctx *Context) error {
	g, item := ctx.Game, ctx.Item
	if s.Subtype == "" || item == nil {
		return nil
	}
	word := g.TextReaderForEffect(item).TextSubtype(s.Subtype)
	var ids []uuid.UUID
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == item.Controller && c.IsCreature() && c.HasSubtype(word) {
			ids = append(ids, c.InstanceID)
		}
	}
	return B13PutCounterOnEach(ctx, ids)
}

func (s CounterOnEachOfTypeYouControl) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintCounterOnEachSubtype, N: 1, Counter: game.CounterPlusOne, Subtype: s.Subtype}, s.Subtype != ""
}

// CreateTokensForItemAmount is "create X <template> tokens" where X was
// frozen into the item's Params.Amount as the trigger was put on the
// stack (Elenda, the Dusk Rose: "where X is Elenda's power", her
// last-known power, CR 603.10a, 608.2h; #8298). X of zero or less
// creates nothing.
//
// Its footprint is the token step's, with the count read off the item
// (game.FootprintStep.AmountFromItem): the count is a constant of the
// item, and no other item of the batch can change it.
//
// OrEventAmount reads the triggering event's Amount when the item carries
// none: a row that began freezing the count after items of it were
// already saved on a stack (Old Gnawbone, #8545) still restores them
// whole. The footprint is the same: the event, too, is a constant of the
// item.
//
// OrSourcePower reads the source's last-known power at resolution when the
// item carries none, the reading a row used before it froze X (Elenda's
// Hierophant, #8609), so an item saved on a stack before then still makes
// its tokens. That power is the creature's as it last existed on the
// battlefield (CR 603.10a), so it, too, is a constant of the item.
type CreateTokensForItemAmount struct {
	Template      game.Card
	OrEventAmount bool
	OrSourcePower bool
}

func (s CreateTokensForItemAmount) Apply(ctx *Context) error {
	if ctx.Item == nil {
		return nil
	}
	n := ctx.Item.Params.Amount
	if n == 0 && s.OrEventAmount && ctx.Item.Trigger != nil {
		n = ctx.Item.Trigger.Event.Amount
	}
	if n == 0 && s.OrSourcePower {
		if info, ok := ctx.SourcePermanent(); ok {
			n = info.Power
		}
	}
	if n <= 0 {
		return nil
	}
	return CreateToken{Template: s.Template, N: n}.Apply(ctx)
}

func (s CreateTokensForItemAmount) Footprint() (game.FootprintStep, bool) {
	step := game.FootprintTokenStep(game.FootprintCreateToken, 0, s.Template)
	step.AmountFromItem = true
	return step, s.Template.Name != ""
}
