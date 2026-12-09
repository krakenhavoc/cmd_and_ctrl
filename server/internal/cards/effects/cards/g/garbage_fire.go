package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Garbage Fire — Instant {2}{R} (Conspiracy: Take the Crown, #5540):
//
//	"Reveal this card as you draft it and note how many cards you've
//	 drafted this draft round, including this card.
//	 Garbage Fire deals damage to target creature equal to the highest
//	 number you noted for cards named Garbage Fire."
//
// The draft notes the count (internal/draft, #6102, CR 905.2b). The
// damage is the highest note of the spell's controller, read as it
// resolves (CR 608.2h); a target gone by then makes it fizzle (CR
// 608.2b). Outside a draft nothing was noted, so it deals no damage
// (#5724's blank value).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8ddbb63c-7f52-431b-bb82-e020b1c3749a",
		Name:         "Garbage Fire",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature"),
		Purpose:      effects.WithAnswers(effects.ForTargets(game.TargetPurpose{Slot: 0, Damage: 1}), game.AnswerRemove),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			id, ok := effects.B16FirstLegalTargetCard(ctx)
			if !ok {
				return nil
			}
			n := effects.DraftHighestNoted(ctx.Game, ctx.Controller(), "Garbage Fire")
			return effects.DealDamage{Source: ctx.Source(), Target: id, Amount: n}.Apply(ctx)
		},
	})
}
