package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Matsu-Tribe Decoy — Creature — Snake Warrior {2}{G}, 1/3 (Champions of
// Kamigawa, S82 OLD gap batch d113, #5603):
//
//	"{2}{G}: Target creature blocks this creature this turn if able.
//	 Whenever this creature deals combat damage to a creature, tap that
//	 creature and it doesn't untap during its controller's next untap step."
//
// The activation is Tangle Angler's (S82OldB378TargetBlocksThis) and the
// trigger is Matsu-Tribe Birdstalker's.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "90d8020c-a3e4-4dee-9abf-25d80406b8ab",
		Name:         "Matsu-Tribe Decoy",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}{G}: Target creature blocks this creature this turn if able.",
			Cost:    effects.ManaCost("{2}{G}"),
			Targets: effects.TargetCreature("target creature"),
			Effect:  effects.S82OldB378TargetBlocksThis,
		}},
		Triggered: []game.TriggeredAbility{
			effects.B583WhenThisDealsCombatDamageToACreatureTapFreeze("Matsu-Tribe Decoy — tap the creature it dealt combat damage to; it doesn't untap during its controller's next untap step"),
		},
	})
}
