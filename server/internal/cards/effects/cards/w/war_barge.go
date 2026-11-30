package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// War Barge — Artifact {4} (The Dark, S82 OLD b858, #5638):
//
//	"{3}: Target creature gains islandwalk until end of turn. When this artifact leaves the battlefield
//	 this turn, destroy that creature. A creature destroyed this way can't be regenerated."
//
// The delayed trigger (CR 603.7) is created as the ability resolves and watches this artifact for the
// rest of the turn, so it fires only if the artifact is the object that activated and leaves before
// the turn ends; each activation makes its own trigger. The creature is destroyed only if it is still
// the object that was targeted (CR 400.7), and regeneration can't save it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "fd57331f-1cfa-4f88-a925-fc171738c3c0",
		Name:         "War Barge",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{3}: Target creature gains islandwalk until end of turn. When this artifact leaves the battlefield this turn, destroy that creature. A creature destroyed this way can't be regenerated.",
			Purpose: effects.ForTargets(effects.BenefitUntilEOT(0, 0, 0, "islandwalk")),
			Cost:    effects.ManaCost("{3}"),
			Targets: effects.TargetCreature("target creature"),
			Effect:  effects.OldB858WarBarge,
		}},
	})
}
