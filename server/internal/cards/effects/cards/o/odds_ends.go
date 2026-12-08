package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Odds // Ends — split card {U}{R} // {3}{R}{W} (Dissension, S82 gap batch
// d073, #5598):
//
//	Odds (Instant): "Flip a coin. If it comes up heads, counter target
//	 instant or sorcery spell. If it comes up tails, copy that spell and you
//	 may choose new targets for the copy."
//	Ends (Instant): "Target player sacrifices two attacking creatures of
//	 their choice."
//
// Odds is the uncalled flip (Molten Sentry's Game.FlipCoinsForEffect, CR 705.2:
// only the face matters), so a coin-flip rule applies. Heads counters the
// target, tails copies it under Odds's controller with the CR 707.10c offer of
// new targets (Twincast's CmdrB21CopyTheTargetSpell). With the one target
// illegal the whole spell does nothing and flips nothing (CR 608.2b). Ends is
// Dispense Justice's edict with two: one run of two sacrifices, so a player
// with a single attacker sacrifices just that one, and the player chooses.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "82922f3a-a444-49cf-b136-f30a3c85f791",
		Name:         "Odds",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetInstantOrSorcerySpell("target instant or sorcery spell"),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if len(ctx.LegalTargets()) == 0 {
				return nil
			}
			return effects.FlipCoins{Prefer: effects.HeadsWanted(1), Then: oddsFlipped}.Apply(ctx)
		},
	})
	effects.Register(effects.Spec{
		OracleID:     "82922f3a-a444-49cf-b136-f30a3c85f791#1",
		Name:         "Ends",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Targets:      effects.TargetPlayer("target player"),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			player, ok := effects.FirstLegalPlayerTarget(ctx)
			if !ok {
				return nil
			}
			ctx.Game.PlayerSacrificesNForEffect(ctx.Source(), player,
				effects.SacrificeSpec("an attacking creature", effects.And(effects.Creature(), effects.IsAttackingCreature())),
				"Ends — sacrifice an attacking creature", 2)
			return nil
		},
	})
}

// oddsFlipped is the rest of Odds: heads counters the spell, tails copies it.
// An on-disk key (S10-07: the flip can wait for a reflip).
var oddsFlipped = effects.CoinFacesTail("coin/odds-counter-or-copy", func(ctx *effects.Context, faces []bool, _ game.TailOutcome) error {
	if len(faces) != 1 {
		return nil
	}
	if faces[0] {
		return effects.CounterTheFirstLegalStackTarget(ctx)
	}
	return effects.CmdrB21CopyTheTargetSpell(ctx.Item, ctx)
})
