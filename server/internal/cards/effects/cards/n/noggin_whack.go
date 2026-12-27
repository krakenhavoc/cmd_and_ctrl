package cardsn

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Noggin Whack — Kindred Sorcery — Rogue {2}{B}{B} (Morningtide, #5592):
//
//	"Prowl {1}{B} (You may cast this for its prowl cost if you dealt combat damage
//	 to a player this turn with a Rogue.)
//	 Target player reveals three cards from their hand. You choose two of them.
//	 That player discards those cards."
//
// Prowl is Morsel Theft's gated alternative cost (CR 702.76a). The reveal is
// Blackmail's reveal-three-and-pick flow with the pick widened to two
// (OldD059RevealPickN): the target chooses which three to show (a hand of three or
// fewer is revealed whole), the caster chooses two of those, and the target
// discards them.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "c637fedc-b7b9-4da8-bab4-0488e7c1fac1",
		Name:             "Noggin Whack",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Prowl("{1}{B}")},
		Targets:          effects.TargetPlayer("target player"),
		Purpose:          effects.ForTargets(game.TargetPurpose{Slot: 0, Discards: 2}),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			target := effects.TargetedPlayer(ctx)
			if target == uuid.Nil {
				return nil
			}
			return nogginWhackReveal.Ask(ctx, target, 3, 2)
		},
	})
}

// nogginWhackReveal is the reveal-three-and-pick-two flow. Both keys are on-disk
// identities: never renamed, never reused.
var nogginWhackReveal = effects.NewOldD059RevealPickN("Noggin Whack", "choose-cards/old-d059-noggin-whack-reveal", "choose-cards/old-d059-noggin-whack-discard")
