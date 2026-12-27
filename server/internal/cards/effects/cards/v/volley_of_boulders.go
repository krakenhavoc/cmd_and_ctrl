package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Volley of Boulders — Sorcery {8}{R} (Odyssey, #5613):
//
//	"Volley of Boulders deals 6 damage divided as you choose among any number of
//	 targets.
//	 Flashback {R}{R}{R}{R}{R}{R} (You may cast this card from your graveyard for
//	 its flashback cost. Then exile it.)"
//
// Rock Slide's any-number-of-targets division (CR 601.2d) with a fixed 6, over any
// target, cast from the graveyard through the shared Flashback. A target that has
// stopped being legal takes nothing (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "47860e92-e86a-49f2-80e3-fd144de08b4d",
		Name:             "Volley of Boulders",
		Purpose:          game.Purpose{EmptyWhen: game.EmptyWithoutTargets},
		Completeness:     effects.CompletenessFull,
		Targets:          effects.TargetAny().WithCount(0, 0).Dividing(effects.Divide(6)),
		CastableZones:    []game.ZoneKind{game.ZoneGraveyard},
		AlternativeCosts: []game.AlternativeCost{effects.Flashback("{R}{R}{R}{R}{R}{R}")},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.DealDividedDamage(ctx)
		},
	})
}
