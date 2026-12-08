package game

import "github.com/google/uuid"

// archenemy_outside_scheme.go — "Choose a scheme and set it into motion"
// from outside the game (The Archenemy's Charm, S82 GAP9 Q23, #6479).
//
// The owner's Q23 reading (docs/rulings/un-readings.md): the chosen scheme
// comes from the catalog, outside the game, and is set in motion by its
// caster under ADR 0231's rules even when the caster is not the archenemy.
// Afterwards it leaves the game, since there is no scheme deck to return it
// to.
//
// The scheme is minted from its catalog template (CR 707.13's Oracle
// reference is the C2 catalog, catalog_card_copy.go) as a real card that
// was never in a deck: Card.NotFromStartingDeck, which conjure sets for the
// same reason. It is turned face up in the caster's command zone and
// announced exactly as a scheme from a scheme deck is (CR 701.32b,
// turnSchemeFaceUpLocked), so its "when you set this scheme in motion"
// ability triggers. Where a scheme would next go to the bottom of a scheme
// deck (CR 701.33b, 704.6e: abandoned, or a non-ongoing scheme whose
// ability has left the stack), schemeToBottomLocked removes one of these
// from the game instead. No new state: the snapshot shape is unchanged.
//
// "Schemes can't be set in motion this turn" (All in Good Time) stops it
// as it stops every set in motion. A pending "set N schemes in motion
// instead" (Plots That Span Centuries) names the archenemy's own scheme
// deck and is not used up by this one.

// SetCatalogSchemeInMotionForEffect sets the catalog scheme `oracleID` in
// motion for `player` from outside the game. Reports whether it was: false
// for a player not in the game, no catalog, a card that is not a scheme, or
// a turn in which schemes can't be set in motion.
//
// Caller must hold g.mu (write).
func (g *Game) SetCatalogSchemeInMotionForEffect(player uuid.UUID, oracleID string) bool {
	p := g.playerByIDLocked(player)
	if p == nil || p.Eliminated || g.schemesCantBeSetInMotionLocked() {
		return false
	}
	t, ok := CatalogTemplateForEffect(oracleID)
	if !ok || !IsScheme(t) {
		return false
	}
	c := t
	c.InstanceID = uuid.New()
	g.noteCreatedSourceLocked(c.InstanceID)
	c.Stickers = nil
	c.LostLastCounter = false
	c.Tapped = false
	c.KnownBy = nil
	c.NotFromStartingDeck = true
	g.turnSchemeFaceUpLocked(p, c)
	return true
}
