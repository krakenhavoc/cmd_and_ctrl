package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Hold the Line — Instant {1}{W}{W} (Duel Decks: Ajani vs. Nicol Bolas, S82 gap
// batch c014, #5555):
//
//	"Blocking creatures get +7/+7 until end of turn."
//
// Rally's pump on blockers: every blocking creature, whoever controls it, as it
// resolves (CR 611.2c). Outside combat nothing is blocking, so it does nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1ff55bbd-cde2-4fe9-a129-16790831d665",
		Name:         "Hold the Line",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerPump},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.BoostUntilEOT{Match: effects.BlockingCreature(), Power: 7, Toughness: 7, Label: "Hold the Line — blocking creatures get +7/+7"}.Apply(ctx)
		},
	})
}
