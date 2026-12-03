package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Record Store — Artifact — Contraption (Unstable, S82 GAP7 f149, #6479):
//
//	"Whenever you crank this Contraption, look at the top X cards of your
//	 library, where X is the number of artifacts you control. Put one of those
//	 cards into your hand and the rest on the bottom of your library in a
//	 random order."
//
// X is the artifacts you control as the trigger resolves, this Contraption
// included (CR 608.2h). The look is private; the card taken is not revealed
// (the card does not say so). "Put one" is mandatory: a library with
// something to take gives one card. X of 0, or an empty library, takes
// nothing.
//
// No simplification.
func init() {
	const label = "Record Store — look at the top X cards, put one into your hand and the rest on the bottom in a random order"
	effects.Register(effects.Spec{
		OracleID:     "a8b7ed04-5764-4790-9cc9-faf160cddd67",
		Name:         "Record Store",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouCrankThis("Record Store", func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				x := effects.CountYouControl(ctx, effects.Artifact())
				if x <= 0 {
					return nil
				}
				player := ctx.Controller()
				return effects.TakeFromLibraryToHand{
					Player: player,
					Cards:  g.LookAtTopOfLibraryForEffect(player, x),
					Max:    1,
					Label:  label,
					Key:    effects.TakeRestBottomRandom,
				}.Apply(ctx)
			}),
		},
	})
}
