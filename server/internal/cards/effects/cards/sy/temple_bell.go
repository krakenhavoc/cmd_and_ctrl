package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Temple Bell — Artifact {3} (EDHREC rank 1893):
//
//	"{T}: Each player draws a card."
//
// The group-hug rock, and the other half of the Mind Over Matter
// loop. One tap ability; every seated player draws, in APNAP order
// from the active player (b05EachPlayerDraws), so a table full of
// "whenever an opponent draws" triggers sees the draws in the
// printed order.
//
// The row declares EachPlayerDraws 1 (#7764): a bot prices each
// opponent's card as a gift beside its own, as Folio of Fancies' X.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "fc8032e9-c83a-4cf9-92e1-b1d2d9642695",
		Name:         "Temple Bell",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Each player draws a card",
			Purpose: game.Purpose{Answers: game.AnswerValue, EachPlayerDraws: 1},
			Cost:    effects.TapCost(),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.B05EachPlayerDraws(g, item, 1)
			},
		}},
	})
}
