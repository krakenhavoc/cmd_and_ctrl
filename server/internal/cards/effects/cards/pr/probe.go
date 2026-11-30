package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Probe — Sorcery {2}{U} (Invasion, #5616):
//
//	"Kicker {1}{B}
//	 Draw three cards, then discard two cards. If this spell was kicked,
//	 target player discards two cards."
//
// The target exists only when the kicker was paid (CR 702.33d, 601.2c): the
// kicker declares the extra Target, as Rushing River's does, so an unkicked
// Probe has no target and a kicked one needs a player. The caster draws three
// and discards two of their choice first; the target then discards two cards
// of their own choice (CR 701.9). A target player that has gone is skipped
// (CR 608.2b).
//
// No simplification.
func init() {
	kicker := effects.Kicker("{1}{B}")
	kicker.Targets = effects.TargetPlayer("target player")
	effects.Register(effects.Spec{
		OracleID:      "f8d227b6-1627-4ea1-b815-887094497abf",
		Name:          "Probe",
		Completeness:  effects.CompletenessFull,
		Purpose:       game.Purpose{Draws: 3, Discards: 2},
		OptionalCosts: []game.AdditionalCost{kicker},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if err := (effects.DrawCards{N: 3}).Apply(ctx); err != nil {
				return err
			}
			ctx.Game.QueueDiscardChoiceForEffect(game.DiscardPrompt{
				Player: ctx.Controller(),
				Source: ctx.Source(),
				N:      2,
			})
			if !ctx.WasKicked() {
				return nil
			}
			return effects.TargetPlayerDiscards(2)(ctx.Game, item)
		},
	})
}
