package cardspr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Pyramids — Artifact {6} (Arabian Nights, S82 second pass, #5641):
//
//	"{2}: Choose one —
//	 • Destroy target Aura attached to a land.
//	 • The next time target land would be destroyed this turn, remove all
//	   damage marked on it instead."
//
// The mode, and its target, are chosen as the ability is activated (CR
// 602.2b, 601.2b-c). The first mode is Savaen Elves' target and body. The
// second is a destruction-replacement record pinned to the land until
// cleanup and spent by its next destruction (game.ModNextDestroyRemovesDamage,
// CR 614.1a, 120.6): not a regeneration, so the land is not tapped and "can't
// be regenerated" does not stop it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "da2f0d16-3cb4-492d-8535-52a31dbae95e",
		Name:         "Pyramids",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}: Choose one — Destroy target Aura attached to a land; or the next time target land would be destroyed this turn, remove all damage marked on it instead.",
			Purpose: game.Purpose{Answers: game.AnswerRemove | game.AnswerSurvive},
			Cost:    effects.ManaCost("{2}"),
			Modes: effects.ChooseOne(
				effects.ModeDoing("Destroy target Aura attached to a land.",
					effects.TargetPermanent("target Aura attached to a land",
						effects.S82OldB862AuraAttachedTo(func(_ uuid.UUID, h game.Card) bool { return h.IsLand() })),
					func(item *game.StackItem, ctx *effects.Context, _ int) error {
						return effects.DestroyTheTargetPermanent(item, ctx)
					}),
				effects.ModeDoing("The next time target land would be destroyed this turn, remove all damage marked on it instead.",
					effects.TargetPermanent("target land", effects.Land()),
					func(item *game.StackItem, ctx *effects.Context, _ int) error {
						return effects.NextDestroyRemovesDamageOnTheTarget("Pyramids")(ctx.Game, item)
					}),
			),
		}},
	})
}
