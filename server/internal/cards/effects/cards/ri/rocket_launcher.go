package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Rocket Launcher — Artifact {4} (Antiquities, S82 OLD b885, #5640):
//
//	"{2}: This artifact deals 1 damage to any target. Destroy this artifact at the beginning of
//	 the next end step. Activate only if you've controlled this artifact continuously since the
//	 beginning of your most recent turn."
//
// The activation condition is read when it is activated (a Launcher that arrived after your most
// recent turn began can't fire, CR 602.5b); the destruction is a delayed trigger on the Launcher as it
// is when it resolves (CR 603.7, 400.7), so a Launcher that has gone by then is not destroyed twice.
// An illegal target takes the whole ability with it (CR 608.2b), the destruction included.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "11720db4-5b6b-49ba-bf31-4d944921d6f1",
		Name:         "Rocket Launcher",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label: "{2}: This artifact deals 1 damage to any target. Destroy this artifact at the beginning of the next end step. " +
				"Activate only if you've controlled this artifact continuously since the beginning of your most recent turn.",
			Cost:      effects.ManaCost("{2}"),
			Targets:   effects.TargetAny(),
			Purpose:   effects.ForTargets(effects.DamageToTarget(0, 1)),
			Condition: effects.OldB885ControlledSinceYourMostRecentTurnBegan(),
			Effect:    effects.OldB885SourceDealsDamageThenDestroyAtEndStep(1, "Rocket Launcher"),
		}},
	})
}
