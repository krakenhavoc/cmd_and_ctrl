package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Kashi-Tribe Reaver — Creature — Snake Warrior {3}{G}, 3/2 (Champions of
// Kamigawa, #5603):
//
//	"Whenever this creature deals combat damage to a creature, tap that
//	 creature and it doesn't untap during its controller's next untap step.
//	 {1}{G}: Regenerate this creature."
//
// Kashi-Tribe Warriors' trigger beside the common "{cost}: Regenerate this
// creature" row (LrwB1RegenerateThisRow, CR 701.19a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e602f06e-64ff-4d1b-813c-6612ee514ea6",
		Name:         "Kashi-Tribe Reaver",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.B583WhenThisDealsCombatDamageToACreatureTapFreeze("Kashi-Tribe Reaver — tap the creature it dealt combat damage to; it doesn't untap during its controller's next untap step"),
		},
		Activated: []effects.ActivatedAbility{effects.LrwB1RegenerateThisRow("{1}{G}")},
	})
}
