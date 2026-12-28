package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Molten Sentry — Creature — Elemental {3}{R}, */* (Ravnica: City of Guilds, S82
// OLD batch 576, #5600):
//
//	"As this creature enters, flip a coin. If the coin comes up heads, this
//	 creature enters as a 5/2 creature with haste. If it comes up tails, this
//	 creature enters as a 2/5 creature with defender."
//
// The flip is the uncalled kind (CR 705.2: only the face matters; no one wins
// or loses it), made as the creature enters (CR 614.12) through Game.
// FlipCoinsForEffect, so a coin-flip rule (Krark's Thumb) applies. The result
// is written onto the permanent's copiable values (CR 208.2b, 613.2a,
// game/entry_form.go): counters and anthems apply on top, a permanent already
// on the battlefield that becomes a copy of the Sentry is what the Sentry is,
// and one that enters as a copy of it flips for itself.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "66742e88-88cd-4c89-b04b-806577fe5f67",
		Name:         "Molten Sentry",
		Completeness: effects.CompletenessFull,
		AsEnters: func(card *game.Card, ctx *effects.Context) error {
			faces, err := ctx.Game.FlipCoinsForEffect(game.RandomDraw{Player: card.Controller, Source: card.InstanceID}, 1)
			if err != nil || len(faces) != 1 {
				return err
			}
			form := game.EntryForm{SetsPT: true, Power: 2, Toughness: 5, Keywords: []string{"defender"}}
			if faces[0] {
				form = game.EntryForm{SetsPT: true, Power: 5, Toughness: 2, Keywords: []string{"haste"}}
			}
			ctx.Game.BecomeEntryFormForEffect(card.InstanceID, form)
			return nil
		},
	})
}
