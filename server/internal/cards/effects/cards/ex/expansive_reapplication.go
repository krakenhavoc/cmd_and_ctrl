package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Expansive Reapplication — Instant {X}{G}{U} (Alchemy: Secrets of
// Strixhaven, S82 GAP7 f206, #6479):
//
//	"X can't be 0.
//	 Counter target spell. Conjure a random creature card with mana value X
//	 onto the battlefield."
//
// The creature comes from the C2 catalog (S7-17, game/random_catalog_card.go).
// "X can't be 0" is Spec.XFloor. A target spell gone by resolution leaves the
// spell with no legal target, so it does nothing at all (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "48aca702-b74d-45a6-b92d-2f0f5cf9fa6f",
		Name:         "Expansive Reapplication",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		XMatters:     true,
		XFloor:       1,
		Targets:      effects.TargetSpell("target spell"),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			legal := ctx.LegalTargets()
			if len(legal) == 0 {
				return nil
			}
			if err := (effects.CounterTarget{StackID: legal[0].ID}).Apply(ctx); err != nil {
				return err
			}
			_, err := effects.ConjureRandomCardFor(ctx, ctx.Controller(), game.ZoneBattlefield, false, effects.RandomCreatureWithManaValue(ctx.X()))
			return err
		},
	})
}
