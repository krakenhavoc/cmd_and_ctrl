package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Suntail Squadron — Instant {2}{W}{W} (Alchemy):
//
//	"Conjure a card named Suntail Hawk into your hand. If you have fewer
//	 than seven cards in hand, repeat this process."
//
// The repeat is one resolution: conjure, then conjure again while the hand
// holds fewer than seven cards, so a hand of five ends at seven (CR 608.2c).
// Suntail Hawk is a real conjured card (ADR 0099 amendment 2026-11-24).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "82841366-dd4d-4c35-a6cd-35c7ba1b4461",
		Name:         "Suntail Squadron",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			for {
				if err := suntailConjure.Apply(ctx); err != nil {
					return err
				}
				p := ctx.Game.PlayerByIDForEffect(ctx.Controller())
				if p == nil || p.Hand == nil || p.Hand.Size() >= 7 {
					return nil
				}
			}
		},
	})
}

var suntailConjure = effects.CheckConjure("Suntail Squadron",
	effects.Conjure{Names: []string{"Suntail Hawk"}, Zone: game.ZoneHand})
