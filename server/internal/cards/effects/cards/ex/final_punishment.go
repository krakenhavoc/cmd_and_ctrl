package cardsex

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Final Punishment — Sorcery {3}{B}{B} (Scourge, S82 older-set gap d028, #5608):
//
//	"Target player loses life equal to the damage already dealt to that player
//	 this turn."
//
// The player's damage tally for the turn (every source, combat or not) read as
// the spell resolves, so damage dealt earlier counts and nothing after does.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "74344ca9-b057-4864-a374-3b399389765f",
		Name:         "Final Punishment",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPlayer("target player"),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			target := effects.TargetedPlayer(ctx)
			if target == uuid.Nil {
				return nil
			}
			n := ctx.Game.DamageTakenThisTurn(target)
			if n <= 0 {
				return nil
			}
			return ctx.Game.ChangePlayerLifeForEffect(item.SourceCardID, target, -n)
		},
	})
}
