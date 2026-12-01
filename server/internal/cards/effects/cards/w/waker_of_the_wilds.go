package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Waker of the Wilds — Creature — Merfolk Shaman {2}{G}{G}, 3/3 (Ixalan, S82 gap
// batch c009, #5532):
//
//	"{X}{G}{G}: Put X +1/+1 counters on target land you control. That land
//	 becomes a 0/0 Elemental creature with haste. It's still a land."
//
// Awaken's counters-then-animate (CR 702.113a, Tendril of the Mycotyrant's
// AnimateLandWithCounters) with the announced X as the count (CR 107.3k). X
// may be 0, in which case the land is animated with no counters and dies as
// a 0/0.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ebf6ef9f-97b2-48cf-855e-d68dc7b11de4",
		Name:         "Waker of the Wilds",
		Completeness: effects.CompletenessFull,
		XMatters:     true,
		Activated: []effects.ActivatedAbility{{
			Label:   "{X}{G}{G}: Put X +1/+1 counters on target land you control. That land becomes a 0/0 Elemental creature with haste. It's still a land.",
			Purpose: game.Purpose{Answers: game.AnswerAnimate},
			Cost:    effects.ManaCost("{X}{G}{G}"),
			Targets: effects.TargetPermanent("target land you control", effects.Land(), effects.YouControl()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				t, ok := ctx.ClauseTarget(0)
				if !ok || t.Kind != game.TargetCard {
					return nil
				}
				return effects.AnimateLandWithCounters(ctx, t.ID, ctx.X(), "Elemental")
			},
		}},
	})
}
