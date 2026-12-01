package game

import "github.com/google/uuid"

// exile_face_down_looker.go — "exile the top five cards of target player's
// library face down. You may look at those cards for as long as they remain
// exiled" (Jester's Scepter, S82 #5458).
//
// The look belongs to the PLAYER who exiled the cards, not to whoever controls
// the source later: "you" on an ability is its controller (CR 109.5), and the
// look is an instruction the resolving ability gives that player, and
// CR 406.3 has a player allowed to look at a card exiled face down keep looking
// "until it leaves the exile zone". That is a knower on the card itself
// (Card.KnownBy), stamped once as the card lands, which leaving exile clears
// like any zone change. FaceDownHidden (hideaway) is the wrong kind here: its
// viewer follows the source's controller (hideawayKnowersSweepLocked), so a
// Scepter that changed hands would hand the look over with it.
//
// The cards land FaceDownExiled (nobody else may look, CR 406.3a) and linked
// to the source OBJECT (CR 607.2a), so a later "card exiled with this" finds
// them (ExiledWithForEffect, the processing cost's ExiledWithSource).

// ExileTopFaceDownLinkedSeenByForEffect exiles the top n cards of `playerID`'s
// library face down as one batch, linked to `source` as the object it is now,
// and makes `looker` a knower of each card that lands face down in exile. A
// library with fewer cards exiles what it has. A zero source links nothing; a
// looker who is not seated looks at nothing.
//
// Caller must hold g.mu in write mode (resolution frame).
func (g *Game) ExileTopFaceDownLinkedSeenByForEffect(source ObjectRef, playerID, looker uuid.UUID, n int) error {
	plan, err := g.exileTopFaceDownPlanLocked(playerID, n)
	if err != nil || len(plan) == 0 {
		return err
	}
	return g.routeAllKeyedLocked(zoneRoute{
		Dst:        ZoneExile,
		Actor:      looker,
		FaceDown:   FaceDownExiled,
		ExiledWith: PermissionCardRef(source),
	}, plan, KeyedTail{Ref: faceDownLookerMayLook, Carry: []uuid.UUID{looker}})
}

// faceDownLookerMayLook runs once the batch has landed, told the cards that
// reached exile: each one still face down in exile gains its looker as a
// knower (CR 406.3). A commander its owner sent to the command zone instead
// never landed and is not told. An on-disk key.
var faceDownLookerMayLook = RegisterTail("exile-face-down/exiler-may-look", func(g *Game, o TailOutcome) error {
	if len(o.Tail.Carry) == 0 {
		return nil
	}
	looker := o.Tail.Carry[0]
	if p := g.playerByIDLocked(looker); p == nil || p.Eliminated {
		return nil
	}
	for _, id := range o.IDs {
		if c := findZoneCard(g.Exile, id); c != nil && c.FaceDown {
			c.AddKnower(looker)
		}
	}
	return nil
})
