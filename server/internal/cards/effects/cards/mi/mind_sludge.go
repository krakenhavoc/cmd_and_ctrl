package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mind Sludge — Sorcery {4}{B} (Zendikar, #5583):
//
//	"Target player discards a card for each Swamp you control."
//
// The Swamps are counted as Mind Sludge resolves (CR 608.2h), the target
// chooses what to discard (CR 701.9a), and "Swamp" is a word of the card's
// text (CR 612.2). No Swamp, no discard.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "86e64a29-6ed1-451b-a114-f74341322eeb",
		Name:         "Mind Sludge",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{NeedsLandTypes: "Swamp"},
		Targets:      effects.TargetPlayer("target player"),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if len(item.Targets) == 0 || item.Targets[0].Kind != game.TargetPlayer {
				return nil
			}
			n := effects.SwampsControlledBy(ctx.Game, ctx.Controller(), ctx.TextSubtype("Swamp"))
			if n <= 0 {
				return nil
			}
			ctx.Game.QueueDiscardChoiceForEffect(game.DiscardPrompt{
				Player: item.Targets[0].ID,
				Source: item.SourceCardID,
				N:      n,
			})
			return nil
		},
	})
}
