package cardsj

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Jon Irenicus, the Exile — Legendary Creature — Elf Wizard {2}{U}{B}, 3/5
// (Alchemy Horizons: Baldur's Gate, S82 GAP7 f087, #6479):
//
//	"At the beginning of your end step, draw a card if your library has more
//	 cards in it than target opponent's library. Otherwise, each opponent mills
//	 five cards."
//
// A targeted end-step trigger (the opponent is chosen as it goes on the stack).
// The two libraries are compared as it resolves (CR 608.2b: a target that has
// become illegal makes the whole ability do nothing): if yours has strictly more
// cards you draw, otherwise (equal or fewer) every opponent, not only the target,
// mills five.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "14c344f3-8745-43ee-98da-3f28ba35ea96",
		Name:         "Jon Irenicus, the Exile",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.AtYourEndStep("Jon Irenicus, the Exile — draw a card if your library has more cards than target opponent's, otherwise each opponent mills five cards",
					func(g *game.Game, item *game.StackItem) error {
						ctx := effects.NewContext(g, item)
						target := effects.TargetedPlayer(ctx)
						if target == uuid.Nil {
							return nil
						}
						mine, theirs := g.PlayerByIDForEffect(item.Controller), g.PlayerByIDForEffect(target)
						if mine == nil || theirs == nil || mine.Library == nil || theirs.Library == nil {
							return nil
						}
						if mine.Library.Size() > theirs.Library.Size() {
							return effects.DrawCards{N: 1}.Apply(ctx)
						}
						return effects.MillEachPlayerInTurn(ctx, ctx.Opponents(), effects.ConstantMill(5), game.KeyedTail{})
					}),
				effects.TargetPlayer("target opponent", effects.Opponent())),
		},
	})
}
