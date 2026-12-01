package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Vesuvan Shapeshifter — Creature — Shapeshifter {3}{U}{U}, 0/0 (Time
// Spiral, S82, #5517):
//
//	"As this creature enters or is turned face up, you may choose another
//	 creature on the battlefield. If you do, until this creature is turned
//	 face down, it becomes a copy of that creature, except it has "At the
//	 beginning of your upkeep, you may turn this creature face down."
//	 Morph {1}{U}"
//
// As it enters: a copy-selector replacement (CopySelector.
// UntilTurnedFaceDown), so the copy lands as it enters and its entry
// triggers are the copied creature's. As it is turned face up: the S82
// game.FaceDownCast.AsTurnedFaceUpMayCopy, chosen with the special action
// (or asked, when an effect turns it up) and applied before "when this is
// turned face up" triggers look (CR 614.1e, 708.11). Either copy lasts
// until the permanent is turned face down (game.UntilTurnedFaceDown), and
// the copied values carry the granted upkeep ability (CR 707.9a), whose
// "turn this creature face down" is TurnFaceDownForEffect: the copy ends,
// and its morph {1}{U} can turn it up again to choose anew. Choosing
// nothing leaves a 0/0, as printed. Entering face down, it has no
// abilities and copies nothing (CR 708.2a).
//
// No simplification.
func init() {
	const grant = "vesuvan-shapeshifter/upkeep-turn-face-down"
	const text = "At the beginning of your upkeep, you may turn this creature face down."
	effects.Register(effects.Spec{
		OracleID:     "ec577886-fb25-455b-9c3d-5fd610959436",
		Name:         "Vesuvan Shapeshifter",
		Completeness: effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{
			effects.AsTurnedFaceUpMayCopy(effects.Morph("{1}{U}"), grant),
		},
		Replacements: []game.ReplacementEffect{
			effects.EntersAsCopyOfUntilTurnedFaceDown(
				"Vesuvan Shapeshifter",
				effects.AnyCreatureOnBattlefield,
				func(_ *game.ReplacementEvent, v *game.PrintedValues, _ *game.Game, _ *game.Card) {
					v.GrantAbility(grant)
				},
			),
		},
		Grants: []effects.AbilityGrant{{
			Key: grant,
			Triggered: []game.TriggeredAbility{
				effects.Optional(effects.AtYourUpkeep("Vesuvan Shapeshifter — you may turn this creature face down", func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					if ctx.IsNewSourceObject(item.SourceCardID) {
						return nil
					}
					g.TurnFaceDownForEffect(item.SourceCardID, item.SourceCardID)
					return nil
				}), "Vesuvan Shapeshifter — turn this creature face down?"),
			},
			Text: text,
		}},
	})
}
