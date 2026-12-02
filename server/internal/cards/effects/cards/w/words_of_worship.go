package cardsw

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Words of Worship — Enchantment {2}{W} (Onslaught, #5610):
//
//	"{1}: The next time you would draw a card this turn, you gain 5 life
//	 instead."
//
// Aladdin's Lamp's one-shot draw replacement (ModNextDrawInstead), here with a
// fixed body: the draw is cancelled (CR 614.6), so no "whenever you draw" sees
// it, and its controller gains 5 life. Each payment sets one replacement, and a
// draw spends one.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f1fad5ab-d087-4912-b1b9-42733fa34707",
		Name:         "Words of Worship",
		Completeness: effects.CompletenessFull,
		Activated:    []effects.ActivatedAbility{effects.OldD055WordsAbility("you gain 5 life", wordsOfWorshipBody)},
	})
}

// wordsOfWorshipBody is the replacement's body. An on-disk key.
var wordsOfWorshipBody = game.RegisterNextDrawBody("old-d055/words-of-worship", func(g *game.Game, drawer, source uuid.UUID, _ int, done game.DrawDone) error {
	if err := (effects.GainLife{Player: drawer, Amount: 5}).Apply(effects.KeyedContext(g, drawer, source)); err != nil {
		return err
	}
	return done.Run(g)
})
