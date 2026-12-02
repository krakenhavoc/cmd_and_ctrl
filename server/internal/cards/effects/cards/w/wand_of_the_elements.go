package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Wand of the Elements — Artifact {4} (Darksteel, S82 OLD gap batch d068, #5605):
//
//	"{T}, Sacrifice an Island: Create a 2/2 blue Elemental creature token with
//	 flying.
//	 {T}, Sacrifice a Mountain: Create a 3/3 red Elemental creature token."
//
// Two activated abilities paid with the tap and the sacrifice of a land of the named
// basic type (Valleymaker's cost shape), each making its own token. The tokens are
// the oracle text's (no token card was printed for this 2004 artifact).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b4931b44-815e-40b5-b239-682d350f3347",
		Name:         "Wand of the Elements",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{
			{
				Label:   "{T}, Sacrifice an Island: Create a 2/2 blue Elemental creature token with flying.",
				Purpose: game.Purpose{Tokens: 1, CreatureTokens: 1, Answers: game.AnswerMakesBlocker},
				Cost:    game.AbilityCost{Tap: true, SacrificeOther: effects.SacrificeSpec("an Island", effects.HasSubtype("Island"))},
				Effect: func(g *game.Game, item *game.StackItem) error {
					return effects.CreateToken{Controller: item.Controller, Template: effects.TokenCard("2/2 blue Elemental with flying"), N: 1}.Apply(effects.NewContext(g, item))
				},
			},
			{
				Label:   "{T}, Sacrifice a Mountain: Create a 3/3 red Elemental creature token.",
				Purpose: game.Purpose{Tokens: 1, CreatureTokens: 1, Answers: game.AnswerMakesBlocker},
				Cost:    game.AbilityCost{Tap: true, SacrificeOther: effects.SacrificeSpec("a Mountain", effects.HasSubtype("Mountain"))},
				Effect: func(g *game.Game, item *game.StackItem) error {
					return effects.CreateToken{Controller: item.Controller, Template: effects.TokenCard("3/3 red Elemental"), N: 1}.Apply(effects.NewContext(g, item))
				},
			},
		},
	})
}
