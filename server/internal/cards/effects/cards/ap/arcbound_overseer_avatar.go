package cardsap

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Arcbound Overseer Avatar — Vanguard (MTGO Vanguard, hand +0, life +3):
//
//	"At the beginning of your upkeep, you may put a +1/+1 counter on
//	 target creature you control.
//	 At the beginning of your upkeep, you may put a charge counter on
//	 target permanent you control."
//
// Two printed triggered abilities of a vanguard (CR 902.7, ADR 0232), so
// two registered triggers; each targets and asks its own "you may" as it
// resolves (CR 608.2d). No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "362b3052-8893-41ff-9c5f-d6602177691a",
		Name:         "Arcbound Overseer Avatar",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.AtYourUpkeep("Arcbound Overseer Avatar — you may put a +1/+1 counter on target creature you control",
				arcboundOverseerAvatarMay(game.CounterPlusOne, arcboundOverseerAvatarPlusOne)),
				effects.TargetCreature("target creature you control", effects.YouControl())),
			effects.Targeting(effects.AtYourUpkeep("Arcbound Overseer Avatar — you may put a charge counter on target permanent you control",
				arcboundOverseerAvatarMay(game.CounterCharge, arcboundOverseerAvatarCharge)),
				effects.TargetPermanent("target permanent you control", effects.YouControl())),
		},
	})
}

func arcboundOverseerAvatarMay(kind string, then game.ConfirmThen) func(g *game.Game, item *game.StackItem) error {
	return func(g *game.Game, item *game.StackItem) error {
		ctx := effects.NewContext(g, item)
		id, ok := effects.B16FirstLegalTargetCard(ctx)
		if !ok {
			return nil
		}
		return effects.MayChoice{
			Question: "Arcbound Overseer Avatar — put a " + kind + " counter on " + effects.CardNameFor(g, id) + "?",
			Then:     then,
			Carry:    []uuid.UUID{id},
		}.Apply(ctx)
	}
}

var arcboundOverseerAvatarPlusOne = effects.MayYes("confirm/s82-f225-arcbound-overseer-avatar-plus-one", func(ctx *effects.Context, r game.ConfirmAnswer) error {
	id := effects.CarryAt(r, 0)
	if id == uuid.Nil || !effects.OnBattlefield(ctx.Game, id) {
		return nil
	}
	return effects.AddCounter{Target: id, Kind: game.CounterPlusOne, N: 1}.Apply(ctx)
})

var arcboundOverseerAvatarCharge = effects.MayYes("confirm/s82-f225-arcbound-overseer-avatar-charge", func(ctx *effects.Context, r game.ConfirmAnswer) error {
	id := effects.CarryAt(r, 0)
	if id == uuid.Nil || !effects.OnBattlefield(ctx.Game, id) {
		return nil
	}
	return effects.AddCounter{Target: id, Kind: game.CounterCharge, N: 1}.Apply(ctx)
})
