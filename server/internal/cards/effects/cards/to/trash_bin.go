package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Trash Bin — Artifact — Attraction (Unfinity):
//
//	"Visit — Mill two cards, then return a card at random from your
//	 graveyard to your hand. (To mill a card, a player puts the top card
//	 of their library into their graveyard.)"
//
// The two sentences are steps in printed order: the random card is drawn
// from the persisted pick stream (#744) over the graveyard as it is once
// the mill has settled, so one of the milled cards may be the one
// returned; an empty graveyard returns nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f104a6a2-1d98-48c7-90f8-eed94eab0ca0",
		Name:         "Trash Bin",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Visit("Trash Bin", effects.Do(
				effects.MillCards{N: 2},
				effects.Instruction(func(ctx *effects.Context) error {
					ids := effects.GraveyardIDs(ctx.Game, ctx.Controller(), nil)
					pick := ctx.Game.ChooseAtRandomForEffect(effects.RandomDraw(ctx), ids, 1)
					if len(pick) == 0 {
						return nil
					}
					return ctx.Game.ReturnFromGraveyardForEffect(pick[0], game.ZoneHand)
				}),
			)),
		},
	})
}
