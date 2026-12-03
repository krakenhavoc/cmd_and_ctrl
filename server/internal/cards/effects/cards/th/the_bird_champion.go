package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// The Bird Champion — {2}{G}{G}{U}{U} Legendary Creature — Bird Wizard 9/9
// (Unknown Event, S82 gap7 f072, #6479):
//
//	"Defender, flying
//	 At the beginning of your upkeep, create a 1/1 green and blue Bird creature
//	 token with flying for each Bird you control.
//	 As long as you control twelve or more Birds, you can't lose the game and
//	 opponents can't win the game."
//
// The token count is read as the trigger resolves; the game-end gates are
// Platinum Angel's, with a While that counts the Birds its controller controls
// through the layers (HasSubtypeWord, so a text change reaches the word).
//
// No simplification.
func init() {
	isBird := func(c game.Card) bool { return c.IsCreature() && c.HasSubtypeWord("Bird") }
	gates := effects.YouCantLoseOpponentsCantWin()
	for i := range gates {
		gates[i].While = func(g *game.Game, source game.Card) bool {
			return effects.CountControlled(g, source.Controller, isBird) >= 12
		}
	}
	effects.Register(effects.Spec{
		OracleID:        "d0b15417-9980-4b5f-bc4c-87ad278a878f",
		Name:            "The Bird Champion",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"defender", "flying"},
		Purpose:         game.Purpose{Tokens: 1, CreatureTokens: 1},
		GameEndGates:    gates,
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("The Bird Champion — create a 1/1 green and blue Bird with flying for each Bird you control",
				func(g *game.Game, item *game.StackItem) error {
					n := effects.CountControlled(g, item.Controller, isBird)
					if n <= 0 {
						return nil
					}
					return effects.CreateToken{Template: effects.TokenCard("1/1 green and blue Bird with flying"), N: n}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}
