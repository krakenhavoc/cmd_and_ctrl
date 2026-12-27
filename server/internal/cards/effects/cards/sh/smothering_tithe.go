package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Smothering Tithe — Enchantment for {3}{W}:
//
//	"Whenever an opponent draws a card, that player may pay {2}. If
//	the player doesn't, you create a Treasure token."
//
// S19 sub-PR 6: an opponent-draws trigger. EventDrawCard fires once
// per card drawn with the drawing player in Actor, so "draw three"
// puts three Tithe triggers on the stack and asks three times —
// which is what the card does in paper. The trigger resolves into a
// PayUnless prompt for the drawer; declining hands the Tithe's
// controller a Treasure.
//
// No simplification remains. The Treasure's "{T}, Sacrifice this
// artifact: Add one mana of any color" went live in S21 sub-PR 1 —
// TreasureToken carries it on Card.ManaAbilities, which
// ManaAbilitiesForCard prefers over the catalog (a token has no
// oracle ID to look up). The note here claiming it was inert
// outlived the fix; corrected in the #338 sweep.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "153376c9-dffd-458c-8ce3-a4c8269bc4e9",
		Name:         "Smothering Tithe",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{{
			Watches: []game.EventKind{game.EventDrawCard},
			AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.ActorIsAnOpponent(ev, source, g)
			},
			Key: "Smothering Tithe — Treasure unless drawer pays {2}",
			// What a decline gives the Tithe's controller (ADR 0126 §6):
			// the Treasure a tax-paying bot weighs (ADR 0136, 2026-10-09).
			// #6595: and it fires once for each card an opponent draws.
			Purpose: game.Purpose{Fires: game.FiresOpponentDraw, Tokens: 1},
			// #8736: a fixed {2} the drawer decides, and a Treasure for
			// you on a decline, which the trigger-order check reads
			// beside the other items of a batch (owner, 2026-12-27).
			ManaTax: game.ManaTax{Mana: "{2}", Treasures: 1},
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				return effects.PayUnless{
					Chooser:  ctx.Trigger().Event.Actor,
					Cost:     "{2}",
					Question: "Smothering Tithe — pay {2}?",
					Else:     SmotheringTitheDecline,
				}.Apply(ctx)
			},
		}},
	})
}

// smotheringTitheDecline is the Treasure once the tax is not paid, keyed
// (#4256): a table waiting on the payer is a restore point.
var SmotheringTitheDecline = effects.PayUnlessElse("pay-unless/smothering-tithe-treasure", func(ctx *effects.Context, _ game.PayUnlessAnswer) error {
	return effects.CreateToken{
		Controller: ctx.Controller(),
		Template:   effects.TreasureToken(),
		N:          1,
	}.Apply(ctx)
})
