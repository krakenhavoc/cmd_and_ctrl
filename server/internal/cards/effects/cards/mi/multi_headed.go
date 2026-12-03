package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Multi-Headed — Creature — Hydra, +4/+4, no mana cost (Unstable, #6479
// f154):
//
//	"At the beginning of each end step, if you rolled a die this turn,
//	 Augment {4}{G} ({4}{G}, Reveal this card from your hand: Combine it
//	 with target host. Augment only as a sorcery.)"
//
// An augment card (S7-09, game/augment.go). The combined creature has +4/+4
// and this trigger condition with the host's enters effect, the intervening
// "if" checked as it triggers and as it resolves (CR 603.4).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:       "8c1ca49b-8161-44d0-b4fc-a26a37e10c4a",
		Name:           "Multi-Headed",
		Completeness:   effects.CompletenessFull,
		Activated:      []effects.ActivatedAbility{effects.Augment("{4}{G}")},
		AugmentTrigger: effects.F154AtEachEndStepIf(effects.CondF154YouRolledADieThisTurn{}),
		AugmentText:    "At the beginning of each end step, if you rolled a die this turn,",
	})
}
