package game

import "github.com/google/uuid"

// cast_named_copy_now.go — S82 #6479 (batch f255): "Cast a copy of one of the
// following cards chosen at random" (Tibalt the Chaotic).
//
// The copy is made outside the game from the database's record of the named
// card (CR 707.13, as CopyNamedFromCollectionUntilYourNextEndStepForEffect
// does for Garth One-Eye and Discord), but the cast is the effect's own
// instruction inside the resolution (CR 608.2g): timing is ignored, the
// copy's own mana cost is PAID (no free cast, no any-type mana), and the
// player must cast it if able, so the empty answer is refused while a
// legal cast exists (ResolutionCastOffer.Must). A copy that is not cast
// (nothing legal, or no open resolution) lapses at end of turn and ceases to
// exist (CR 704.5e).

// CastNamedCopyFromCollectionNowForEffect creates a copy of the card the
// database names `name` for `player`, who owns it, and offers its paid,
// required cast during the resolution that calls it. It answers the copy's
// ID, ErrNotConjurable when no card has that name, and ErrPlayerNotFound for
// a player not in the game.
//
// Caller must hold g.mu (write).
func (g *Game) CastNamedCopyFromCollectionNowForEffect(player, source uuid.UUID, sourceName, name string) (uuid.UUID, error) {
	p := g.playerByIDLocked(player)
	if p == nil || p.Eliminated {
		return uuid.Nil, ErrPlayerNotFound
	}
	if OutsideCollection == nil {
		return uuid.Nil, ErrNotConjurable
	}
	template, ok := OutsideCollection.Named(name)
	if !ok {
		return uuid.Nil, ErrNotConjurable
	}
	cp := g.newCardCopyLocked(template, p.ID)
	cp.AddKnower(p.ID)
	if p.Sideboard == nil {
		p.Sideboard = newZone(ZoneOutside, p.ID)
	}
	p.Sideboard.PushTop(cp)
	perm := CastPermission{
		Player:     p.ID,
		Zone:       ZoneOutside,
		Duration:   g.UntilEndOfTurnDuration(),
		Timing:     TimingFlash,
		CastOnly:   true,
		Faces:      namedFaces(cp, name),
		Source:     source,
		SourceName: sourceName,
		Label:      sourceName + " — cast a copy of " + name,
	}
	// The permission is stored first: the offer reads it, and a card outside
	// the game is in no zone the offer could stamp it over. With no
	// resolution open the permission alone is the window.
	g.GrantCastPermissionToCardsForEffect(perm, []Card{cp})
	g.OfferResolutionCastForEffect(ResolutionCastOffer{
		Chooser:     p.ID,
		Source:      source,
		Reason:      sourceName,
		Cards:       []uuid.UUID{cp.InstanceID},
		Keyword:     MayCastKeywordPaidCast,
		AcceptLabel: "Cast " + name,
		Must:        true,
	})
	return cp.InstanceID, nil
}
