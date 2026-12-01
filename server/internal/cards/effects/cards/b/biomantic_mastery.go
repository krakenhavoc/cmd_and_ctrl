package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Biomantic Mastery — Sorcery {4}{G/U}{G/U}{G/U} (Commander 2015, S82 gap batch
// c012, #5546):
//
//	"Draw a card for each creature target player controls, then draw a card for
//	 each creature another target player controls."
//
// Two player targets, the second a different player (Cruel Entertainment's
// shape). Each count is read as the spell resolves (CR 608.2h): the first
// draw is complete before the second player's creatures are counted, and a
// player who is no longer a legal target has their clause skipped (CR
// 608.2b) while the other still resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c302d64b-8026-401a-a8dd-52cf01160046",
		Name:         "Biomantic Mastery",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Draws: 1},
		Targets:      effects.Clauses(effects.TargetPlayer("target player"), effects.Distinct(effects.TargetPlayer("another target player"))),
		OnResolve: effects.ResolveSteps(
			effects.Instruction(func(ctx *effects.Context) error { return biomanticDraw(ctx, 0) }),
			effects.Instruction(func(ctx *effects.Context) error { return biomanticDraw(ctx, 1) }),
		),
	})
}

// biomanticDraw is "draw a card for each creature target player controls": the
// controller draws, the count being the clause's player's creatures.
func biomanticDraw(ctx *effects.Context, slot int) error {
	t, ok := ctx.ClauseTarget(slot)
	if !ok || t.Kind != game.TargetPlayer {
		return nil
	}
	n := effects.CountControlled(ctx.Game, t.ID, func(c game.Card) bool { return c.IsCreature() })
	if n <= 0 {
		return nil
	}
	return effects.DrawCards{N: n}.Apply(ctx)
}
