package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Soul of Magma — Creature — Spirit {3}{R}{R}, 2/2 (Champions of Kamigawa, #5603):
//
//	"Whenever you cast a Spirit or Arcane spell, this creature deals 1 damage
//	 to target creature."
func init() {
	const label = "Soul of Magma — 1 damage to target creature"
	effects.Register(effects.Spec{
		OracleID:     "1566af29-bd7b-41bb-a589-499348fbd32c",
		Name:         "Soul of Magma",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverYouCast(effects.ChkB1SpiritOrArcane(), label, effects.DamageToFirstTarget(1)), effects.TargetCreature("target creature")),
		},
	})
}
