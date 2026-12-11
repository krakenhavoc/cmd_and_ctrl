package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Snap Judgment — Instant {4}{R} (Mystery Booster 2 playtest, #5465):
//
//	"The player who wins this game also wins the match. (A player may
//	 concede the game at any time. If the game ends while this spell is on
//	 the stack, it never resolves.)
//	 Cycling {1} ({1}, Discard this card: Draw a card.)"
//
// The match is the table's (game/match.go, ADR 0222 §3): resolving marks
// the game in play, and its winner then wins the match whatever the score
// (game.WinnerOfThisGameWinsTheMatchForEffect). At a table that plays no
// match (Commander), the game is the whole match (CR 100.6a), so its
// winner already wins it and the spell changes nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "941d06da-96e7-4926-b042-aa7b697326fb",
		Name:         "Snap Judgment",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			ctx.Game.WinnerOfThisGameWinsTheMatchForEffect()
			return nil
		},
		Activated: []effects.ActivatedAbility{effects.Cycling("{1}")},
	})
}
