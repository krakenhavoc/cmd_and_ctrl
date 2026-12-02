package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Cephalid Aristocrat — Creature — Octopus Noble {4}{U}, 3/3 (Torment, S82 gap
// d001, #5612):
//
//	"Whenever this creature becomes the target of a spell or ability, mill two
//	 cards."
//
// Skulking Ghost's watch on EventBecomesTarget, narrowed to the creature itself
// and open to a spell or ability of any controller; the controller mills.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7a0514d0-db8f-402d-abf1-cddda87405cf",
		Name:         "Cephalid Aristocrat",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventBecomesTarget, effects.Self, "Cephalid Aristocrat — mill two cards",
				effects.Do(effects.MillCards{N: 2})),
		},
	})
}
