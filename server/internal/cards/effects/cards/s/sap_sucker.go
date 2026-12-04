package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Sap Sucker — Artifact — Contraption (Unstable, S82 GAP7 f149, #6479):
//
//	"Whenever you crank this Contraption, add {G}. Until end of turn, you
//	 don't lose this mana as steps and phases end."
//
// Savage Ventmaw's keep-until-end-of-turn mana.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "bc298113-393f-4bc4-acfc-ce1109d21305",
		Name:         "Sap Sucker",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouCrankThis("Sap Sucker", effects.Do(effects.AddMana{
				Produced: "{G}",
				Riders:   []game.ManaSpendRider{effects.KeepManaUntilEndOfTurn()},
			})),
		},
	})
}
