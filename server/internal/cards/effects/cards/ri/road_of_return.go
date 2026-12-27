package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Road of Return — Sorcery {G}{G}:
//
//	"Choose one —
//	 • Return target permanent card from your graveyard to your hand.
//	 • Put your commander into your hand from the command zone.
//	 Entwine {2} (Choose both if you pay the entwine cost.)"
//
// The first bullet is Restore with Empathy's return; the second is
// Command Beacon's move, read for the commanders you own that are in
// the command zone right now — with two (partners, a Background) you
// choose which (CR 608.2c), with none nothing happens. The CR 903.9b
// offer is not made: the commander is already in the command zone (#8876).
//
// Entwined (CR 702.42, #3866) the graveyard return comes first (CR
// 702.42b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:      "0007c283-5b7a-4c00-9ca1-b455c8dff8c3",
		Name:          "Road of Return",
		Completeness:  effects.CompletenessFull,
		OptionalCosts: []game.AdditionalCost{effects.Entwine("{2}")},
		Modes: effects.Entwining(effects.ChooseOne(
			effects.ModeDoing("Return target permanent card from your graveyard to your hand.",
				effects.TargetCardInGraveyard("target permanent card from your graveyard", effects.YouOwn(), effects.Permanent()),
				effects.ReturnTheModesGraveyardTargetToHand),
			effects.ModeDoing("Put your commander into your hand from the command zone.", nil, roadOfReturnCommander),
		)),
	})
}

// roadOfReturnCommander is Command Beacon's move, narrowed to the
// commanders the caster owns.
func roadOfReturnCommander(item *game.StackItem, ctx *effects.Context, _ int) error {
	return effects.PutCommanderIntoHand(ctx.Game, item, "Road of Return", true)
}
