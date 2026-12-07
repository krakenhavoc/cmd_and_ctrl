package game

import "github.com/google/uuid"

// card_copy_outside.go — "create a copy of [a named card]. Cast it without
// paying its mana cost." for a card that is not in the game (The Heron Moon,
// S82 GAP6, #5465: "create a copy of Emrakul, the Promised End").
//
// The copy is made outside the game from the card database (CR 707.13),
// owned by the player who creates it, as CopyNamedFromCollection's copy is,
// but with no cast permission: the caller grants one over it
// (GrantCastPermissionToCardsForEffect) and offers the cast (a mandatory
// resolution cast with no Permission of its own). A copy nobody
// may cast ceases to exist (cardCopySweepSBALocked, CR 704.5e).

// CreateCardCopyOutsideForEffect creates, outside the game, a copy of the card
// the database names `name` for `player`, who owns it, and answers it. It
// answers ErrNotConjurable when no card has that name (or no database is
// installed) and ErrPlayerNotFound for a player not in the game.
//
// Caller must hold g.mu (write).
func (g *Game) CreateCardCopyOutsideForEffect(player uuid.UUID, name string) (Card, error) {
	p := g.playerByIDLocked(player)
	if p == nil || p.Eliminated {
		return Card{}, ErrPlayerNotFound
	}
	if OutsideCollection == nil {
		return Card{}, ErrNotConjurable
	}
	template, ok := OutsideCollection.Named(name)
	if !ok {
		return Card{}, ErrNotConjurable
	}
	cp := g.newCardCopyLocked(template, p.ID)
	cp.AddKnower(p.ID)
	if p.Sideboard == nil {
		p.Sideboard = newZone(ZoneOutside, p.ID)
	}
	p.Sideboard.PushTop(cp)
	return cp, nil
}
