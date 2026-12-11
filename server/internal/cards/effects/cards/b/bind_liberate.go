package cardsb

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Bind // Liberate — Instant // Instant, split {1}{G} // {1}{W} (Mystery
// Booster 2 playtest, S82 gap7 f037, #6479):
//
//	Bind: "Counter target activated ability. (Mana abilities can't be
//	       targeted.) Draw a card."
//	Liberate: "Exile target creature you control. Return that card to the
//	           battlefield under its owner's control at the beginning of the
//	           next end step."
//
// A split card registers its halves as faces: Bind under the bare oracle ID,
// Liberate under "<oracle>#1" (Dead // Gone's shape). The halves are the
// Invasion cards of the same names, word for word: Bind counters an
// activated ability (a triggered one is no legal target; a mana ability never
// uses the stack) and draws only if the target was still legal as it resolved;
// Liberate is Baboon Spirit's delayed blink.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ff7c12dd-1a1a-417a-b08a-d1346430858e",
		Name:         "Bind",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Draws: 1, Answers: game.AnswerRemove},
		Targets: effects.AbilityOnStack("target activated ability", func(_ *game.Game, _ uuid.UUID, item *game.StackItem) bool {
			return item.Kind == game.StackItemActivated
		}),
		OnResolve: effects.OldD119CounterActivatedAbilityThenDraw,
	})
	effects.Register(effects.Spec{
		OracleID:     "ff7c12dd-1a1a-417a-b08a-d1346430858e#1",
		Name:         "Liberate",
		Purpose:      game.Purpose{Answers: game.AnswerSurvive},
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature you control", effects.YouControl()),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.ExileTargetsThenScheduleReturn(ctx, "Liberate — return the exiled creature")
		},
	})
}
