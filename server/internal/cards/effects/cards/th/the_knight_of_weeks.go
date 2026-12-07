package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Knight of Weeks — Legendary Creature — Human Knight {W}, 1/1 (Unknown Event, S82 gap7 batch
// f267, #6479):
//
//	"Lifelink, vigilance, first strike
//	 At the beginning of your combat step and whenever another Knight enters the battlefield under
//	 your control, put a day counter on The Knight of Weeks.
//	 The Knight of Weeks gets +7/+7 for every seven day counters on it."
//
// The plan filed it under "real-world time" for the word "day"; a day counter is an ordinary counter
// of that name and has nothing to do with day and night (CR 726). "Your combat step" is the
// beginning of combat on your turn. The bonus is a layer 7c static in whole sevens of day counters.
//
// No simplification.
func init() {
	const label = "The Knight of Weeks — put a day counter on it"
	put := effects.Do(effects.CounterOnThis{Kind: "day", N: 1})
	effects.Register(effects.Spec{
		OracleID:        "6a78b0bb-968c-42c5-b36e-09a8eab85963",
		Name:            "The Knight of Weeks",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"lifelink", "vigilance", "first strike"},
		Static: []game.StaticAbility{{
			Label:     "The Knight of Weeks gets +7/+7 for every seven day counters on it.",
			Layer:     game.Layer7PT,
			SubLayer:  game.SubLayer7C_Modify,
			AppliesTo: effects.SelfOnly,
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, source *game.Card) {
				n := source.Counters["day"] / 7 * 7
				c.Power += n
				c.Toughness += n
			},
		}},
		Triggered: []game.TriggeredAbility{
			effects.AtBeginningOfYourCombat(label, put),
			effects.On(game.EventETB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.S82Mom09AnotherKnightEntered(ev, source, g)
			}, label, put),
		},
	})
}
