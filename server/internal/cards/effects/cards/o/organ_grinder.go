package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Organ Grinder — Creature — Zombie {2}{B}, 3/1 (Torment, #5612):
//
//	"{T}, Exile three cards from your graveyard: Target player loses
//	 3 life."
//
// The tap and the three exiled cards are the cost (CR 602.2b); a
// graveyard of fewer than three can't pay it. The target player, if still
// legal as the ability resolves, loses 3 life.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a9f279a5-c35f-4703-a583-050f2dffb28e",
		Name:         "Organ Grinder",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}, Exile three cards from your graveyard: Target player loses 3 life.",
			Cost:    effects.Plus(effects.TapCost(), effects.ExileFromGraveyard(3, "three cards", nil)),
			Targets: effects.TargetPlayer("target player"),
			Purpose: effects.ForTargets(game.TargetPurpose{Slot: 0, LifeLoss: 3}),
			Effect:  effects.Do(effects.TargetPlayerLosesLife{N: 3}),
		}},
	})
}
