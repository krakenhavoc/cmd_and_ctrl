package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Mijae Djinn — Creature — Djinn {R}{R}{R}, 6/3 (Arabian Nights, S82 OLD batch
// 892, #5641):
//
//	"Whenever this creature attacks, flip a coin. If you lose the flip, remove
//	 this creature from combat and tap it."
//
// The controller calls the flip (Wild Wurm's shape). Losing it, the Djinn is
// removed from combat (CR 506.4) and tapped, if it is still the object that
// triggered (CR 400.7); it stays tapped and deals no combat damage.
//
// No simplification.
func init() {
	mijaeDjinnFlipped = effects.CoinFlipThen("coin-flip/old-b892-mijae-djinn-attacks",
		func(ctx *effects.Context, r game.CoinFlipped) error {
			if effects.WonFirstFlip(r) || !effects.SourceIsStillThisPermanent(ctx.Game, ctx.Item) {
				return nil
			}
			id := ctx.Item.SourceCardID
			if err := ctx.Game.RemoveFromCombatForEffect(id); err != nil {
				return nil
			}
			return ctx.Game.TapTargetForEffect(id)
		})
	effects.Register(effects.Spec{
		OracleID:     "61bebdfa-5df0-4952-abf9-dc5e0e4f57ea",
		Name:         "Mijae Djinn",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisAttacks("Mijae Djinn — flip a coin; if you lose the flip, remove it from combat and tap it",
				func(g *game.Game, item *game.StackItem) error {
					g.FlipCoinForEffect(game.CoinFlipSpec{
						Flipper:  item.Controller,
						Source:   item.SourceCardID,
						Question: "Mijae Djinn — call the coin flip",
						ThenKey:  mijaeDjinnFlipped,
						Asked:    game.NewAskedItem(item),
					})
					return nil
				}),
		},
	})
}

var mijaeDjinnFlipped game.CoinFlipThen
