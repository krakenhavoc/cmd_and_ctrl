package game

import "github.com/google/uuid"

// companion_old.go — S82 GAP10 seam S10-03 (#6479): "Old Companion"
// (The Companion of the Wilds):
//
//	"Old Companion — Your starting deck contains only cards from WOE, WOC,
//	 and playtest cards. (You may cast this from outside the game if this
//	 is companion without paying {3} first.)"
//
// The deck half is the companion condition (internal/deck). The game half
// is a cast: while the card waits in its owner's companion container
// (Player.Companion, ZoneOutside, companion.go), its owner may cast it
// straight from there, at its normal timing and for its own costs, instead
// of first taking the {3} special action that puts it into their hand
// (CR 116.2g, 702.139a). The special action is still offered beside it.
//
// It is a DERIVED permission, as a card's own "You may cast this card from
// exile" is (cast_from_exile_own_text.go): the card's presence in the
// container is the duration, so nothing reaches Player.CastPermissions,
// the snapshot or Clone. castPermissionLocked hands it out, so CastSpell's
// gate, the view's cast stamps and the legal-move enumerator read one
// answer. The card leaves the container for the stack as it is cast (CR
// 601.2a), which is what makes it once per game: a companion never
// returns there (CR 702.139c).
//
// It is a catalog field read through a package-level hook, as
// CommanderTaxInLife is: nothing new is reachable from Game.

// CatalogOldCompanion is the catalog hook for a companion its owner may
// cast from outside the game (CardDef.OldCompanion); carddef.go's init
// wires it. Nil (no catalog) means no card is one.
var CatalogOldCompanion func(oracleID string) bool

// isOldCompanion reports whether c's catalog definition prints Old
// Companion.
func isOldCompanion(c Card) bool {
	if CatalogOldCompanion == nil {
		return false
	}
	key := CatalogKey(c)
	return key != "" && CatalogOldCompanion(key)
}

// oldCompanionPermissionLocked is the permission Old Companion gives the
// card's owner over the card as it waits in their companion container, or
// nil: it must be a revealed companion still in that container, Old
// Companion must be on it, and the owner must be making their own
// decisions (ADR 0167 §5, outsidePoolOpenLocked).
//
// Caller must hold g.mu.
func (g *Game) oldCompanionPermissionLocked(playerID uuid.UUID, card Card) *CastPermission {
	if card.Owner != playerID || !card.IsCompanion || !isOldCompanion(card) {
		return nil
	}
	p := g.playerByIDLocked(playerID)
	if p == nil || p.Companion == nil || !p.Companion.Contains(card.InstanceID) || !g.outsidePoolOpenLocked(playerID) {
		return nil
	}
	return &CastPermission{
		Player:     playerID,
		Zone:       ZoneOutside,
		Scope:      ScopeCards,
		Cards:      []PermissionCardRef{{ID: card.InstanceID, Epoch: card.ObjectEpoch}},
		Duration:   IndefiniteDuration(),
		CastOnly:   true,
		Source:     card.InstanceID,
		SourceName: card.Name,
		Label:      card.Name + " — Old Companion: cast it from outside the game",
	}
}

// anyOldCompanionLocked is AnyCastPermissionsForEffect's fast positive for
// the derived permission above: some seat's companion container holds an
// Old Companion.
//
// Caller must hold g.mu.
func (g *Game) anyOldCompanionLocked() bool {
	if CatalogOldCompanion == nil {
		return false
	}
	for _, p := range g.Seats {
		if p == nil || p.Companion == nil {
			continue
		}
		for i := range p.Companion.Cards {
			if isOldCompanion(p.Companion.Cards[i]) {
				return true
			}
		}
	}
	return false
}

// LookupCompanionCardForEffect finds a card waiting in ANY seat's
// companion container. Read-only, for the view and the legal-move
// enumerator, which stamp and offer Old Companion's cast; effects cannot
// reach the container (CR 400.11c).
//
// Caller must hold g.mu (read or write).
func (g *Game) LookupCompanionCardForEffect(cardID uuid.UUID) (Card, bool) {
	for _, p := range g.Seats {
		if p == nil || p.Companion == nil {
			continue
		}
		for _, c := range p.Companion.Cards {
			if c.InstanceID == cardID {
				return c, true
			}
		}
	}
	return Card{}, false
}
