package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// The Water Maro — Legendary Creature — Elemental {1}{W}{U}{G}, */* (Unknown Event,
// S82 gap7 f166, #6479):
//
//	"When you cast The Water Maro, create a token that's a copy of it, except the
//	 copy isn't legendary.
//	 The Water Maro's power and toughness are each equal to the number of
//	 permanents you control that are tokens and/or have the word "Maro" in the
//	 name."
//
// The cast trigger is Osgood's: it fires while the spell is on the stack and the
// token copy is made from the spell's values without the Legendary supertype
// (CR 707.2). The size is a characteristic-defining ability (CR 604.3, layer 7a)
// counting each permanent once, whether it is a token, has the word in its name,
// or both; a word is whole, so "Maroon" does not count.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4efc68ba-6366-4e3c-8539-4cde0cc45e82",
		Name:         "The Water Maro",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 1},
		Static: []game.StaticAbility{{
			Label:     "The Water Maro's power and toughness are each equal to the number of permanents you control that are tokens and/or have the word \"Maro\" in the name.",
			Layer:     game.Layer7PT,
			SubLayer:  game.SubLayer7A_CDA,
			AppliesTo: effects.SelfOnly,
			Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
				n := effects.PermanentsYouControlThatAreTokensOrNamedWord(g, source, "Maro")
				c.Power, c.Toughness = n, n
			},
		}},
		Triggered: []game.TriggeredAbility{
			effects.WhenYouCastThisSpell("The Water Maro — create a token that's a copy of it, except it isn't legendary",
				effects.CreateNonlegendaryTokenCopyOfThisSpell),
		},
	})
}
