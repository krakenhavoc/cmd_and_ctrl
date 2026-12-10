package game

import "github.com/google/uuid"

// adventure_status.go — S82 GAP9 seam S9-22 (#6479): "on an adventure" as
// a status other cards read and change.
//
//	Adventurer Beguiler: "choose target creature card on an adventure.
//	 That card is now on an adventure for you. (You can cast it from
//	 exile and your opponent can't.)"
//	I'm Going On An Adventure!: "Exile target creature. It's on an
//	 adventure. When it enters from being on an adventure, it explores.
//	 (Its owner may cast it from exile.)"
//
// The rules have no status of that name; CR 715.3d's card is one in exile
// that its Adventure's controller may cast as a creature for as long as it
// remains there, and the reminder texts above say the same thing. So the
// status IS that permission, marked CastPermission.OnAdventure: a card is
// on an adventure while a live marked permission covers it in exile, and
// it is on an adventure FOR the permission's holder. Nothing new is
// stored on the card, and the permission's WhileInZone duration and epoch
// end the status the moment the card leaves exile (CR 400.7).

// OnAnAdventureLocked reports whether the card `cardID` is in exile on an
// adventure, and for whom (the first holder found, in seat order).
//
// Caller must hold g.mu.
func (g *Game) OnAnAdventureLocked(cardID uuid.UUID) (uuid.UUID, bool) {
	if g.Exile == nil {
		return uuid.Nil, false
	}
	idx := exileIndexOf(g.Exile, cardID)
	if idx < 0 {
		return uuid.Nil, false
	}
	c := g.Exile.Cards[idx]
	for _, p := range g.Seats {
		if p == nil {
			continue
		}
		for i := range p.CastPermissions {
			perm := &p.CastPermissions[i]
			if perm.OnAdventure && perm.Zone == ZoneExile && perm.CoversCard(c, ZoneExile) {
				return p.ID, true
			}
		}
	}
	return uuid.Nil, false
}

// OnAnAdventureForEffect is OnAnAdventureLocked's yes or no, for a target
// predicate ("target creature card on an adventure"). Caller must hold g.mu.
func (g *Game) OnAnAdventureForEffect(cardID uuid.UUID) bool {
	_, ok := g.OnAnAdventureLocked(cardID)
	return ok
}

// SendOnAnAdventureForEffect puts the card `cardID`, already in exile, on
// an adventure for `player`: the permission CR 715.3d gives an Adventure's
// card, cast only, for as long as the card remains exiled. A card with an
// Adventure opens its creature half alone, as CR 715.3d's grant does; any
// other card opens the faces it may be cast as. False, granting nothing,
// for a card not in exile.
//
// Caller must hold g.mu (write).
func (g *Game) SendOnAnAdventureForEffect(cardID, player uuid.UUID, source uuid.UUID, sourceName string) bool {
	if g.Exile == nil || player == uuid.Nil {
		return false
	}
	idx := exileIndexOf(g.Exile, cardID)
	if idx < 0 {
		return false
	}
	c := g.Exile.Cards[idx]
	perm := CastPermission{
		Player:      player,
		Zone:        ZoneExile,
		Duration:    WhileInZoneDuration(),
		CastOnly:    true,
		Source:      source,
		SourceName:  sourceName,
		Label:       "On an adventure — cast " + c.Name + " from exile",
		OnAdventure: true,
	}
	if c.Layout == LayoutAdventure {
		perm.Faces = []int{adventureCreatureFace}
	}
	g.GrantCastPermissionToCardsForEffect(perm, []Card{c})
	return true
}

// MoveAdventureToPlayerForEffect is "That card is now on an adventure for
// you": every live on-an-adventure permission over the exiled card
// `cardID` is handed to `player`, so they may cast it and its previous
// holder may not. Its other terms (faces, duration, epoch) are unchanged.
// False when the card is not on an adventure.
//
// Caller must hold g.mu (write).
func (g *Game) MoveAdventureToPlayerForEffect(cardID, player uuid.UUID) bool {
	to := g.playerByIDLocked(player)
	if to == nil || g.Exile == nil {
		return false
	}
	idx := exileIndexOf(g.Exile, cardID)
	if idx < 0 {
		return false
	}
	c := g.Exile.Cards[idx]
	moved := false
	for _, p := range g.Seats {
		if p == nil {
			continue
		}
		kept := p.CastPermissions[:0:0]
		for _, perm := range p.CastPermissions {
			if perm.OnAdventure && perm.Zone == ZoneExile && perm.CoversCard(c, ZoneExile) {
				moved = true
				if p.ID == player {
					kept = append(kept, perm)
					continue
				}
				perm.Player = player
				to.CastPermissions = append(to.CastPermissions, perm)
				g.stampPermittedViewersLocked(perm)
				continue
			}
			kept = append(kept, perm)
		}
		if p.ID != player {
			p.CastPermissions = kept
		}
	}
	return moved
}

// exileIndexOf is the position of `id` in zone `z`, or -1.
func exileIndexOf(z *Zone, id uuid.UUID) int {
	for i := range z.Cards {
		if z.Cards[i].InstanceID == id {
			return i
		}
	}
	return -1
}
