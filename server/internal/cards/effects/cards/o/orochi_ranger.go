package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Orochi Ranger — Creature — Snake Warrior Ranger {1}{G}, 2/1 (Champions of
// Kamigawa, S82 OLD gap batch d115, #5603):
//
//	"Whenever this creature deals combat damage to a creature, tap that creature
//	 and it doesn't untap during its controller's next untap step."
//
// Matsu-Tribe Birdstalker's trigger (B583WhenThisDealsCombatDamageToACreatureTapFreeze).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6119fe8e-e7e2-4cc1-a44d-fe95a230db80",
		Name:         "Orochi Ranger",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.B583WhenThisDealsCombatDamageToACreatureTapFreeze("Orochi Ranger — tap the creature it dealt combat damage to; it doesn't untap during its controller's next untap step"),
		},
	})
}
