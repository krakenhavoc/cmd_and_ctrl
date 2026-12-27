package game

import "github.com/google/uuid"

// exile_top_linked.go — #7670: the linked forms (CR 607.2a, zoneRoute.
// ExiledWith) of the library-top exiles and of the fire-and-forget batch.
// Each is its unlinked twin's route with the source object on it, so the
// cards, the windows and the grants are the same and only Card.ExiledWith
// differs. A zero `source` links nothing.

// ExileTopLinkedKeyedForEffect exiles the top n cards of `fromPlayer`'s
// library face up, linked to `source`, and grants `grantTo` the permission
// `perm` over the ones that landed (nil grants nothing): Valakut Exploration,
// Court of Locthwain, Journey to the Lost City. ExileTopKeyedForEffect and
// ExileTopWithPermissionKeyedForEffect are this with no source.
//
// Caller must hold g.mu (write).
func (g *Game) ExileTopLinkedKeyedForEffect(source ObjectRef, fromPlayer, grantTo uuid.UUID, n int, perm *CastPermission, then KeyedTail) error {
	grant := KeyedTail{Ref: impulseExileGranted, Player: grantTo, Permission: perm}
	if !then.IsZero() {
		next := copyKeyedTail(then)
		grant.Next = &next
	}
	plan, err := g.impulseExilePlanLocked(fromPlayer, grantTo, n)
	if err != nil {
		return err
	}
	if len(plan) == 0 {
		return grant.Run(g, nil)
	}
	return g.routeAllKeyedLocked(zoneRoute{Dst: ZoneExile, Actor: grantTo, ExiledWith: PermissionCardRef(source)}, plan, grant)
}

// ExileTopFaceDownLinkedForEffect exiles the top n cards of `playerID`'s
// library face down so that nobody may look at them (CR 406.3a), linked to
// `source` (Connecting the Dots). The view keeps the link from every seat
// that may not look at the card.
//
// Caller must hold g.mu in write mode (resolution frame).
func (g *Game) ExileTopFaceDownLinkedForEffect(source ObjectRef, playerID uuid.UUID, n int) error {
	plan, err := g.exileTopFaceDownPlanLocked(playerID, n)
	if err != nil || len(plan) == 0 {
		return err
	}
	return g.routeAllKeyedLocked(zoneRoute{
		Dst:        ZoneExile,
		Actor:      playerID,
		FaceDown:   FaceDownExiled,
		ExiledWith: PermissionCardRef(source),
	}, plan, KeyedTail{})
}

// ExileCardsLinkedForEffect is ExileCardsForEffect, the fire-and-forget
// batch, linked to `source`: "exile all lands" on Realm Razer.
//
// Caller must hold g.mu in write mode (resolution frame).
func (g *Game) ExileCardsLinkedForEffect(source ObjectRef, ids []uuid.UUID) int {
	r := exileRoute
	r.ExiledWith = PermissionCardRef(source)
	return g.routeAllLocked(r, g.effectReachesAllLocked(ids)) // CR 801.10
}
