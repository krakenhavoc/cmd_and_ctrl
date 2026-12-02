package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Hearth Kami — Creature — Spirit {1}{R}, 2/1 (Champions of Kamigawa, #5603):
//
//	"{X}, Sacrifice this creature: Destroy target artifact with mana value X."
//
// An {X} activation with the target clause "with mana value X"
// (WithManaValueEqualsX): the X is announced with the cost, the Kami is
// sacrificed to pay it, and the artifact's mana value must equal X as the
// target is chosen and again as the ability resolves (CR 608.2b). A token's
// mana value is 0 (CR 202.3).
//
// X = 0 is a real move (a token is 0), so XMatters stays unset.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2496424b-2312-40d9-acbf-e22272d90bad",
		Name:         "Hearth Kami",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{X}, Sacrifice this creature: Destroy target artifact with mana value X.",
			Cost:    effects.Plus(effects.ManaCost("{X}"), effects.SacrificeThis()),
			Targets: effects.TargetPermanent("target artifact with mana value X", effects.Artifact()).WithManaValueEqualsX(),
			Effect:  effects.DestroyFirstLegalTarget,
		}},
	})
}
