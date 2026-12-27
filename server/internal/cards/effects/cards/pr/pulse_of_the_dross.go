package cardspr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Pulse of the Dross — Sorcery {1}{B}{B} (Darksteel, S82 OLD gap batch d066,
// #5605):
//
//	"Target player reveals three cards from their hand and you choose one of
//	 them. That player discards that card. Then if that player has more cards in
//	 hand than you, return Pulse of the Dross to its owner's hand."
//
// Blackmail's reveal-three-and-pick flow, with the comparison made right after
// the discard (OldD066DiscardRevealedThenCompare) while the resolution is parked
// behind the pick. A target with an empty hand reveals nothing and can't have
// more cards than you.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "95846070-7b35-4689-a56c-5b32b6264013",
		Name:         "Pulse of the Dross",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPlayer("target player"),
		Purpose:      effects.ForTargets(game.TargetPurpose{Slot: 0, Discards: 1}),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			target := effects.TargetedPlayer(ctx)
			if target == uuid.Nil {
				return nil
			}
			return pulseOfTheDrossReveal.Ask(ctx, target, 3)
		},
	})
}

// pulseOfTheDrossReveal is the reveal-three-and-pick flow. Both keys are
// on-disk identities: never renamed, never reused.
var pulseOfTheDrossReveal = effects.NewRevealFromHandPick("Pulse of the Dross", "discards",
	"choose-cards/old-d066-pulse-of-the-dross-reveal", "choose-cards/old-d066-pulse-of-the-dross-discard",
	effects.OldD066DiscardRevealedThenCompare)
