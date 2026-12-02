package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Horizon Seed — Creature — Spirit {4}{W}, 2/1 (Champions of Kamigawa, #5603):
//
//	"Whenever you cast a Spirit or Arcane spell, regenerate target creature."
//
// The ki cycle's cast trigger (ChkB1SpiritOrArcane) with a regeneration
// shield on a creature picked as the trigger goes on the stack (CR 701.19a);
// a creature that has left by resolution gets nothing (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "3970e021-209d-41d3-9466-8b3ef9ab1a4c",
		Name:         "Horizon Seed",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverYouCast(effects.ChkB1SpiritOrArcane(), "Horizon Seed — regenerate target creature", effects.RegenerateTheTargetPermanent),
				effects.TargetCreature("target creature")),
		},
	})
}
