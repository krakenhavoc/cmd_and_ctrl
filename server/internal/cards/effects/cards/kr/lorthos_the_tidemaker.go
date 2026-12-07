package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Lorthos, the Tidemaker — Legendary Creature — Octopus {5}{U}{U}{U}, 8/8
// (Marvel Universe, #4460):
//
//	"Whenever Lorthos attacks, you may pay {8}. If you do, tap up to eight
//	 target permanents. Those permanents don't untap during their
//	 controllers' next untap steps."
//
// The trigger is effects.LorthosAttackTrigger (lorthos.go), which the
// Lorthos token Map to Lorthos's Temple creates shares: the targets are
// chosen when the trigger goes on the stack (CR 603.3d), before anyone knows
// whether {8} will be paid, as printed; the paid branch taps whichever are
// still legal and freezes them through their controllers' next untap steps.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d9fd4ff3-5ada-40f4-b949-6fe65624a0c4",
		Name:         "Lorthos, the Tidemaker",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{effects.LorthosAttackTrigger()},
	})
}
