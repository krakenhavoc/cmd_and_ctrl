package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Flash of Insight — Instant {X}{1}{U} (Judgment, #5611):
//
//	"Look at the top X cards of your library. Put one of them into your
//	 hand and the rest on the bottom of your library in any order.
//	 Flashback—{1}{U}, Exile X blue cards from your graveyard. (You can't
//	 exile Flash of Insight to pay for its own flashback cost.)"
//
// Merchant's Dockhand's look-and-take. The flashback cost is an
// alternative cost that includes X (CR 107.3a), so cast that way the
// caster announces X by exiling exactly X blue cards from their graveyard
// (#5458, S82, effects.FlashbackExileXMatching). The spell is already on
// the stack as the cost is paid (CR 601.2a), so it can never exile
// itself. Cast from the graveyard it is exiled as it leaves the stack
// (CR 702.34a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:      "9196c8dc-bca6-4c35-949e-8c14a699a41d",
		Name:          "Flash of Insight",
		Completeness:  effects.CompletenessFull,
		XMatters:      true,
		Purpose:       game.Purpose{Answers: game.AnswerValue},
		CastableZones: []game.ZoneKind{game.ZoneGraveyard},
		AlternativeCosts: []game.AlternativeCost{
			effects.FlashbackExileXMatching("{1}{U}", "X blue cards from your graveyard", effects.OfColor("U")),
		},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			x := ctx.X()
			if x <= 0 {
				return nil
			}
			return effects.TakeFromLibraryToHand{
				Player: ctx.Controller(),
				Cards:  ctx.Game.LookAtTopOfLibraryForEffect(ctx.Controller(), x),
				Max:    1,
				Label:  "Flash of Insight — put one of them into your hand",
				Key:    effects.TakeRestBottomAny,
			}.Apply(ctx)
		},
	})
}
