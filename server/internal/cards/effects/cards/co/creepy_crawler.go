package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Creepy Crawler — Creature — Spider {3}{B}, 2/4 (Mystery Booster 2
// playtest, #5465):
//
//	"Menace, reach
//	 Whenever Creepy Crawler deals combat damage to a player who is afraid
//	 of you, that player discards a card and you draw a card. (An opponent
//	 is afraid of you if a Horror, Nightmare, enchantment, or face-down
//	 creature you control entered the battlefield or attacked them this
//	 turn.)"
//
// "Afraid of you" is game.AfraidOf, read off the turn's entry and attack
// tallies as the damage is dealt (the trigger condition). The effect is
// Dimir Cutpurse's: the damaged player discards, then you draw (CR 608.2c).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "def02469-f0da-45d1-805d-9eb68d405829",
		Name:            "Creepy Crawler",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"menace", "reach"},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventDealDamage,
				func(ev game.Event, source *game.Card, ch game.Characteristic, g *game.Game) bool {
					return effects.ThisDealtCombatDamageToAPlayer(ev, source, ch, g) && g.AfraidOf(ev.Target, source.Controller)
				},
				"Creepy Crawler — that player, who is afraid of you, discards a card and you draw a card",
				effects.Do(
					effects.Instruction(func(ctx *effects.Context) error {
						return effects.DiscardOne(ctx.Game, ctx.Item, ctx.Item.Trigger.Event.Target)
					}),
					effects.DrawCards{N: 1},
				)),
		},
	})
}
