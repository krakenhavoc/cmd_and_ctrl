package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Kashi-Tribe Warriors — Creature — Snake Warrior {3}{G}{G}, 2/4 (Champions of
// Kamigawa, #5603):
//
//	"Whenever this creature deals combat damage to a creature, tap that
//	 creature and it doesn't untap during its controller's next untap step."
//
// Kashi-Tribe Elite's trigger (B583WhenThisDealsCombatDamageToACreatureTapFreeze):
// the creature it dealt combat damage to is tapped and then does not untap in
// its controller's next untap step.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4920492e-c210-4d99-ace9-184d65e697f5",
		Name:         "Kashi-Tribe Warriors",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.B583WhenThisDealsCombatDamageToACreatureTapFreeze("Kashi-Tribe Warriors — tap the creature it dealt combat damage to; it doesn't untap during its controller's next untap step"),
		},
	})
}
