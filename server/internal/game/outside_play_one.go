package game

import "github.com/google/uuid"

// outside_play_one.go — "Until end of turn, you may play one basic
// Plains card from outside the game" (Frontier Explorer, S82 #6479).
//
// It is Wish's right (OutsidePlayRightPermission: standing, one use,
// until end of turn, at the card's own timing) narrowed by a filter, as
// Sovereign's Realm's basic-land permission is narrowed
// (PermissionFilter{LandsOnly, BasicOnly}). With a sideboard the player
// plays the matching card from the sideboard tab; with the card database
// as the pool (ADR 0198) the `outside_play` naming pick offers only the
// names the right can play (outsidePickBasicLandOfType).

// OutsidePlayOneBasicLandOfTypePermission is the right for one basic land
// card of `subtype` (a basic land type, CR 205.3i) from outside the game.
// Playing it is the turn's land drop (CR 305.2).
//
// Caller must hold g.mu.
func (g *Game) OutsidePlayOneBasicLandOfTypePermission(player, source uuid.UUID, sourceName, subtype string) CastPermission {
	perm := g.OutsidePlayRightPermission(player, source, sourceName)
	perm.Filter = PermissionFilter{LandsOnly: true, BasicOnly: true, Subtype: subtype}
	perm.Label = sourceName + " — play one basic " + subtype + " card from outside the game"
	return perm
}

// GrantOutsidePlayOneBasicLandOfTypeForEffect stores that right for
// `player`. Reports whether it was stored: nothing is granted to a
// player whose outside pool is closed (ADR 0167 §5).
//
// Caller must hold g.mu (write).
func (g *Game) GrantOutsidePlayOneBasicLandOfTypeForEffect(player, source uuid.UUID, sourceName, subtype string) bool {
	if !g.outsidePoolOpenLocked(player) {
		return false
	}
	g.GrantCastPermissionForEffect(g.OutsidePlayOneBasicLandOfTypePermission(player, source, sourceName, subtype))
	return true
}

// outsidePickBasicLandOfType is the naming pick of a right that opens
// only basic land cards of one type: the type rides the prompt's
// MatchArg, so a restored table offers the same names. An on-disk key:
// never renamed, never reused.
var outsidePickBasicLandOfType = RegisterOutsidePick("engine/outside-pick-basic-land-of-type",
	func(c Card, subtype string) bool {
		return PermissionFilter{LandsOnly: true, BasicOnly: true, Subtype: subtype}.Matches(c)
	},
	func(*Game, CardsChosen) error { return nil })
