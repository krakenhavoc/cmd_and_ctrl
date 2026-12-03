package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// More of That Strange Oil... — Instant {2}{U} (Unknown Event playtest, gap7
// f063, #6479):
//
//	"Choose one —
//	 • It's Probably Nothing — Proliferate. Draw a card.
//	 • That Could Actually Be Dangerous — Counter target creature, artifact, or
//	   planeswalker spell. Scry 1."
//
// A modal spell whose first bullet is Brokers Confluence's proliferate (asked as
// it runs) then a card drawn, and whose second is No Escape's counter over a spell
// that is a creature, an artifact or a planeswalker, then a scry of one. The
// bullet names are flavour before the dash and are part of each mode's label.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2e7d04df-f754-43fe-b207-412d382e6a56",
		Name:         "More of That Strange Oil...",
		Completeness: effects.CompletenessFull,
		Modes: effects.ChooseOne(
			effects.ModeWithPurpose(effects.ModeDoing("It's Probably Nothing — Proliferate. Draw a card.", nil,
				func(_ *game.StackItem, ctx *effects.Context, _ int) error {
					if err := (effects.Proliferate{}).Apply(ctx); err != nil {
						return err
					}
					return effects.DrawCards{N: 1}.Apply(ctx)
				}), game.Purpose{Draws: 1}),
			effects.ModeWithPurpose(effects.ModeDoing("That Could Actually Be Dangerous — Counter target creature, artifact, or planeswalker spell. Scry 1.",
				effects.TargetSpell("target creature, artifact, or planeswalker spell", effects.Or(effects.Creature(), effects.Artifact(), effects.Planeswalker())),
				func(item *game.StackItem, ctx *effects.Context, occ int) error {
					if err := effects.CounterTheModesTarget(item, ctx, occ); err != nil {
						return err
					}
					return effects.Scry{N: 1}.Apply(ctx)
				}), game.Purpose{Answers: game.AnswerRemove, Scry: 1}),
		),
	})
}
