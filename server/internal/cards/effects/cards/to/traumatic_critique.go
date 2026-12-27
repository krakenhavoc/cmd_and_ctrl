package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Traumatic Critique — Instant {X}{U}{R} (Secrets of Strixhaven, #4456):
//
//	"Traumatic Critique deals X damage to any target. Draw two cards,
//	 then discard a card."
//
// The damage is Stroke of Genius's X read off the announcement. The loot
// is Three Steps Ahead's (drawThenDiscard): the discard is asked once
// both cards are in hand, so a drawn card may be the one discarded, and
// it waits for any question the damage asked. With its only target gone
// the spell does not resolve at all (CR 608.2b), so it draws nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "06c1f8a4-4948-435b-ae98-b1276b57e958",
		Name:         "Traumatic Critique",
		Purpose:      game.Purpose{Answers: game.AnswerRemove, Targets: game.ForTargets(game.TargetPurpose{Slot: 0, DamageIsX: true})},
		Completeness: effects.CompletenessFull,
		XMatters:     true,
		Targets:      effects.TargetAny(),
		OnResolve: effects.ResolveSteps(
			effects.Instruction(func(ctx *effects.Context) error { return effects.CmdrB19DealXToTheTarget(ctx) }),
			effects.Instruction(func(ctx *effects.Context) error {
				return effects.DrawThenDiscard(ctx.Game, ctx.Controller(), ctx.Source(), 2, 1, "")
			}),
		),
	})
}
