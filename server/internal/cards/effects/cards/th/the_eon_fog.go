package cardsth

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Eon Fog — Plane — Equilor (Planechase Anthology):
//
//	"Players skip their untap steps.
//	 Whenever chaos ensues, untap all permanents you control."
//
// Stasis's skip-untap replacement (a pure cancel, so two of them never raise
// a CR 616 prompt), read from the face-up plane (CR 901.7).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a04d05ed-1b9b-4407-8780-c75c102a94dd",
		Name:         "The Eon Fog",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{{
			Watches: []game.EventKind{game.EventStepTransition},
			AppliesTo: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) bool {
				return ev.Kind == game.RepEventStepTransition && ev.StepTransitionStep == game.StepUntap
			},
			Replace: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
				ev.Cancel()
				return nil
			},
			Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
				return src.Controller
			},
			PureCancel: true,
			Label:      "The Eon Fog: skip untap step",
		}},
		Triggered: []game.TriggeredAbility{
			effects.WheneverChaosEnsues("The Eon Fog — untap all permanents you control",
				func(g *game.Game, item *game.StackItem) error {
					return effects.B16UntapAllYouControlMatching(effects.NewContext(g, item), item.Controller, func(game.Card) bool { return true })
				}),
		},
	})
}
