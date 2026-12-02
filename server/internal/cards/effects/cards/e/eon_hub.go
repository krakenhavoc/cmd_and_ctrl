package cardse

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Eon Hub — Artifact {5} (Fifth Dawn, #5604):
//
//	"Players skip their upkeep steps."
//
// A pure cancel of every upkeep step's transition (Stasis's shape over the
// upkeep, CR 500.11): the step grants no priority and its triggers never
// fire.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "84342991-b925-4064-a88f-b6d60fd931e7",
		Name:         "Eon Hub",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{{
			Watches: []game.EventKind{game.EventStepTransition},
			AppliesTo: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) bool {
				return ev.Kind == game.RepEventStepTransition && ev.StepTransitionStep == game.StepUpkeep
			},
			Replace: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
				ev.Cancel()
				return nil
			},
			Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
				return src.Controller
			},
			PureCancel: true,
			Label:      "Players skip their upkeep steps",
		}},
	})
}
