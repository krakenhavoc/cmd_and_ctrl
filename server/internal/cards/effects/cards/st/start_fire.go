package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Start // Fire — split card (Mystery Booster 2 playtest, S82 gap7 batch f042, #6479):
//
//	Start {2}{W} Instant: "Create two 1/1 white Warrior creature tokens with vigilance."
//	Fire {1}{R} Instant: "Fire deals 2 damage divided as you choose among one or two targets."
//
// Each half is an ADR 0034 face: Start under the bare oracle ID, Fire under "#1". Only one half
// can be cast (CR 709.3). Fire is Twin Bolt's division (CR 601.2d), the same body as the Apocalypse
// Fire's.
//
// No simplification.
func init() {
	const oracle = "48ba332b-36ce-4f1d-893c-a9ef77ffd482"
	effects.Register(effects.Spec{
		OracleID:     oracle,
		Name:         "Start",
		Completeness: effects.CompletenessFull,
		Purpose:      effects.WithAnswers(game.Purpose{Tokens: 2, CreatureTokens: 2}, game.AnswerMakesBlocker),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.CreateToken{Template: effects.TokenCard("1/1 white Warrior with vigilance"), N: 2}.Apply(ctx)
		},
	})
	effects.Register(effects.Spec{
		OracleID:     oracle + "#1",
		Name:         "Fire",
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetAny().WithCount(1, 2).Dividing(effects.Divide(2)),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.DealDividedDamage(ctx)
		},
	})
}
