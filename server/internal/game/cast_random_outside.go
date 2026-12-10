package game

import "github.com/google/uuid"

// cast_random_outside.go — S82 GAP9 seam S9-15 (#6479): "Cast a random
// Lesson spell without paying its mana cost. If that spell has X in its mana
// cost, X is 3." (Twenty Lessons).
//
// The card is drawn from the C2 catalog (the owner's answer to Q2), with a
// data filter, on the keyed pick stream, and minted into the caster's outside
// container (Player.Sideboard, ZoneOutside, CR 400.11) as ADR 0198 mints a
// card taken from the card database: a real card the player owns, not from
// their starting deck. It is then cast from there during the resolution
// (CR 608.2g) through the ordinary cast from outside the game
// (cast_outside.go) and the resolution_cast prompt, with a free permission
// ({0}, any timing, cast only) that sets X (CastPermission.XIs, CR 107.3c).
// The instruction has no "may", so the prompt refuses the decline while the
// card can be cast (Must); one that can't be cast (no legal target) stays
// outside the game, as a card a wish takes and does not use.

// withPermissionX is params with X set to the permission's XIs when the card
// being cast has an X in its mana cost (CR 107.3c). Anything else comes back
// as it was.
func withPermissionX(card Card, grant *CastPermission, params CastSpellParams) CastSpellParams {
	if grant == nil || grant.XIs <= 0 {
		return params
	}
	if pc, err := ParseCost(card.ManaCost); err == nil && pc.XSlots > 0 {
		params.XValue = grant.XIs
	}
	return params
}

// CastRandomCatalogCardFromOutsideForEffect draws one catalog card with the
// filter's quality for `player`, puts it in their outside container, and
// offers its free cast during the open resolution, X being xIs when it has
// one (0 leaves X to CR 107.3b's lock). It answers the card's ID, or
// uuid.Nil when no catalog card matches, the pool is not installed, the
// player's outside pool is closed (ADR 0167 §5) or no resolution is open.
//
// Caller must hold g.mu (write).
func (g *Game) CastRandomCatalogCardFromOutsideForEffect(player, source uuid.UUID, sourceName string, f CatalogCardFilter, xIs int) uuid.UUID {
	if !g.resolutionOpen || !g.playerInGameLocked(player) || !g.outsidePoolOpenLocked(player) {
		return uuid.Nil
	}
	template, ok := g.RandomCatalogCardForEffect(RandomDraw{Player: player, Source: source}, f)
	if !ok {
		return uuid.Nil
	}
	id := g.mintFromCollectionLocked(player, template)
	if id == uuid.Nil {
		return uuid.Nil
	}
	perm := g.FreeCastFromOutsidePermission(player, source, sourceName)
	perm.XIs = xIs
	if !g.grantOutsideCastLocked(id, perm) {
		return uuid.Nil
	}
	g.queueResolutionCastLocked(CardCopyOffer{Player: player, Source: source, SourceName: sourceName, Must: true}, []uuid.UUID{id})
	return id
}
