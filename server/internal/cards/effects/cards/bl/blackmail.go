package cardsbl

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Blackmail — Sorcery {B} (Onslaught, #5610):
//
//	"Target player reveals three cards from their hand and you choose one of
//	 them. That player discards that card."
//
// Mire's Toll's reveal-N-and-pick flow with a fixed three: the target player
// chooses which cards to reveal (a hand of three or fewer is revealed whole),
// only those are revealed, and you choose one for them to discard. An empty
// hand reveals and asks nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2dc6da5d-c4d1-4f2c-8f46-11a935bc0044",
		Name:         "Blackmail",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPlayer("target player"),
		Purpose:      effects.ForTargets(game.TargetPurpose{Slot: 0, Discards: 1}),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			target := effects.TargetedPlayer(ctx)
			if target == uuid.Nil {
				return nil
			}
			return blackmailReveal.Ask(ctx, target, 3)
		},
	})
}

// blackmailReveal is the reveal-three-and-pick flow. Both keys are on-disk
// identities: never renamed, never reused.
var blackmailReveal = effects.NewRevealFromHandPick("Blackmail", "discards",
	"choose-cards/blackmail-reveal", "choose-cards/blackmail-discard", effects.OldD039DiscardRevealedCard)
