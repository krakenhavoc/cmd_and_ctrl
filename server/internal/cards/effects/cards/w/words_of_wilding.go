package cardsw

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Words of Wilding — Enchantment {2}{G} (Onslaught, #5610):
//
//	"{1}: The next time you would draw a card this turn, create a 2/2 green
//	 Bear creature token instead."
//
// Words of Worship's one-shot draw replacement with a Bear token as its body:
// the draw is cancelled (CR 614.6) and the Enchantment's controller creates
// the token.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "888582df-4fe2-4d05-9b62-10c90aaa76f2",
		Name:         "Words of Wilding",
		Completeness: effects.CompletenessFull,
		Activated:    []effects.ActivatedAbility{effects.OldD055WordsAbility("create a 2/2 green Bear creature token", wordsOfWildingBody)},
	})
}

// wordsOfWildingBody is the replacement's body. An on-disk key.
var wordsOfWildingBody = game.RegisterNextDrawBody("old-d055/words-of-wilding", func(g *game.Game, drawer, source uuid.UUID, _ int, done game.DrawDone) error {
	ctx := effects.KeyedContext(g, drawer, source)
	if err := (effects.CreateToken{Template: effects.TokenCard("2/2 green Bear"), N: 1}).Apply(ctx); err != nil {
		return err
	}
	return done.Run(g)
})
