package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Swinging Ship — Artifact — Attraction (Unfinity):
//
//	"Visit — After the first combat phase this turn, there's an
//	 additional combat phase. At the beginning of that combat, untap all
//	 creatures that attacked this turn."
//
// The added combat is spliced after the turn's first combat phase
// (AnchorNthCombatPhase, counted as CR 505.1b counts main phases; CR 500.8): the one still to come when the
// visit happens in the precombat main phase, the one in progress during
// combat, and nothing once the first has ended (no combat phase is added
// after it, as for World at War). The untap is a delayed trigger bound to
// that added combat (ADR 0188 Decision 5), so it fires at its beginning
// and at no other.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "65215f0d-d664-44ac-8c27-c4b5a1a01c11",
		Name:         "Swinging Ship",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Visit("Swinging Ship", effects.Do(effects.AddPhases{
				Anchor: game.PhaseAnchor{Kind: game.AnchorNthCombatPhase, N: 1},
				Kinds:  []game.PhaseKind{game.PhaseKindCombat},
				AtThatCombat: &effects.ScheduleDelayedTrigger{
					Label: "Swinging Ship — untap all creatures that attacked this turn",
					Body:  effects.UntapAttackersAtThatCombatBody,
				},
			})),
		},
	})
}
