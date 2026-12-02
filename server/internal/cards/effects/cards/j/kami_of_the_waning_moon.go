package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Kami of the Waning Moon — Creature — Spirit {2}{B}, 1/1 (Champions of
// Kamigawa, #5603):
//
//	"Flying
//	 Whenever you cast a Spirit or Arcane spell, target creature gains fear
//	 until end of turn."
//
// Guardian of Solitude's cast trigger with fear: the creature is chosen as the
// trigger goes on the stack, one that has left by resolution gets nothing
// (CR 608.2b), and the keyword ends in the cleanup step (CR 514.2).
//
// No simplification.
func init() {
	const label = "Kami of the Waning Moon — target creature gains fear until end of turn"
	effects.Register(effects.Spec{
		OracleID:        "c42e3df9-b9e1-4b36-bc9d-05351f87d707",
		Name:            "Kami of the Waning Moon",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverYouCast(effects.ChkB1SpiritOrArcane(), label, effects.S82OldB726TargetGainsKeywordUntilEOT("Kami of the Waning Moon", "fear")),
				effects.TargetCreature("target creature")),
		},
	})
}
