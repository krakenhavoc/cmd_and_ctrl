package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

const prideOfTheCloudsForecast = "Forecast — {2}{W}{U}, Reveal this creature from your hand: Create a 1/1 white and blue Bird creature token with flying."

// Pride of the Clouds — Creature — Elemental Cat {W}{U}, 1/1 (Dissension, S82
// gap batch d073, #5598):
//
//	"Flying
//	 This creature gets +1/+1 for each other creature on the battlefield with
//	 flying.
//	 Forecast — {2}{W}{U}, Reveal this creature from your hand: Create a 1/1
//	 white and blue Bird creature token with flying. (Activate only during
//	 your upkeep and only once each turn.)"
//
// The bonus is Radiant, Archangel's layer 7c static (every other flyer on the
// battlefield, whoever controls it, read live). Forecast (CR 702.57a) works
// from the hand (Skyscribing's shape); the Bird is Dovescape's token row, and
// it counts for the next Pride on the battlefield.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "7d595158-73a8-4ebf-aac5-0b5193cef9b7",
		Name:            "Pride of the Clouds",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Static: []game.StaticAbility{{
			Label:     "This creature gets +1/+1 for each other creature on the battlefield with flying.",
			Layer:     game.Layer7PT,
			SubLayer:  game.SubLayer7C_Modify,
			AppliesTo: effects.SelfOnly,
			Apply: func(c *game.Characteristic, self *game.Card, g *game.Game, _ *game.Card) {
				n := effects.RadiantOtherFlyers(g, self)
				c.Power += n
				c.Toughness += n
			},
		}},
		Activated: []effects.ActivatedAbility{{
			Label:     prideOfTheCloudsForecast,
			Purpose:   game.Purpose{Answers: game.AnswerValue},
			Zones:     []game.ZoneKind{game.ZoneHand},
			Cost:      effects.Plus(effects.ManaCost("{2}{W}{U}"), game.AbilityCost{RevealThis: true}),
			Condition: effects.AllConditions(effects.DuringYourUpkeep(), effects.OncePerTurnActivation(prideOfTheCloudsForecast)),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.CreateToken{Template: effects.TokenCard("1/1 white and blue Bird with flying"), N: 1}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}
