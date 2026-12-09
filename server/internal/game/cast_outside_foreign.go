package game

import "github.com/google/uuid"

// cast_outside_foreign.go — S82 GAP11 seam S11-09 (#6479): "Look at target
// opponent's sideboard. You may cast a card from that sideboard without
// paying its mana cost." (Command the Chaff).
//
// cast_outside.go opens a player's outside container to that player alone
// (CR 400.11a puts a card outside the game with its owner). This is the
// foreign hand's exception (#5457, Silent-Blade Oni) for the container:
//
//   - THE LOOK. LookAtSideboardForEffect makes the looker a knower of every
//     card in another player's SEATED sideboard (CR 100.4: the cards set
//     aside at the start of the game; CR 903.5e: a Commander deck has none,
//     and a deck that seated none has no sideboard to look at, so ADR 0198's
//     database pool, which is a player's own collection, is not one). The
//     cards stay where they are; nobody else learns them, and the view
//     shows them to the looker through the prompt's options (knower
//     redaction, filterPendingChoices).
//   - THE CAST. A stored ScopeCards permission the caster holds over a card
//     object in that container is the only key: castSourceZoneLocked finds
//     the card there through foreignOutsideForCastLocked, the cast path
//     refuses a cast from it that no permission is the reason for, the
//     resolution_cast candidate lookup and the enumerator walk the other
//     seats' containers under the same rule. The card leaves its owner's
//     container for the stack as it is cast (CR 601.2a); its owner keeps it
//     (CR 108.3b) and it goes to that player's graveyard as any card does.
//   - THE LAPSE. A card nobody casts stays outside the game
//     (LapseStaysOutside), and the sweep finds it in any seat's container
//     (outsideCardZoneLocked).

// LookAtSideboardForEffect is "look at target opponent's sideboard": `looker`
// becomes a knower of every card in `owner`'s seated sideboard, and their IDs
// come back in sideboard order. Nil when the owner is gone or their deck
// seated no sideboard. A copy of a card made outside the game (CR 707.13) is
// not part of a sideboard and is left out.
//
// Caller must hold g.mu (write).
func (g *Game) LookAtSideboardForEffect(looker, owner uuid.UUID) []uuid.UUID {
	p := g.playerByIDLocked(owner)
	if p == nil || p.Eliminated || !p.HasSideboard || p.Sideboard == nil || !g.playerInGameLocked(looker) {
		return nil
	}
	var ids []uuid.UUID
	for i := range p.Sideboard.Cards {
		if p.Sideboard.Cards[i].CardCopy {
			continue
		}
		p.Sideboard.Cards[i].AddKnower(looker)
		ids = append(ids, p.Sideboard.Cards[i].InstanceID)
	}
	return ids
}

// GrantForeignOutsideCastForEffect stamps `perm` (cast-only, written by the
// caller; Zone is set to ZoneOutside here) as ONE ScopeCards permission over
// the cards of `ids` that sit in another player's outside container, and
// answers the IDs it covers. A resolution_cast offer over them
// (OfferResolutionCastForEffect, with no Permission of its own) is the cast.
//
// Caller must hold g.mu (write).
func (g *Game) GrantForeignOutsideCastForEffect(perm CastPermission, ids []uuid.UUID) []uuid.UUID {
	caster := g.playerByIDLocked(perm.Player)
	if caster == nil || !g.outsidePoolOpenLocked(perm.Player) {
		return nil
	}
	var cards []Card
	var out []uuid.UUID
	for _, id := range ids {
		z := g.outsideCardZoneLocked(id)
		if z == nil || z == caster.Sideboard {
			continue
		}
		for _, c := range z.Cards {
			if c.InstanceID == id {
				cards = append(cards, c)
				out = append(out, id)
			}
		}
	}
	if len(cards) == 0 {
		return nil
	}
	perm.Zone = ZoneOutside
	g.GrantCastPermissionToCardsForEffect(perm, cards)
	return out
}

// foreignOutsideForCastLocked is foreignHandForCastLocked for an outside
// container: the sideboard of another seat that holds cardID, when p holds a
// stored ScopeCards permission naming that card object there, or nil.
//
// Caller must hold g.mu.
func (g *Game) foreignOutsideForCastLocked(p *Player, cardID uuid.UUID) *Zone {
	for _, other := range g.Seats {
		if other == nil || other == p || other.Sideboard == nil {
			continue
		}
		for _, card := range other.Sideboard.Cards {
			if card.InstanceID != cardID {
				continue
			}
			if g.storedOutsidePermissionLocked(p, card) == nil {
				return nil
			}
			return other.Sideboard
		}
	}
	return nil
}

// storedOutsidePermissionLocked is the first live stored ScopeCards
// permission of p's that names `card` outside the game, or nil. A standing
// permission over the container is a right over the holder's own cards
// (Wish, The Holodeck) and never reaches another player's.
//
// Caller must hold g.mu.
func (g *Game) storedOutsidePermissionLocked(p *Player, card Card) *CastPermission {
	for i := range p.CastPermissions {
		perm := &p.CastPermissions[i]
		if perm.Scope != ScopeCards || !perm.CoversCard(card, ZoneOutside) {
			continue
		}
		if g.CastPermissionActiveForEffect(perm, p.ID) {
			return perm
		}
	}
	return nil
}
