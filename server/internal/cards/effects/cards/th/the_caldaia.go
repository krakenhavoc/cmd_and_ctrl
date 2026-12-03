package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Caldaia — Plane — Capenna (March of the Machine Commander, S82 gap7
// f004, #6479):
//
//	"Creature spells you cast from your hand have blitz {3}. (If you cast a
//	 spell for its blitz cost, it gains haste and "When this creature dies,
//	 draw a card." Sacrifice it at the beginning of the next end step.)
//	 Whenever chaos ensues, return target creature card from your graveyard
//	 to your hand."
//
// A plane (ADR 0216 §6). The static is a granted alternative cost read from
// the command zone while the plane is face up (CR 901.7), offered to the
// planar controller's creature spells cast from their hand
// (game.GrantedAltCostBlitzFixed): paid, the permanent has haste and the
// draw and is sacrificed at the next end step (CR 702.152a), whatever has
// become of the plane by then. A creature that prints its own blitz keeps
// it beside this one (CR 702.152b). The chaos ability (CR 311.7) returns a
// creature card from the planar controller's graveyard.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "86534917-5d51-4eba-9bf5-f9fc93c83c80",
		Name:         "The Caldaia",
		Completeness: effects.CompletenessFull,
		GrantedAlternativeCosts: []game.GrantedAlternativeCost{{
			Offer:  game.AlternativeCost{Key: game.GrantedAltCostBlitzFixed, Label: "Blitz", ManaCost: "{3}", Blitz: true},
			Zones:  []game.ZoneKind{game.ZoneHand},
			Spells: game.PermissionFilter{CreatureOnly: true},
		}},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverChaosEnsues("The Caldaia — return target creature card from your graveyard to your hand", effects.ReturnTargetCardToHand),
				effects.TargetCardInGraveyard("target creature card from your graveyard", effects.Creature(), effects.YouOwn())),
		},
	})
}
