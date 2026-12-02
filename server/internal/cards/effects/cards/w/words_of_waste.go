package cardsw

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Words of Waste — Enchantment {2}{B} (Onslaught, #5610):
//
//	"{1}: The next time you would draw a card this turn, each opponent
//	 discards a card instead."
//
// Words of Worship's one-shot draw replacement whose body is a run of discard
// prompts, one per opponent in turn order, each choosing their own card (CR
// 701.9a; an empty hand discards nothing). The replaced draw's handle rides the
// run's carry, so the draw is finished once the last discard has landed.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "3fe5cfcd-b25f-49d8-9f60-8b4c388a9c68",
		Name:         "Words of Waste",
		Completeness: effects.CompletenessFull,
		Activated:    []effects.ActivatedAbility{effects.OldD055WordsAbility("each opponent discards a card", wordsOfWasteBody)},
	})
}

// wordsOfWasteBody is the replacement's body. An on-disk key.
var wordsOfWasteBody = game.RegisterNextDrawBody("old-d055/words-of-waste", func(g *game.Game, drawer, source uuid.UUID, _ int, done game.DrawDone) error {
	return g.PlayersDiscardThenKeyedForEffect(effects.OpponentsInTurnOrder(g, drawer),
		game.DiscardPrompt{Source: source, N: 1},
		wordsOfWasteDiscarded, []uuid.UUID{done.Park(g)})
})

// wordsOfWasteDiscarded finishes the replaced draw once every opponent has
// discarded. An on-disk key.
var wordsOfWasteDiscarded = game.RegisterPromptRunThen("prompt-run/old-d055-words-of-waste", func(g *game.Game, r game.RunDone) error {
	return effects.OldD055FinishParkedDraw(g, r.Carry)
})
