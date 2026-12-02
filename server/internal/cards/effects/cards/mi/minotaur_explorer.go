package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Minotaur Explorer — Creature — Minotaur Scout {1}{R}, 3/3 (Odyssey, S82 gap
// batch d017, #5613):
//
//	"When this creature enters, sacrifice it unless you discard a card at
//	 random."
//
// Balduvian Horde's trigger (OldD017SacrificeUnlessDiscardAtRandom): "unless
// you discard" is a payment you may make (CR 118.12a), and an empty hand
// cannot make it.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "22374ec2-61b3-46eb-82ed-93bbb42403c4",
		Name:         "Minotaur Explorer",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.OldD017SacrificeUnlessDiscardAtRandom("Minotaur Explorer — sacrifice it unless you discard a card at random"),
		},
	})
}
