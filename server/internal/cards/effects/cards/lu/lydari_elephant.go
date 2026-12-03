package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Lydari Elephant — Creature — Elephant {4}{G}, */* (Astral, digital):
//
//	"As Lydari Elephant enters, choose two numbers from 3 to 7 at random.
//	 Lydari Elephant's power is equal to the first number chosen and its
//	 toughness equal to the second number chosen."
//
// Two separate draws from the keyed pick stream as it enters, each whole
// number from 3 to 7 equally likely (so the pair may repeat); they become its
// base power and toughness with no end but its leaving the battlefield (a new
// object, CR 400.7), as Molten Sentry's coin does. Counters and pumps apply on
// top as usual.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "af0b1bfd-9b19-4ea8-9a53-8c663d8e55ed",
		Name:         "Lydari Elephant",
		Completeness: effects.CompletenessFull,
		AsEnters: func(card *game.Card, ctx *effects.Context) error {
			power := effects.OldF092RandomBetween(ctx.Game, card.Controller, card.InstanceID, 3, 7)
			toughness := effects.OldF092RandomBetween(ctx.Game, card.Controller, card.InstanceID, 3, 7)
			ctx.Game.RegisterScopedEffectForEffect(card.InstanceID,
				[]game.AffectedObject{game.PinObject(card.InstanceID, card.EnteredBattlefieldAt)},
				game.SetBasePTMods(power, toughness),
				ctx.Game.PinnedTo(game.IndefiniteDuration(), card.InstanceID),
				"Lydari Elephant — power and toughness chosen at random")
			return nil
		},
	})
}
