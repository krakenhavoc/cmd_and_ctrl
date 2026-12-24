package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Kindred Denial — Instant {2}{U}{U} (Alchemy: Innistrad, S82 GAP7 batch
// f109, #6479):
//
//	"Counter target spell. Seek a card with the same mana value as that
//	 spell."
//
// The spell's mana value is read before it is countered, off the card on
// the stack (CR 608.2h: last known information; a countered spell keeps
// the value it had). The seek happens whether or not the counter did
// anything, as long as the spell was still a legal target (a spell that
// can't be countered is still sought against); with no legal target the
// whole spell fizzles (CR 608.2b) and nothing is sought.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ea8a552d-c325-46ed-ae9b-f7f58a39e56a",
		Name:         "Kindred Denial",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove, Tutors: 1, Targets: game.ForTargets(effects.CountersTarget(0))},
		Targets:      effects.TargetSpell("target spell"),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			targets := ctx.LegalTargets()
			if len(targets) == 0 {
				return nil
			}
			mv := effects.SpellManaValueForEffect(ctx.Game, targets[0].ID)
			if err := (effects.CounterTarget{StackID: targets[0].ID}).Apply(ctx); err != nil {
				return err
			}
			return effects.Seek{N: 1, Match: effects.S82F109ManaValueIs(mv)}.Apply(ctx)
		},
	})
}
