package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Shambling Swarm — Creature — Horror {1}{B}{B}{B}, 3/3 (Torment, #5612):
//
//	"When this creature dies, distribute three -1/-1 counters among one,
//	 two, or three target creatures. For each -1/-1 counter you put on a
//	 creature this way, remove a -1/-1 counter from that creature at the
//	 beginning of the next end step."
//
// Ajani, Mentor of Heroes' divided counters on a dies trigger (CR 601.2d,
// 603.3d: each target at least one, the split announced as the trigger goes
// on the stack), then a delayed trigger per creature that got some, which
// removes as many -1/-1 counters at the beginning of the next end step from
// that same object (OldD007RemoveMinusOneCountersBody).
//
// No simplification.
func init() {
	const label = "Shambling Swarm — distribute three -1/-1 counters among one, two, or three target creatures"
	effects.Register(effects.Spec{
		OracleID:     "7807122e-917f-4a79-876e-d1c10f7a38ed",
		Name:         "Shambling Swarm",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenThisDies(label, effects.OldD007PutDividedMinusOneCountersUntilEndStep("Shambling Swarm — remove the -1/-1 counters it put on that creature")),
				effects.TargetCreature("one, two, or three target creatures").WithCount(1, 3).Dividing(effects.Divide(3))),
		},
	})
}
