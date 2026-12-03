package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// ExchangeEverythingWithPlayer is the delayed half of Mirror Mirror and of
// the second Everythingamajig (gap7 f047/f048, #6479): "exchange life totals
// with that player, exchange control of all permanents you and that player
// control, and exchange cards in your hands, cards in your libraries, and
// cards in your graveyards." The three exchanges go in the printed order.
//
// The permanents each player controls are read once, before any moves, and
// each changes hands for good (CR 611.2a, a layer 2 control effect), so the
// two sets cross without either walking into the other. A player who has left
// the game, or the same player twice, makes it a no-op.
func ExchangeEverythingWithPlayer(ctx *Context, you, other uuid.UUID) error {
	g := ctx.Game
	a, b := g.PlayerByIDForEffect(you), g.PlayerByIDForEffect(other)
	if a == nil || b == nil || a.Eliminated || b.Eliminated || you == other {
		return nil
	}
	if err := ExchangeLifeTotals(ctx, you, other); err != nil {
		return err
	}
	var mine, theirs []uuid.UUID
	for _, c := range g.BattlefieldCardsForEffect() {
		switch c.Controller {
		case you:
			mine = append(mine, c.InstanceID)
		case other:
			theirs = append(theirs, c.InstanceID)
		}
	}
	// The source may be one of the permanents that changes hands (#1463).
	member := ctx.AsGroupMember()
	for _, id := range mine {
		if err := (GainControl{Target: id, Controller: other, Duration: game.IndefiniteDuration(), Label: "exchange control of all permanents"}).Apply(member); err != nil {
			return err
		}
	}
	for _, id := range theirs {
		if err := (GainControl{Target: id, Controller: you, Duration: game.IndefiniteDuration(), Label: "exchange control of all permanents"}).Apply(member); err != nil {
			return err
		}
	}
	g.ExchangeHandsLibrariesAndGraveyardsForEffect(you, other)
	return nil
}

// ExchangeEverythingDelayedBody is the delayed trigger's body: the exchange
// with Params.Player, for the controller of the trigger. An on-disk key.
var ExchangeEverythingDelayedBody = game.DelayedBody("exchange-everything/at-the-next-end-step",
	func(g *game.Game, item *game.StackItem, p game.EffectParams) error {
		return ExchangeEverythingWithPlayer(NewContext(g, item), item.Controller, p.Player)
	})

// ScheduleExchangeEverythingAtNextEndStep is "choose target player. At the
// beginning of the next end step, exchange …": the target is read as the
// ability resolves (a target that has become illegal makes it do nothing,
// CR 608.2b) and the exchange is a delayed trigger of the ability's
// controller.
func ScheduleExchangeEverythingAtNextEndStep(label string) func(g *game.Game, item *game.StackItem) error {
	return func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		who, ok := FirstLegalPlayerTarget(ctx)
		if !ok {
			return nil
		}
		return ScheduleDelayedTrigger{
			Label:  label,
			Body:   ExchangeEverythingDelayedBody,
			Params: game.EffectParams{Player: who},
		}.Apply(ctx)
	}
}
