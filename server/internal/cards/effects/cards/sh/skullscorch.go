package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Skullscorch — Sorcery {R}{R} (Torment, #5612):
//
//	"Target player discards two cards at random unless that player has
//	 Skullscorch deal 4 damage to them."
//
// Risk Factor's offer (AnyPlayerPays with DamagePayment): the target player
// alone is asked, as the spell resolves, whether to take 4 damage from
// Skullscorch. If they do, nothing is discarded; if they don't, they discard
// two cards at random. A target gone by resolution does nothing (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b52788ff-9956-400a-bf26-17e58f673af0",
		Name:         "Skullscorch",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPlayer("target player"),
		Purpose:      effects.ForTargets(game.TargetPurpose{Slot: 0, Discards: 2}),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			who, ok := effects.FirstLegalPlayerTarget(ctx)
			if !ok {
				return nil
			}
			return effects.AnyPlayerPays{
				Pay:          effects.DamagePayment(4),
				Only:         who,
				Question:     "Skullscorch — take 4 damage to keep your hand, or discard two cards at random?",
				AcceptLabel:  "Take 4 damage",
				DeclineLabel: "Discard two at random",
				Then:         skullscorchDeclined,
			}.Apply(ctx)
		},
	})
}

var skullscorchDeclined = effects.AnyPlayerConsequences("any-player/old-d007-skullscorch-discard", nil,
	func(ctx *effects.Context, _ game.AnyPlayerAnswer) error {
		who, ok := effects.FirstLegalPlayerTarget(ctx)
		if !ok {
			return nil
		}
		return effects.DiscardCards{Player: who, N: 2}.Apply(ctx)
	}, nil)
