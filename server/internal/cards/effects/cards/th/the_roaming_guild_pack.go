package cardsth

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Roaming Guild Pack — Legendary Creature — Human {2}, 2/2 (Unknown
// Event playtest, S82 seam S8-13, #6479):
//
//	"The Roaming Guild Pack is all colors.
//	 Whenever you cast a spell that's exactly two colors, you may join that
//	 Ravnican guild. If you leave another guild this way, put two +1/+1
//	 counters on The Roaming Guild Pack.
//	 At the beginning of your upkeep you gain 2 life if you're in a white
//	 guild. Draw a card if you're in a blue guild. Each opponent loses 2 life
//	 if you're in a black guild. Create a 1/1 red Goblin creature token if
//	 you're in a red guild. You may play an additional land this turn if
//	 you're in a green guild."
//
// "Is all colors" is a characteristic-defining static in the colour layer
// (Transguild Courier's). A Ravnican guild is a pair of colours (the ten
// guilds are the ten pairs), so "that Ravnican guild" is the guild of the
// spell's two colours, read from the spell as the trigger resolves; a player
// is in at most one guild, and joining another leaves the first
// (game.JoinGuildForEffect, which answers the guild left). The join is a
// CR 603.5 "you may". The upkeep trigger reads the guild's two colours as it
// resolves and does each instruction whose colour the guild has, in printed
// order; with no guild it does nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7003d471-6ae8-46fa-b0a1-6b238b59f44f",
		Name:         "The Roaming Guild Pack",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{{
			Label:     "The Roaming Guild Pack is all colors.",
			Layer:     game.Layer5Color,
			AppliesTo: effects.SelfOnly,
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
				c.Colors = []string{"W", "U", "B", "R", "G"}
			},
		}},
		Triggered: []game.TriggeredAbility{
			effects.Optional(effects.WheneverYouCast(effects.ExactlyTwoColors(), "The Roaming Guild Pack — you may join that Ravnican guild",
				func(g *game.Game, item *game.StackItem) error {
					if item.Trigger == nil {
						return nil
					}
					spell, ok := g.LookupCardForEffect(item.Trigger.Event.CardID)
					if !ok {
						return nil
					}
					left, joined := g.JoinGuildForEffect(item.Controller, strings.Join(spell.EffectiveColors(), ""))
					if !joined || left == "" {
						return nil
					}
					return effects.CounterOnThis{Kind: game.CounterPlusOne, N: 2}.Apply(effects.NewContext(g, item))
				}), "The Roaming Guild Pack — join that Ravnican guild?"),
			effects.AtYourUpkeep("The Roaming Guild Pack — gain 2 life (white guild), draw a card (blue), each opponent loses 2 life (black), create a Goblin (red), play an additional land this turn (green)",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					you := item.Controller
					// Each colour word is read through the card's text, so a
					// text-changing effect reaches it (CR 612.2).
					steps := []struct {
						color string
						step  effects.Applier
					}{
						{ctx.TextColor("W"), effects.GainLife{Amount: 2}},
						{ctx.TextColor("U"), effects.DrawCards{N: 1}},
						{ctx.TextColor("B"), effects.EachOpponentLosesLife{N: 2}},
						{ctx.TextColor("R"), effects.CreateToken{Template: effects.TokenCard("1/1 red Goblin"), N: 1}},
					}
					for _, s := range steps {
						if g.InGuildOfColorForEffect(you, s.color) {
							if err := s.step.Apply(ctx); err != nil {
								return err
							}
						}
					}
					if g.InGuildOfColorForEffect(you, ctx.TextColor("G")) {
						g.GrantAdditionalLandPlayForEffect(you, 1)
					}
					return nil
				}),
		},
	})
}
