package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Mind Peel — Sorcery {B} (Stronghold, #5627):
//
//	"Buyback {2}{B}{B} (You may pay an additional {2}{B}{B} as you cast
//	 this spell. If you do, put this card into your hand as it resolves.)
//	 Target player discards a card."
//
// Raven's Crime's discard, through the shared targetOpponentDiscards
// body (it queues the discard prompt for whichever player the item
// targets, so "target player" includes the caster), with Capsize's
// buyback (CR 702.27a). The discarding player picks the card
// (CR 701.9b); an empty hand discards nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:      "4f424d94-1544-4086-a57d-2add17332094",
		Name:          "Mind Peel",
		Completeness:  effects.CompletenessFull,
		Targets:       effects.TargetPlayer("target player"),
		Purpose:       effects.ForTargets(game.TargetPurpose{Slot: 0, Discards: 1}),
		OptionalCosts: []game.AdditionalCost{effects.Buyback("{2}{B}{B}")},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return effects.TargetOpponentDiscards(1)(ctx.Game, item)
		},
	})
}
