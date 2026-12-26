package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// footprint_closures_8581.go — triggered closures from #8581 (the data117
// audit) as Do steps that declare their footprints, so a batch they sit in
// with items that touch none of what they touch no longer asks for an
// order. Each does what the closure it replaces did.

// DamageEachOpponentGainThatMuch is "this deals N damage to each opponent
// and you gain life equal to the damage dealt this way" (Creeping
// Bloodsucker's upkeep): B14DamageEachOpponentGainThatMuch from the item's
// source, the gain told the damage each opponent took.
//
// Its footprint is game.FootprintDamageEachOpponent, then
// game.FootprintGainLife, the shape DrainEachOpponentGainTheTotal declares:
// the gain is the damage dealt, which another item of the batch can change
// only by taking an opponent out of the game first, and the elimination
// rule asks there.
type DamageEachOpponentGainThatMuch struct{ N int }

func (s DamageEachOpponentGainThatMuch) Apply(ctx *Context) error {
	return B14DamageEachOpponentGainThatMuch(ctx.Game, ctx.Item, s.N)
}

func (s DamageEachOpponentGainThatMuch) footprints() ([]game.FootprintStep, bool) {
	if s.N <= 0 {
		return nil, false
	}
	return []game.FootprintStep{
		{Kind: game.FootprintDamageEachOpponent, N: s.N},
		{Kind: game.FootprintGainLife},
	}, true
}

// TheUpkeepPlayerDraws is "that player draws N cards" on an "at the
// beginning of each player's upkeep" row (Ghirapur Orrery): the player
// whose upkeep triggered the item, the event's Actor, draws N cards if
// they are still in the game.
//
// Its footprint is game.FootprintDrawStepPlayerDraws, whose drawer is the
// Actor of the step that triggered the item, an upkeep's as a draw
// step's.
type TheUpkeepPlayerDraws struct {
	N int
}

func (s TheUpkeepPlayerDraws) Apply(ctx *Context) error {
	item := ctx.Item
	if s.N <= 0 || item == nil || item.Trigger == nil || item.Trigger.Event.Kind != game.EventBeginUpkeep {
		return nil
	}
	drawer := item.Trigger.Event.Actor
	if drawer == uuid.Nil || ctx.Game.PlayerByIDForEffect(drawer) == nil {
		return nil
	}
	return ctx.Game.DrawNForEffect(drawer, s.N)
}

func (s TheUpkeepPlayerDraws) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintDrawStepPlayerDraws, N: s.N}, s.N > 0
}

// CondThatPlayerHasNoCardsInHand is "if that player has no cards in hand"
// on a row that triggers off a player's step (Ghirapur Orrery's upkeep,
// Asylum Visitor's): the player is the event's Actor, and the hand is read
// as the trigger goes on the stack and again as it resolves (CR 603.4,
// InterveningIf). Cmdr2B01CondActorHandEmpty's test, declared: that
// player's hand, broken only by it growing.
var CondThatPlayerHasNoCardsInHand = CondPlayers{
	Name:  "that player has no cards in hand",
	Reads: PlayerReads{HandAtMost(game.FootprintThatPlayer)},
	Test: func(ctx *Context) bool {
		if ctx.Item == nil || ctx.Item.Trigger == nil {
			return false
		}
		p := ctx.Game.PlayerByIDForEffect(ctx.Item.Trigger.Event.Actor)
		return p != nil && p.Hand != nil && p.Hand.Size() == 0
	},
}
