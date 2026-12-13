package game

// library_top_self.go — a card's own "As long as this card is the top card
// of your library, you may look at it any time and you may cast it"
// (Chittering Illuminator, Pearl Lake Warden // Nesting Instinct; S82 seam
// S8-09, #6479).
//
// The ability functions only while the card is on top of its owner's
// library (CR 113.6b: an ability that states which zones it functions in
// functions only from those zones), so nothing is stored: like a permanent's standing permission it is
// derived on every query, here from the top card of the holder's own
// library. Two halves, read through the two doors the engine already has
// for a library's top card: the look (LibraryTopVisibilityLocked, owner
// only, CR 401.5) and the cast (standingCastPermissionsLocked, a standing
// library permission at the top only, whose source is the card itself).
// The permission opens the top card only, which is the card that grants
// it, so it opens nothing else; it ends the moment another card is on top.

import "github.com/google/uuid"

// CatalogCastableFromLibraryTop is the catalog hook for a card's own
// "you may look at it any time and you may cast it" from the top of its
// owner's library, wired at init through CardDef.CastableFromLibraryTop.
// Nil, or false, means the card says nothing.
var CatalogCastableFromLibraryTop func(key string) bool

// libraryTopCastsItselfLocked is the top card of `playerID`'s library when
// that card says it may be looked at and cast from there, or nil.
//
// Caller must hold g.mu.
func (g *Game) libraryTopCastsItselfLocked(playerID uuid.UUID) *Card {
	if CatalogCastableFromLibraryTop == nil {
		return nil
	}
	p := g.playerByIDLocked(playerID)
	if p == nil || p.Eliminated || p.Library == nil || len(p.Library.Cards) == 0 {
		return nil
	}
	top, err := p.Library.Top()
	if err != nil {
		return nil
	}
	if key := CatalogKey(top); key == "" || !CatalogCastableFromLibraryTop(key) {
		return nil
	}
	// The copy the caller gets is made here, after the check, so a top
	// card that says nothing costs no heap copy (#3615).
	out := top
	return &out
}

// libraryTopSelfPermissionLocked is the derived permission the top card of
// p's library grants its owner, when it says so: cast it (not play: a land
// is never this card) from the top of p's own library, at its own timing
// and price.
//
// Caller must hold g.mu.
func (g *Game) libraryTopSelfPermissionLocked(p *Player) (CastPermission, bool) {
	if p == nil {
		return CastPermission{}, false
	}
	top := g.libraryTopCastsItselfLocked(p.ID)
	if top == nil {
		return CastPermission{}, false
	}
	return CastPermission{
		Player:           p.ID,
		Zone:             ZoneLibrary,
		Scope:            ScopeStanding,
		TopOfLibraryOnly: true,
		CastOnly:         true,
		Duration:         WhileInZoneDuration(),
		Source:           top.InstanceID,
		SourceName:       top.Name,
		Label:            "Cast " + top.Name + " from the top of your library",
	}, true
}
