package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const skyscribingForecast = "Forecast — {2}{U}, Reveal this card from your hand: Each player draws a card."

// Skyscribing — Sorcery {X}{U}{U} (Commander 2013, S82 gap batch c016, #5560):
//
//	"Each player draws X cards.
//	 Forecast — {2}{U}, Reveal this card from your hand: Each player draws a
//	 card. (Activate only during your upkeep and only once each turn.)"
//
// The spell is Minds Aglow's draw for every player still in the game, X read as
// it resolves. Forecast (CR 702.57a) is an activated ability that works from the
// hand (Piercing Rays's shape): the card is revealed as a cost and stays in the
// hand, and it is limited to your upkeep and once each turn, counted per object.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c3416e6c-ec46-410c-ab80-6e8fdb89f42d",
		Name:         "Skyscribing",
		Completeness: effects.CompletenessFull,
		XMatters:     true,
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.B05EachPlayerDraws(ctx.Game, ctx.Item, ctx.X())
		},
		Activated: []effects.ActivatedAbility{{
			Label:     skyscribingForecast,
			Purpose:   game.Purpose{Answers: game.AnswerValue, Draws: 1},
			Zones:     []game.ZoneKind{game.ZoneHand},
			Cost:      effects.Plus(effects.ManaCost("{2}{U}"), game.AbilityCost{RevealThis: true}),
			Condition: effects.AllConditions(effects.DuringYourUpkeep(), effects.OncePerTurnActivation(skyscribingForecast)),
			Effect:    effects.EachPlayerDrawsACard,
		}},
	})
}
