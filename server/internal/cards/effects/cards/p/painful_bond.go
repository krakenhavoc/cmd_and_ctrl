package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Painful Bond — Instant {1}{B} (Alchemy: Kamigawa, S82 GAP8 g008, #6479):
//
//	"Draw two cards, then nonland cards in your hand with mana value 3 or
//	 less perpetually gain 'When you cast this spell, you lose 1 life.'"
//
// The gained trigger is a bundle this card registers (ADR 0093), granted
// perpetually (S7-04): a spell on the stack has no layer pass, so it is
// harvested from the card's perpetual grants and resolves above the spell. The
// hand is read after the draw, so the two drawn cards gain it too.
//
// No simplification.
func init() {
	const key = "painful-bond/cast-lose-life"
	effects.Register(effects.Spec{
		OracleID:     "99bf33b5-a980-4c26-a97c-93e920450e15",
		Name:         "Painful Bond",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Draws: 2, Answers: game.AnswerValue},
		Grants:       []effects.AbilityGrant{effects.Gap8CastLoseLifeGrant(key, 1)},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if err := (effects.DrawCards{N: 2}).Apply(ctx); err != nil {
				return err
			}
			return effects.Gap8EachCardInHand(ctx, ctx.Controller(), func(c game.Card) bool {
				return !c.IsLand() && c.ManaValue() <= 3
			}, game.GrantAbilitiesMod(key))
		},
	})
}
