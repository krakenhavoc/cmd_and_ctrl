package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Spatula of the Ages — Artifact {4}:
//
//	"{4}, {T}, Sacrifice this artifact: You may put a silver-bordered or
//	 acorn permanent card from your hand onto the battlefield."
//
// Quicksilver Amulet's put, narrowed by the PRINTING of the card in
// hand (S82 seam S7-10): its border is silver (game.Card.PrintedSilverBordered)
// or it carries the acorn security stamp (game.Card.PrintedAcorn). The
// put is not a cast, so nothing about casting applies; "you may" lets the
// player decline, and PutFromHandOntoBattlefield drops nonpermanent cards.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6cb8a17e-3707-48ec-ae0c-d66cf912b9cd",
		Name:         "Spatula of the Ages",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{4}, {T}, Sacrifice this artifact: You may put a silver-bordered or acorn permanent card from your hand onto the battlefield.",
			Purpose: game.Purpose{Answers: game.AnswerMakesBlocker},
			Cost:    effects.Plus(effects.Plus(effects.ManaCost("{4}"), effects.TapCost()), effects.SacrificeThis()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.PutFromHandOntoBattlefield{
					Match:    effects.And(effects.Permanent(), effects.Or(effects.SilverBordered(), effects.AcornStamped())),
					Optional: true,
					Label:    "Spatula of the Ages — you may put a silver-bordered or acorn permanent card from your hand onto the battlefield",
				}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}
