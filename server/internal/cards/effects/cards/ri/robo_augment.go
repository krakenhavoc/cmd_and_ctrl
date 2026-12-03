package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Robo- — Artifact Creature — Construct, +1/+1, no mana cost (Unstable,
// #6479 f155):
//
//	"At the beginning of each end step, if an artifact entered the
//	 battlefield under your control this turn,
//	 Augment {2} ({2}, Reveal this card from your hand: Combine it with
//	 target host. Augment only as a sorcery.)"
//
// An augment card (S7-09, game/augment.go). The combined creature is an
// artifact creature with +1/+1 and this trigger condition with the host's
// enters effect, the intervening "if" checked as it triggers and as it
// resolves (CR 603.4). Combining is not entering, so the augment card itself
// is never the artifact that entered.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:       "45f13c9d-cdbe-42c4-9563-cf539fe7e075",
		Name:           "Robo-",
		Completeness:   effects.CompletenessFull,
		Activated:      []effects.ActivatedAbility{effects.Augment("{2}")},
		AugmentTrigger: effects.F155AtEachEndStepIfAnArtifactEntered(),
		AugmentText:    "At the beginning of each end step, if an artifact entered the battlefield under your control this turn,",
	})
}
