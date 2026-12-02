package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Guardian of Solitude — Creature — Spirit {1}{U}, 1/2 (Champions of
// Kamigawa, #5603):
//
//	"Whenever you cast a Spirit or Arcane spell, target creature gains flying
//	 until end of turn."
//
// The ki cycle's cast trigger (ChkB1SpiritOrArcane) with a target picked as the
// trigger goes on the stack; a creature that has left by resolution gets
// nothing (CR 608.2b), and the flying ends in the cleanup step (CR 514.2).
//
// No simplification.
func init() {
	const label = "Guardian of Solitude — target creature gains flying until end of turn"
	effects.Register(effects.Spec{
		OracleID:     "712ec339-ffa8-43bb-a826-a7b0f0120b1f",
		Name:         "Guardian of Solitude",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverYouCast(effects.ChkB1SpiritOrArcane(), label, effects.S82OldB726TargetGainsKeywordUntilEOT("Guardian of Solitude", "flying")),
				effects.TargetCreature("target creature")),
		},
	})
}
