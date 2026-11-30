package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Serpent Generator — Artifact {6} (Legends, S82 OLD batch 867, #5639):
//
//	"{4}, {T}: Create a 1/1 colorless Snake artifact creature token. It has
//	 "Whenever this creature deals damage to a player, that player gets a
//	 poison counter.""
//
// The Snake is a catalog token template that carries the printed trigger
// (ADR 0083), shared with Pit Scorpion's body.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0e3a11f4-c880-4932-bc7e-7aea8a9472bc",
		Name:         "Serpent Generator",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{4}, {T}: Create a 1/1 colorless Snake artifact creature token. It has \"Whenever this creature deals damage to a player, that player gets a poison counter.\"",
			Purpose: game.Purpose{Answers: game.AnswerValue, Tokens: 1, CreatureTokens: 1},
			Cost:    effects.Plus(effects.ManaCost("{4}"), effects.TapCost()),
			Effect:  effects.Do(effects.CreateToken{Template: effects.OldB867SnakeToken(), N: 1}),
		}},
	})
}
