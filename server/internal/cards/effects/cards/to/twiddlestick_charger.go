package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Twiddlestick Charger — Artifact — Contraption (Unstable, S82 GAP7 f150, #6479):
//
//	"Whenever you crank this Contraption, tap or untap target creature."
//
// The tap-or-untap choice is made as it resolves (Mind Over Matter's TapOrUntapPermanent); a target that has gone takes the clause with it (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a65fb7e7-a338-4006-877e-2efdecc125a7",
		Name:         "Twiddlestick Charger",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.TapsOrUntapsItsTargets(effects.Targeting(effects.WheneverYouCrankThis("Twiddlestick Charger", effects.B38TapOrUntapTarget("Twiddlestick Charger")), effects.TargetCreature("target creature"))),
		},
	})
}
