package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Jiffy, Vehicle Repairer — Legendary Creature — Dwarf Artificer {R}{W},
// 3/2 (Unknown Event, S82 seam S8-09, #6479):
//
//	"Vehicles in your graveyard have jump-start. (You may cast a Vehicle
//	 card from your graveyard by discarding a card in addition to paying its
//	 other costs. You would exile it, except...)
//	 Spells you cast with jump-start aren't exiled."
//
// The first line is Niv-Mizzet, Supreme's standing jump-start permission
// (CR 702.133a) over the Vehicle cards in your graveyard (the card judged in
// the zone): its mana cost and a discarded card. The second is a static of
// Jiffy's read as a spell leaves the stack (JumpStartSpellsArentExiled): any
// spell its controller cast with jump-start, printed or granted, goes where
// it otherwise would, so a jump-started Vehicle resolves onto the
// battlefield and an instant or sorcery goes to its owner's graveyard. Once
// Jiffy has left, the exile applies again.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e2d3f61d-760c-4ec4-bcf6-76279f7b7b09",
		Name:         "Jiffy, Vehicle Repairer",
		Completeness: effects.CompletenessFull,
		CastPermissions: []game.CastPermission{{
			Zone:                  game.ZoneGraveyard,
			Filter:                game.PermissionFilter{CardInZone: true, Subtype: "Vehicle"},
			AltCostKey:            game.AltCostKeyJumpStart,
			DiscardCardInAddition: true,
			ExileOnResolution:     true,
			Label:                 "Jump-start — discard a card (Jiffy, Vehicle Repairer)",
		}},
		JumpStartSpellsArentExiled: true,
	})
}
