package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// The Wise Sable — {4}{R}{G}{W} Legendary Creature — Elder Sable Judge 5/5
// (Unknown Event, GAP7 batch f275, #6479):
//
//	"Judge Call! — When The Wise Sable enters the battlefield, choose one of
//	 the following six cards at random: Blood Moon; Enraging Licid; Humility;
//	 Life and Limb; Opalescence; Yavimaya, Cradle of Growth. Create a token
//	 that's a copy of the chosen card. (One easy way to determine is to roll
//	 a D6.)"
//
// The reminder text's die is one way to draw; the keyed pick stream is the
// engine's (ADR 0054). Judge Call! is an ability word.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c0d27f3e-90a4-47f5-bace-9e91d7a05022",
		Name:         "The Wise Sable",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Judge Call! — choose one of six cards at random and create a token that's a copy of it",
				func(g *game.Game, item *game.StackItem) error {
					return effects.CreateTokenCopyOfRandomOneOf(effects.NewContext(g, item), []string{
						"94fac5fe-97d5-4c12-a80c-8efff9d853ae", // Blood Moon
						"5ec9f317-887a-4e08-a165-e7cf15eb071d", // Enraging Licid
						"ed7bdb3e-5c51-4547-9266-76a791e0b2b0", // Humility
						"d0d7250b-70d2-43f9-ae15-837227061ccb", // Life and Limb
						"59489b46-9d02-4f3c-bcd0-884e7605e9a5", // Opalescence
						"8dd5f5af-d2d8-4356-8617-8381081b930c", // Yavimaya, Cradle of Growth
					})
				}),
		},
	})
}
