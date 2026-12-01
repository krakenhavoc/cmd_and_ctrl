package cardsx

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ydwen Efreet — Creature — Efreet {R}{R}{R}, 3/6 (Arabian Nights, S82 OLD batch
// 892, #5641):
//
//	"Whenever this creature blocks, flip a coin. If you lose the flip, remove
//	 this creature from combat and it can't block this turn. Creatures it was
//	 blocking that had become blocked by only this creature this combat become
//	 unblocked."
//
// One trigger however many attackers it blocks (CR 509.3a, SelfBlocksOnce); the
// controller calls the flip. Losing it, and if the Efreet is still the object
// that triggered (CR 400.7), it is removed from combat and every attacker it was
// blocking that no other creature blocked this combat becomes unblocked
// (RemoveBlockerUnblockingForEffect, CR 506.4, 509.1h, the Balduvian Warlord's
// seam). It then can't block for the rest of the turn.
//
// No simplification.
func init() {
	ydwenEfreetFlipped = effects.CoinFlipThen("coin-flip/old-b892-ydwen-efreet-blocks",
		func(ctx *effects.Context, r game.CoinFlipped) error {
			if effects.WonFirstFlip(r) || !effects.SourceIsStillThisPermanent(ctx.Game, ctx.Item) {
				return nil
			}
			id := ctx.Item.SourceCardID
			ctx.Game.RemoveBlockerUnblockingForEffect(id)
			return effects.RestrictUntilEOT{Target: id, Restrictions: game.CantBlock, Label: "Ydwen Efreet — can't block this turn"}.Apply(ctx)
		})
	effects.Register(effects.Spec{
		OracleID:     "15b9b0cc-47ef-4147-aba7-a7adae41921b",
		Name:         "Ydwen Efreet",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventBlock, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return effects.SelfBlocksOnce(ev, source)
			}, "Ydwen Efreet — flip a coin; if you lose the flip, remove it from combat and it can't block this turn",
				func(g *game.Game, item *game.StackItem) error {
					g.FlipCoinForEffect(game.CoinFlipSpec{
						Flipper:  item.Controller,
						Source:   item.SourceCardID,
						Question: "Ydwen Efreet — call the coin flip",
						ThenKey:  ydwenEfreetFlipped,
						Asked:    game.NewAskedItem(item),
					})
					return nil
				}),
		},
	})
}

var ydwenEfreetFlipped game.CoinFlipThen
