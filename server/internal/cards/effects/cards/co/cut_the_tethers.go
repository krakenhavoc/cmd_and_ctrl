package cardsco

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Cut the Tethers — Sorcery {2}{U}{U} (Champions of Kamigawa, S82 #5603):
//
//	"For each Spirit, return it to its owner's hand unless that player pays {3}."
//
// Every Spirit on the battlefield, whoever controls it, is asked once, as the
// spell resolves, of its OWNER ("that player" is the owner just named): the
// Spirits are fixed first (CR 611.2c reads the set as it resolves), then each
// owner is offered the {3} for each of theirs, and one who declines (or can't
// pay) gets that Spirit returned to their hand if it is still on the
// battlefield. "Spirit" is a word of the spell's text (CR 612.2).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9af9b8de-eff6-48da-979b-4125e7965a11",
		Name:         "Cut the Tethers",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			spirit := ctx.TextSubtype("Spirit")
			var spirits []game.Card
			for _, c := range ctx.Game.BattlefieldCardsForEffect() {
				if c.HasSubtypeWord(spirit) {
					spirits = append(spirits, c)
				}
			}
			for _, c := range spirits {
				if err := (effects.PayUnless{
					Chooser:  c.Owner,
					Cost:     "{3}",
					Question: "Cut the Tethers — pay {3} to keep " + c.PublicName() + " on the battlefield? (Otherwise it returns to your hand)",
					Else:     cutTheTethersReturn,
					Carry:    []uuid.UUID{c.InstanceID},
				}).Apply(ctx); err != nil {
					return err
				}
			}
			return nil
		},
	})
}

// cutTheTethersReturn is the decline: the Spirit goes to its owner's hand if
// it is still on the battlefield. An on-disk key: never renamed, never reused.
var cutTheTethersReturn = effects.PayUnlessElse("pay-unless/s82-old-d108-cut-the-tethers", func(ctx *effects.Context, r game.PayUnlessAnswer) error {
	id := effects.CarriedID(r.Carry, 0)
	if id == uuid.Nil || !effects.OnBattlefield(ctx.Game, id) {
		return nil
	}
	return effects.BounceToHand{Target: id}.Apply(ctx)
})
