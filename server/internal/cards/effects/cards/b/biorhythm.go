package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Biorhythm — Sorcery {6}{G}{G} (Onslaught, #5610):
//
//	"Each player's life total becomes the number of creatures they control."
//
// Every player's creature count is read first, then each life total is set as a
// gain or loss of the difference (CR 119.5), so "can't gain life" leaves a
// player where they were. A player at zero creatures goes to 0 and loses to the
// state-based action (CR 704.5a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "447de961-106c-4189-83ce-ca63d487e1cd",
		Name:         "Biorhythm",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.OldD039EachPlayersLifeBecomesTheirCreatureCount(ctx)
		},
	})
}
