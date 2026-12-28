package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Barrin — Vanguard (Vanguard series, hand +0, life +6):
//
//	"Sacrifice a permanent: Return target creature to its owner's hand."
//
// An activated ability of a vanguard, activated from its owner's command zone
// (CR 902.7, ADR 0232), at any time its owner has priority and as often as
// they can pay. Any permanent its owner controls pays the sacrifice, the
// target itself included (then the ability has no legal target left and does
// nothing, CR 608.2b). The sacrifice can be a creature, so the row declares
// itself a sacrifice outlet. No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "3ff4189b-e9c2-4139-b9ab-4cdbaa1ba886",
		Name:         "Barrin",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "Sacrifice a permanent: Return target creature to its owner's hand.",
			Zones:   effects.VanguardZone,
			Purpose: game.Purpose{Answers: game.AnswerSacOutlet, RemovesByBounce: true},
			Cost:    effects.SacrificeAPermanent(),
			Targets: effects.TargetCreature("target creature"),
			Effect:  effects.BounceTheTargetToHand,
		}},
	})
}
