package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Rotted Ones, Lay Siege — Scheme (Archenemy: Nicol Bolas, GAP7 batch f221,
// seam S7-19, #6479):
//
//	"When you set this scheme in motion, for each opponent, create a 2/2
//	 black Zombie creature token that attacks that player each combat if
//	 able."
//
// One Zombie per opponent still in the game, each bound to its own opponent
// for as long as it stays on the battlefield (F221EachOpponentTokenAttacksThatPlayer).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5056d7df-aebf-4a2b-b782-05a630302759",
		Name:         "Rotted Ones, Lay Siege",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouSetThisSchemeInMotion("Rotted Ones, Lay Siege — for each opponent, create a 2/2 black Zombie that attacks that player each combat if able",
				func(g *game.Game, item *game.StackItem) error {
					return effects.F221EachOpponentTokenAttacksThatPlayer(effects.NewContext(g, item), effects.BlackZombieToken(), "Rotted Ones, Lay Siege")
				}),
		},
	})
}
