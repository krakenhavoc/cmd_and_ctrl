package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Flowstone Flood — Sorcery {3}{R} (Exodus, #5626):
//
//	"Buyback—Pay 3 life, Discard a card at random. (You may pay 3 life and
//	 discard a card at random in addition to any other costs as you cast
//	 this spell. If you do, put this card into your hand as it resolves.)
//	 Destroy target land."
//
// The buyback is BuybackPayLifeDiscardAtRandom (discard_cost_forms.go):
// an optional cost (CR 702.27a) of 3 life (CR 119.4) and a card the
// engine draws at random from the rest of the hand (CR 701.9b, 601.2h).
// It can't be announced with no other card in hand or under 3 life. The
// return to hand is the engine's.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:      "7f77de5d-1088-42d0-8f68-5633aeab0d74",
		Name:          "Flowstone Flood",
		Completeness:  effects.CompletenessFull,
		Targets:       effects.TargetPermanent("target land", effects.Land()),
		OptionalCosts: []game.AdditionalCost{effects.BuybackPayLifeDiscardAtRandom(3)},
		OnResolve:     effects.DestroyTheTargetPermanent,
	})
}
