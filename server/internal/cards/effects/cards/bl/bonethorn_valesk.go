package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Bonethorn Valesk — Creature — Beast {4}{R}, 4/2 (Scourge, S82 older-set gap
// d025, #5608):
//
//	"Whenever a permanent is turned face up, this creature deals 1 damage to
//	 any target."
//
// Atarka Efreet's one damage to any target, off Aphetto Runecaster's watch on
// any permanent turned face up.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "32bb6d53-3b9e-4f13-a17e-46b564afd366",
		Name:         "Bonethorn Valesk",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.Targeting(
				effects.On(game.EventTurnedFaceUp, effects.OldD025APermanentWasTurnedFaceUp,
					"Bonethorn Valesk — 1 damage to any target",
					effects.SourceDealsDamageToEachLegalTarget(1)), effects.TargetAny()),
				effects.ForTargets(effects.DamageToTarget(0, 1))),
		},
	})
}
