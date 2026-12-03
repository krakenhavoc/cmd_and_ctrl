package cardsr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Red Smothering Tithe — Enchantment {3}{R} (Unknown Event, S82 gap7 f067,
// #6479):
//
//	"Whenever an opponent draws a card, that player may have this enchantment
//	 deal 2 damage to them. If the player doesn't, you create a Treasure
//	 token."
//
// Smothering Tithe's trigger (one per card drawn), with a yes/no put to the
// drawing player in place of a payment: yes has the enchantment deal 2 damage
// to them, no gives the Tithe's controller a Treasure. The keyed answer runs
// against the asking item, so the damage is dealt by the Tithe as it is and
// the Treasure goes to its controller.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "37b8c991-2a8c-4ef7-bdcd-f049dd45a17a",
		Name:         "Red Smothering Tithe",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{{
			Watches: []game.EventKind{game.EventDrawCard},
			AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return ev.Actor != uuid.Nil && ev.Actor != source.Controller
			},
			Key:     "Red Smothering Tithe — Treasure unless the drawer takes 2 damage",
			Purpose: game.Purpose{Tokens: 1},
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				return effects.MayChoice{
					Player:   ctx.Trigger().Event.Actor,
					Question: "Red Smothering Tithe — have it deal 2 damage to you? (If you don't, its controller creates a Treasure.)",
					YesLabel: "Take 2 damage",
					NoLabel:  "Give them a Treasure",
					Then:     redSmotheringTitheAnswer,
				}.Apply(ctx)
			},
		}},
	})
}

// redSmotheringTitheAnswer is the drawer's answer, an on-disk key: yes deals
// 2 damage from the enchantment to the drawer, no creates the Treasure for the
// enchantment's controller.
var redSmotheringTitheAnswer = effects.MayYesNo("confirm/red-smothering-tithe-damage-or-treasure",
	func(ctx *effects.Context, r game.ConfirmAnswer) error {
		return effects.DealDamage{Source: ctx.Source(), Target: r.Chooser, Amount: 2}.Apply(ctx)
	},
	func(ctx *effects.Context, _ game.ConfirmAnswer) error {
		return effects.CreateToken{Controller: ctx.Controller(), Template: effects.TreasureToken(), N: 1}.Apply(ctx)
	})
