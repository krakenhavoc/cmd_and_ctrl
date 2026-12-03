package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Aardwolf's Advantage — Sorcery {2}{R} (Unfinity, #6479 f158):
//
//	"Creatures you control get +2/+0 and gain alpha strike until end of turn.
//	 (A creature with alpha strike has first strike as long as it's blocking
//	 or being blocked by a creature that comes after it alphabetically.)"
//
// The creatures are those you control as it resolves (CR 611.2c). Alpha
// strike is the engine's keyword (game/alpha_strike.go): read once, as the
// first combat damage step's participants are taken.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4c445455-5b91-4c22-8b3b-8cff4e97f00a",
		Name:         "Aardwolf's Advantage",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerPump},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			mine := effects.And(effects.Creature(), effects.YouControl())
			if err := (effects.BoostUntilEOT{Match: mine, Power: 2, Label: "Aardwolf's Advantage — +2/+0 until end of turn"}).Apply(ctx); err != nil {
				return err
			}
			return effects.GrantKeywordUntilEOT{Match: mine, Keywords: []string{game.KeywordAlphaStrike}, Label: "Aardwolf's Advantage — alpha strike until end of turn"}.Apply(ctx)
		},
	})
}
