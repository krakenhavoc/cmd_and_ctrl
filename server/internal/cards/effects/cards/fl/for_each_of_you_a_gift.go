package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// For Each of You, a Gift — Scheme (Archenemy: Nicol Bolas, GAP7 batch f223,
// seam S7-19, #6479):
//
//	"When you set this scheme in motion, for each opponent, create a 3/3 black
//	 Horror creature token that attacks that player each combat if able."
//
// One Horror per opponent still in the game, each bound to its own opponent for
// as long as it stays on the battlefield (F221EachOpponentTokenAttacksThatPlayer,
// Rotted Ones, Lay Siege's shape).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "75c9b8f1-6818-430f-865b-0148d9b5bebb",
		Name:         "For Each of You, a Gift",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouSetThisSchemeInMotion("For Each of You, a Gift — for each opponent, create a 3/3 black Horror that attacks that player each combat if able",
				func(g *game.Game, item *game.StackItem) error {
					return effects.F221EachOpponentTokenAttacksThatPlayer(effects.NewContext(g, item), effects.F221HorrorToken(), "For Each of You, a Gift")
				}),
		},
	})
}
