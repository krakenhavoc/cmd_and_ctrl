package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Titan's Revenge — Sorcery {X}{R}{R} (Morningtide, S82 OLD, #5592):
//
//	"Titan's Revenge deals X damage to any target. Clash with an opponent. If
//	 you win, return Titan's Revenge to its owner's hand. (Each clashing player
//	 reveals the top card of their library, then puts that card on their choice
//	 of the top or bottom. A player wins if their card had a greater mana value.)"
//
// The damage comes first and the clash after it, as printed. Winning marks the
// resolving spell to go to its owner's hand instead of its graveyard when it
// finishes (the clash prompts hold resolution open until then).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0a0be326-643f-449f-a7ff-13b5ae569f20",
		Name:         "Titan's Revenge",
		XMatters:     true,
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetAny(),
		Purpose:      effects.ForTargets(game.TargetPurpose{Slot: 0, DamageIsX: true}),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if len(item.Targets) == 0 {
				return nil
			}
			if err := (effects.DealDamage{Source: ctx.Source(), Target: item.Targets[0].ID, Amount: ctx.X()}).Apply(ctx); err != nil {
				return err
			}
			return effects.ClashWithAnOpponent{Then: ctx.ItemTail(titansRevengeClashed)}.Apply(ctx)
		},
	})
}

// titansRevengeClashed is "If you win, return Titan's Revenge to its owner's
// hand". An on-disk key: never renamed, never reused.
var titansRevengeClashed = effects.CardTail("then/s82-old-d061-titans-revenge-clashed", func(ctx *effects.Context, o game.TailOutcome) error {
	if effects.WonTheClash(o) {
		ctx.Game.ReturnResolvingSpellToHandForEffect(ctx.Source())
	}
	return nil
})
