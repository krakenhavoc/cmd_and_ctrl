package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Dispersing Orb — Enchantment {3}{U}{U} (Onslaught):
//
//	"{3}{U}, Sacrifice a permanent: Return target permanent to its owner's
//	 hand."
//
// Barrin, Master Wizard's shape with a permanent target. The sacrificed
// permanent may be the target's own (the cost is paid first, so the target
// is then gone and the ability does nothing, CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "dabc4ba1-3f90-4cea-a737-d41537cce729",
		Name:         "Dispersing Orb",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{3}{U}, Sacrifice a permanent: Return target permanent to its owner's hand.",
			Purpose: game.Purpose{Answers: game.AnswerSacOutlet, RemovesByBounce: true},
			Cost:    effects.Plus(effects.ManaCost("{3}{U}"), effects.SacrificeAPermanent()),
			Targets: effects.TargetPermanent("target permanent"),
			Effect:  effects.BounceTheTargetToHand,
		}},
	})
}
