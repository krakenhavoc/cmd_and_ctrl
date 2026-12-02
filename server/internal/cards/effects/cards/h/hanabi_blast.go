package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Hanabi Blast — Instant {1}{R}{R} (Champions of Kamigawa, #5603):
//
//	"Hanabi Blast deals 2 damage to any target. Return Hanabi Blast to its
//	 owner's hand, then discard a card at random."
//
// The return is an instruction of the spell's own resolution, not its exit:
// the card is in the hand before the random discard is made, so the discard
// may take Hanabi Blast itself (game.ReturnResolvingSpellToHandNowKeyedForEffect).
// The discard is the controller's ("discard a card at random", CR 701.9b).
// With its one target illegal the spell does nothing at all (CR 608.2b) and
// goes to the graveyard. Flashed back, it is exiled instead of returned
// (CR 702.34a), and the discard still happens.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8e47b355-98fe-452a-a81e-b901c1f2cb6f",
		Name:         "Hanabi Blast",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetAny(),
		Purpose:      game.Purpose{Targets: game.ForTargets(effects.DamageToTarget(0, 2)), Answers: game.AnswerRemove},
		OnResolve: effects.ResolveSteps(
			// The return waits for a prompt the damage may ask (CR 608.2c).
			effects.Instruction(func(ctx *effects.Context) error { return effects.DamageToFirstTargetStep(2)(ctx.Item, ctx) }),
			effects.Instruction(func(ctx *effects.Context) error {
				return ctx.Game.ReturnResolvingSpellToHandNowKeyedForEffect(ctx.Source(),
					game.KeyedTail{Ref: effects.ThenDiscardAtRandom, Player: ctx.Controller(), N: 1})
			}),
		),
	})
}
