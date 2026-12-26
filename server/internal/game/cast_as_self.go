package game

import (
	"slices"

	"github.com/google/uuid"
)

// cast_as_self.go — a card's own cast-as permission (S82 GAP10 seam S10-01,
// #6479):
//
//	Enolc, Perfect Clone  "If Enolc isn't a commander, you may cast it as
//	                       though it was a copy of any of your commanders."
//
// The other cast-as permissions are statics of a permanent, a plane or a
// vanguard over OTHER cards (cast_as.go). This one is the card's about
// itself (CastAsPermission.Self): it works wherever its owner may begin to
// cast it (CR 113.6: the ability says it is cast), reaches only that card,
// and is gone while the card is a commander. The card it may be cast as is
// one of its owner's commanders (CastAsYourCommander), named on the closed
// card-name prompt over their names, and from then on it is that card
// exactly as any card cast as another is (the copy of the commander's
// values, its name included, on the stack and as the permanent it becomes).
// Data only, read through CatalogCastAs, as every other permission is.

// castAsGrantsForCardLocked is castAsGrantsLocked with `card`'s own
// permissions added: the grants that may reach `card` for `player`.
//
// Caller must hold g.mu.
func (g *Game) castAsGrantsForCardLocked(player uuid.UUID, card *Card) []castAsGrant {
	out := g.castAsGrantsLocked(player)
	if card == nil || card.CastAs != nil {
		return out
	}
	return append(out, g.castAsSelfGrantsLocked(player, card, catalogAbilityKeyOf(card))...)
}

// castAsHasSelfGrantLocked is whether castAsSelfGrantsLocked would
// return anything for `card`, without keeping `card` (#3615).
func (g *Game) castAsHasSelfGrantLocked(player uuid.UUID, card *Card) bool {
	if CatalogCastAs == nil || card == nil || card.Owner != player || card.IsCommander || card.IsToken() {
		return false
	}
	key := catalogAbilityKeyOf(card)
	if key == "" {
		return false
	}
	for _, perm := range CatalogCastAs(key) {
		if perm.Self {
			return true
		}
	}
	return false
}

// castAsSelfGrantsLocked are the Self permissions the catalog key `key`
// declares, for `card` and `player`: its owner, while it is not a commander.
func (g *Game) castAsSelfGrantsLocked(player uuid.UUID, card *Card, key string) []castAsGrant {
	if CatalogCastAs == nil || key == "" || card.Owner != player || card.IsCommander || card.IsToken() {
		return nil
	}
	var out []castAsGrant
	for i, perm := range CatalogCastAs(key) {
		if !perm.Self {
			continue
		}
		gr := castAsGrant{perm: perm, source: card, slot: i}
		if perm.To == CastAsYourCommander {
			gr.allowed = g.commanderOracleIDsLocked(player)
		}
		out = append(out, gr)
	}
	return out
}

// commanderOracleIDsLocked are the oracle IDs of `player`'s commanders,
// wherever they are (CR 903.3: the designation stays with the card), once
// each.
func (g *Game) commanderOracleIDsLocked(player uuid.UUID) []string {
	var out []string
	g.eachIndexedZoneLocked(func(_ cardSlot, _ int, z *Zone) bool {
		for i := range z.Cards {
			c := &z.Cards[i]
			if !c.CommanderForEffect() || c.Owner != player || IsTokenPtr(c) {
				continue
			}
			id := c.OracleID
			if c.CastAs != nil {
				id = c.CastAs.Own.OracleID
			}
			if id != "" && !slices.Contains(out, id) {
				out = append(out, id)
			}
		}
		return false
	})
	return out
}

// castAsSelfStillAllowedLocked is castAsStillAllowedLocked for a card
// declared under its own permission: the slot is read off its own values.
func (g *Game) castAsSelfStillAllowedLocked(playerID uuid.UUID, card Card, zone ZoneKind) bool {
	rec := card.CastAs
	grants := g.castAsSelfGrantsLocked(playerID, &card, rec.Own.OracleID)
	for _, gr := range grants {
		if gr.slot != rec.Slot || !g.castAsReaches(gr, rec.Own, zone) {
			continue
		}
		return castAsTargetAllowed(gr, rec.Own, FactsOfCatalogCard(card))
	}
	return false
}

// ownsSelfCastAsCardOffHandLocked reports whether `player` owns a card in a
// graveyard or exile whose own permission (Self) could reach it, so the
// view walks those zones for its declaration row too.
func (g *Game) ownsSelfCastAsCardOffHandLocked(player uuid.UUID) bool {
	if CatalogCastAs == nil {
		return false
	}
	zones := []*Zone{g.Exile}
	if p := g.playerByIDLocked(player); p != nil {
		zones = append(zones, p.Graveyard)
	}
	for _, z := range zones {
		if z == nil {
			continue
		}
		for i := range z.Cards {
			c := &z.Cards[i]
			if c.Owner == player && c.CastAs == nil && len(g.castAsSelfGrantsLocked(player, c, catalogAbilityKeyOf(c))) > 0 {
				return true
			}
		}
	}
	return false
}
