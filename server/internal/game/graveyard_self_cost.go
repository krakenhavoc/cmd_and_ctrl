package game

import "github.com/google/uuid"

// graveyard_self_cost.go — "put this card into its owner's graveyard" as a
// cost component, from the top of a library (AbilityCost.GraveyardSelf,
// S82 GAP12, #6479).
//
// Stroopwafel Cafe: "The top card of each player's library is a Food
// artifact. (It's an artifact with "{2}, {T}, Sacrifice this artifact: You
// gain 3 life." Activate this ability from the top of the library.)" The
// card in the library is not a permanent, so it can be neither tapped (CR
// 701.26a) nor sacrificed (CR 701.21a). Owner answer Q34 (2026-12-10,
// docs/rulings/un-readings.md): pay {2}, ignore {T}, and treat "sacrifice"
// as putting that top card into its owner's graveyard. That is this
// component: BottomSelf's sibling (bottom_self_cost.go) one destination
// over, paid at announce through the one exit path with cause cost, and
// not a sacrifice or a mill (no EventSacrifice, nothing milled).

// GraveyardSelfZoneSupported reports whether a GraveyardSelf component can
// be paid from `z`: the library, and nowhere else. effects.Register refuses
// it on a printed row that functions from anywhere else, and the validator
// below refuses an activation from anywhere else at runtime.
func GraveyardSelfZoneSupported(z ZoneKind) bool { return z == ZoneLibrary }

// validateGraveyardSelfCostLocked checks a GraveyardSelf component without
// moving anything: the zone, and one component per card (CR 118.3).
//
// Caller must hold g.mu.
func validateGraveyardSelfCostLocked(srcZone ZoneKind, cost AbilityCost) error {
	if !cost.GraveyardSelf {
		return nil
	}
	if !GraveyardSelfZoneSupported(srcZone) {
		return ErrActivationZoneNotAllowed
	}
	if cost.SacrificeSelf || cost.ExileSelf || cost.ReturnSelf || cost.BottomSelf {
		return ErrInvalidParam
	}
	return nil
}

// payGraveyardSelfCostLocked pays a GraveyardSelf component: the source
// leaves its library for its OWNER's graveyard. A card that is no longer in
// a library pays nothing (the validator ran on the same lock).
//
// Caller must hold g.mu.
func (g *Game) payGraveyardSelfCostLocked(playerID, sourceID uuid.UUID, cost AbilityCost) error {
	if !cost.GraveyardSelf {
		return nil
	}
	if _, zone := g.findCardAndZoneLocked(sourceID); zone != ZoneLibrary {
		return nil
	}
	_, err := g.routeCardToZoneLocked(zoneRoute{
		CardID:        sourceID,
		Dst:           ZoneGraveyard,
		Actor:         playerID,
		Source:        sourceID,
		Cause:         MoveCause{Kind: MoveCauseCost, Controller: playerID},
		MustSettleNow: true,
	})
	return err
}
