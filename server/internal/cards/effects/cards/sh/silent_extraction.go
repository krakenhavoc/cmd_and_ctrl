package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Silent Extraction — Instant {G}{U} (Alchemy: Outlaws of Thunder Junction,
// S82 GAP7 batch f111, #6479):
//
//	"Choose target spell. Counter that spell unless its controller pays {2}.
//	 Threshold — If seven or more cards are in your graveyard, seek a
//	 creature card with the same mana value as the chosen spell."
//
// The payment question comes first; the walk waits for it (CR 608.2c). The
// threshold is read after it, as the spell resolves its last sentence, and
// the chosen spell's mana value is its card's (a spell that was countered
// is in its owner's graveyard). If the target is illegal the whole spell
// fizzles (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c1c3edf0-81a4-4d25-9bb1-7b8a078e6398",
		Name:         "Silent Extraction",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove, Tutors: 1},
		Targets:      effects.TargetSpell("target spell"),
		OnResolve: effects.ResolveSteps(
			effects.Instruction(func(ctx *effects.Context) error {
				targets := ctx.LegalTargets()
				if len(targets) == 0 {
					return nil
				}
				return effects.CounterUnlessPaid{
					StackID:  targets[0].ID,
					Cost:     "{2}",
					Question: "Silent Extraction — pay {2} or your spell is countered",
				}.Apply(ctx)
			}),
			effects.Instruction(func(ctx *effects.Context) error {
				targets := ctx.Item.Targets
				if len(targets) == 0 || effects.CardsInPlayerGraveyard(ctx.Game, ctx.Controller()) < 7 {
					return nil
				}
				mv := effects.SpellManaValueForEffect(ctx.Game, targets[0].ID)
				return effects.Seek{N: 1, Match: func(c game.Card) bool {
					return c.IsCreature() && c.ManaValue() == mv
				}}.Apply(ctx)
			}),
		),
	})
}
