package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Tombfire — Sorcery {B} (Odyssey, #5613):
//
//	"Target player exiles all cards with flashback from their graveyard."
//
// Bojuka Bog's exile of a graveyard, narrowed to the cards that have flashback
// (CR 702.34a), as the spell resolves, all together.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "37feb05b-1f69-4d0d-837c-592461a431e0",
		Name:         "Tombfire",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPlayer("target player"),
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return effects.OldD023Tombfire(ctx.Game, item)
		},
	})
}
