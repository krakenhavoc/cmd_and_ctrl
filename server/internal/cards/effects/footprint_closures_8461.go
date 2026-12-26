package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// footprint_closures_8461.go — four triggered closures from #8461 (the
// data108 audit) as Do steps that declare their footprints (ADR 0018's
// sixty-second amendment), so a batch they sit in with items that touch
// none of what they touch no longer asks for an order. Each does what the
// closure it replaces did.

// CounterOnEachAttackingCreatureYouControl is "put a +1/+1 counter on each
// attacking creature you control" (Drana, Liberator of Malakir): the
// attacking creatures the item's controller controls as it resolves, one
// counter each, placed in battlefield order as B13PutCounterOnEach places
// them.
//
// Its footprint is game.FootprintCounterOnEachCreature narrowed to
// attackers (FootprintStep.Attacking): each is written, and nothing put
// onto the battlefield joins the set (CR 506.3).
type CounterOnEachAttackingCreatureYouControl struct{}

func (CounterOnEachAttackingCreatureYouControl) Apply(ctx *Context) error {
	if ctx.Item == nil {
		return nil
	}
	return B13PutCounterOnEach(ctx, B13AttackingCreaturesYouControl(ctx.Game, ctx.Controller()))
}

func (CounterOnEachAttackingCreatureYouControl) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintCounterOnEachCreature, N: 1, Counter: game.CounterPlusOne, Attacking: true}, true
}

// CreateTokensForEachSpellYouCastThisTurn is "for each spell you've cast
// this turn, create a <template> token" (Murmuration's end step): the
// count is the controller's cast tally as the item resolves. None creates
// nothing.
//
// Its footprint is the token step's, counted off the cast tally
// (FootprintStep.AmountFromCastCount): no described step casts a spell, so
// no other item of the batch can change the count.
type CreateTokensForEachSpellYouCastThisTurn struct {
	Template game.Card
}

func (s CreateTokensForEachSpellYouCastThisTurn) Apply(ctx *Context) error {
	n := ctx.Game.CastTallyFor(ctx.Controller()).Total
	if n <= 0 {
		return nil
	}
	return CreateToken{Template: s.Template, N: n}.Apply(ctx)
}

func (s CreateTokensForEachSpellYouCastThisTurn) Footprint() (game.FootprintStep, bool) {
	step := game.FootprintTokenStep(game.FootprintCreateToken, 0, s.Template)
	step.AmountFromCastCount = true
	return step, s.Template.Name != ""
}

// ExileBottomOfEachOpponentsLibraryFaceDown is "exile the bottom card of
// each opponent's library face down" with a cast permission for the
// item's controller over the cards (Arvinox, the Mind Flail). Permission
// is the grant; its Source is the item's source as it resolves.
//
// Its footprint is game.FootprintExileBottomEachOpponent: each opponent's
// library is touched beyond a draw.
type ExileBottomOfEachOpponentsLibraryFaceDown struct {
	Permission game.CastPermission
}

func (s ExileBottomOfEachOpponentsLibraryFaceDown) Apply(ctx *Context) error {
	var ids []uuid.UUID
	for _, opp := range ctx.Opponents() {
		p := ctx.Game.PlayerByIDForEffect(opp)
		if p == nil || p.Library == nil || len(p.Library.Cards) == 0 {
			continue
		}
		// Index 0 is the bottom (Zone.Bottom).
		ids = append(ids, p.Library.Cards[0].InstanceID)
	}
	perm := s.Permission
	perm.Source = ctx.Source()
	return ctx.Game.ExileCardsFaceDownWithPermissionForEffect(ids, ctx.Controller(), perm)
}

func (ExileBottomOfEachOpponentsLibraryFaceDown) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintExileBottomEachOpponent}, true
}

// AttackerDamagesItsController is "that creature deals N damage to its
// controller" for the attacker the item's EventAttack names (Vengeful
// Ancestor's goaded attacker), read back off the carried trigger event
// (ADR 0041 P9). No event, or a creature that can't be found: nothing.
//
// Its footprint is game.FootprintEventAttackerDamagesController.
type AttackerDamagesItsController struct {
	N int
}

func (s AttackerDamagesItsController) Apply(ctx *Context) error {
	item := ctx.Item
	if item == nil || item.Trigger == nil || s.N <= 0 {
		return nil
	}
	id := item.Trigger.Event.CardID
	c, ok := ctx.Game.LookupCardForEffect(id)
	if !ok {
		return nil
	}
	return DealDamage{Source: id, Target: c.Controller, Amount: s.N}.Apply(ctx)
}

func (s AttackerDamagesItsController) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintEventAttackerDamagesController, N: s.N}, s.N > 0
}
