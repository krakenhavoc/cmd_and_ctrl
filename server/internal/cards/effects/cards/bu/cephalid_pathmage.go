package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Cephalid Pathmage — Creature — Octopus Wizard {2}{U}, 1/2 (Legions, S82 gap
// batch d031, #5609):
//
//	"This creature can't be blocked.
//	 {T}, Sacrifice this creature: Target creature can't be blocked this turn."
//
// Aether Figment's static restriction and Amphin Pathmage's ability with the tap
// and sacrifice as the cost (CR 118.3, 701.21a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c5c5f3f4-42e3-4d60-b6b1-8411ac51ce4e",
		Name:         "Cephalid Pathmage",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{effects.RestrictSelf(game.CantBeBlocked)},
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}, Sacrifice this creature: Target creature can't be blocked this turn.",
			Purpose: effects.ForTargets(effects.CantBeBlockedUntilEOT(0, 0, 0)),
			Cost:    effects.Plus(effects.TapCost(), effects.SacrificeThis()),
			Targets: effects.TargetCreature("target creature"),
			Effect:  effects.TargetCantBeBlockedThisTurn("Cephalid Pathmage"),
		}},
	})
}
