package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ore Gorger — Creature — Spirit {3}{R}{R}, 3/1 (Champions of Kamigawa, S82 OLD
// gap batch d115, #5603):
//
//	"Whenever you cast a Spirit or Arcane spell, you may destroy target nonbasic
//	 land."
//
// Skyfire Kirin's shape: a targeted, optional trigger on a Spirit or Arcane spell
// you cast. The target is chosen as the trigger goes on the stack and re-checked as
// it resolves (CR 608.2b); the "may" is asked as it resolves (CR 603.5).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e5a9d34b-c7d4-4682-8e26-dd82e38ee84e",
		Name:         "Ore Gorger",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.Optional(effects.WheneverYouCast(effects.ChkB1SpiritOrArcane(), "Ore Gorger — you may destroy target nonbasic land",
				effects.DestroyFirstLegalTarget), "Ore Gorger — destroy the target nonbasic land?"),
				effects.TargetPermanent("target nonbasic land", effects.Land(), effects.NonbasicLand())),
		},
	})
}
