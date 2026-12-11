package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Wrong Turn — Instant {2}{U} (Commander Legends):
//
//	"Target opponent gains control of target creature. (If an attacking or
//	 blocking creature changes controllers, it's removed from combat.)"
//
// Harmless Offering's gift with any creature as the second target: the
// opponent gains control for good (CR 611.2a, an indefinite layer-2 effect)
// and can't refuse. With either target illegal on resolution nothing changes
// hands (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d1cfbbcc-4aee-4400-b5a8-18713829ae72",
		Name:         "Wrong Turn",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Targets: effects.Clauses(
			effects.TargetPlayer("target opponent", effects.Opponent()),
			effects.TargetCreature("target creature"),
		),
		OnResolve: effects.TargetOpponentGainsControlOfTargetCreature("Wrong Turn — target opponent gains control of it"),
	})
}
