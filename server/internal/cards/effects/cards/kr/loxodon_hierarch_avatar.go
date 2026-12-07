package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Loxodon Hierarch Avatar — Vanguard (MTGO Vanguard, hand +0, life +12):
//
//	"Sacrifice a permanent: Regenerate target creature you control."
//
// An activated ability of a vanguard, from its owner's command zone (CR
// 902.7, ADR 0232). The permanent is sacrificed as a cost (CR 701.21a) and
// the regeneration shield is set up on a creature the activator controls
// (CR 701.19a). No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "53d302d0-92b4-408f-a22a-6a17116e441b",
		Name:         "Loxodon Hierarch Avatar",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "Sacrifice a permanent: Regenerate target creature you control.",
			Zones:   effects.VanguardZone,
			Purpose: game.Purpose{Answers: game.AnswerSacOutlet | game.AnswerProtect},
			Cost:    effects.SacrificeAPermanent(),
			Targets: effects.TargetCreature("target creature you control", effects.YouControl()),
			Effect:  effects.RegenerateTheTargetPermanent,
		}},
	})
}
