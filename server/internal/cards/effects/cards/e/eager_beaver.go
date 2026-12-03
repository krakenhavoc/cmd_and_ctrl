package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Eager Beaver — Host Creature — Beaver {2}{G}, 3/2 (Unstable, #6479 f154):
//
//	"When this creature enters, you may untap target permanent."
//
// A host (S7-09, game/augment.go): the enters trigger is its host ability.
// The target is chosen as the trigger goes on the stack and re-checked as it
// resolves (CR 608.2b); the "may" is asked then.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "551023a7-9db3-4204-ac64-5847adbafe79",
		Name:         "Eager Beaver",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.HostETB(effects.Optional(effects.Targeting(effects.WhenThisEnters("Eager Beaver — you may untap target permanent", effects.UntapFirstLegalTarget),
				effects.TargetPermanent("target permanent")),
				"Eager Beaver — untap target permanent?")),
		},
	})
}
