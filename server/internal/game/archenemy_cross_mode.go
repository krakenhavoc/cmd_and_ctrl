package game

import "github.com/google/uuid"

// archenemy_cross_mode.go is GAP7 seam S7-23 (#6479), the scheme half of
// "cross-mode references": an ability that changes how a scheme is set in
// motion, rather than a scheme simply being set in motion by CR 904.9's
// turn-based action. Built on ADR 0231 (owner answer Q4: Archenemy is
// built, the archenemy alone sets schemes in motion). Plain data on
// Player and plain walks; no route from Game to a func. The rules,
// quoted from the September 25, 2026 edition AGENTS.md §6 pins:
//
//	701.32b To set a scheme in motion, move it off the top of your
//	        scheme deck if it's on top of your scheme deck and turn it
//	        face up if it isn't face up. That scheme is considered to
//	        have been set in motion even if neither of these actions was
//	        performed on it.
//	701.32c Schemes may only be set in motion one at a time. If a
//	        player is instructed to set multiple schemes in motion, that
//	        player sets a scheme in motion that many times.
//	614.5.  A replacement effect doesn't invoke itself repeatedly; it
//	        gets only one opportunity to affect an event or any modified
//	        events that may replace that event.
//
// The pieces:
//
//   - "The next time you would set a scheme in motion, set N schemes in
//     motion instead" (Plots That Span Centuries) is a one-shot
//     replacement recorded as N in Player.SchemesInMotionInstead.
//     SetSchemeInMotionForEffect, the one path every set in motion takes,
//     uses up the oldest and sets N schemes in motion one at a time
//     (701.32c). Each of those N is a set in motion of its own, which a
//     second pending replacement may still replace (614.5 keeps only the
//     used one from applying again).
//   - "Set that scheme in motion again" (My Laughter Echoes) is 701.32b
//     on a scheme that is already face up: nothing moves, and it is set
//     in motion all the same, so its "when you set this scheme in motion"
//     ability triggers again.
//
// The other S7-23 references (the interplanar battlefield, a scheme set in
// motion by a player with no scheme deck, conspiracies and the Unknown
// Event's plane effects) belong to GAP7 batch f245, which also waits on
// seam S7-22, and are not built here.

// SetSchemesInMotionInsteadNextForEffect records "the next time you would
// set a scheme in motion, set n schemes in motion instead" for `player`.
// Only an archenemy sets schemes in motion (CR 701.32a), so anyone else
// records nothing. Reports whether it was recorded.
//
// Caller must hold g.mu (write).
func (g *Game) SetSchemesInMotionInsteadNextForEffect(player uuid.UUID, n int) bool {
	p := g.playerByIDLocked(player)
	if p == nil || !p.Archenemy || p.Eliminated || n < 1 {
		return false
	}
	p.SchemesInMotionInstead = append(p.SchemesInMotionInstead, n)
	return true
}

// SchemesInMotionInsteadPending is `player`'s pending replacements, oldest
// first, as a copy (the test seam).
//
// Caller must hold g.mu.
func (g *Game) SchemesInMotionInsteadPending(player uuid.UUID) []int {
	p := g.playerByIDLocked(player)
	if p == nil {
		return nil
	}
	return append([]int(nil), p.SchemesInMotionInstead...)
}

// replaceSetInMotionLocked applies p's oldest pending "set N schemes in
// motion instead" to a set in motion p was about to perform. It reports
// whether there was one to apply, and if so whether any scheme was set in
// motion in its place.
//
// Caller must hold g.mu (write).
func (g *Game) replaceSetInMotionLocked(p *Player) (replaced, set bool) {
	if len(p.SchemesInMotionInstead) == 0 {
		return false, false
	}
	n := p.SchemesInMotionInstead[0]
	p.SchemesInMotionInstead = append([]int(nil), p.SchemesInMotionInstead[1:]...)
	for range n {
		if g.SetSchemeInMotionForEffect(p.ID) {
			set = true
		}
	}
	return true, set
}

// SetThatSchemeInMotionAgainForEffect is CR 701.32b for one named scheme
// of `player`'s ("set that scheme in motion again"): face up already, it
// stays where it is and is set in motion again; face down in the scheme
// deck, it is taken out and turned face up. Either way EventSetInMotion
// announces it. A pending "set N schemes in motion instead" replaces it.
// Only an archenemy sets their own schemes in motion (CR 701.32a, 314.5).
// Reports whether a scheme was set in motion.
//
// Caller must hold g.mu (write).
func (g *Game) SetThatSchemeInMotionAgainForEffect(player, scheme uuid.UUID) bool {
	p := g.playerByIDLocked(player)
	if p == nil || !p.Archenemy || p.Eliminated || scheme == uuid.Nil {
		return false
	}
	c, owner := g.faceUpSchemeLocked(scheme)
	inDeck := false
	if c == nil && p.SchemeDeck != nil {
		for i := range p.SchemeDeck.Cards {
			if p.SchemeDeck.Cards[i].InstanceID == scheme {
				inDeck = true
				break
			}
		}
	}
	if (c == nil || owner != p) && !inDeck {
		return false
	}
	// "Schemes can't be set in motion this turn" (All in Good Time).
	if g.schemesCantBeSetInMotionLocked() {
		return false
	}
	if replaced, set := g.replaceSetInMotionLocked(p); replaced {
		return set
	}
	if inDeck {
		moved, err := p.SchemeDeck.Remove(scheme)
		if err != nil {
			return false
		}
		g.turnSchemeFaceUpLocked(p, moved)
		return true
	}
	g.EmitEvent(Event{Kind: EventSetInMotion, Actor: p.ID, CardID: c.InstanceID, PublicNames: map[uuid.UUID]string{c.InstanceID: c.Name}})
	return true
}

// SchemeIsOngoingForEffect reports whether the scheme with instance ID id
// is an ongoing scheme, wherever it is now (face up, or back in a scheme
// deck: a scheme's type line never changes). False for anything that is
// not a scheme.
//
// Caller must hold g.mu.
func (g *Game) SchemeIsOngoingForEffect(id uuid.UUID) bool {
	if c, _ := g.faceUpSchemeLocked(id); c != nil {
		return IsOngoingScheme(*c)
	}
	for _, p := range g.Seats {
		if p == nil || p.SchemeDeck == nil {
			continue
		}
		for _, c := range p.SchemeDeck.Cards {
			if c.InstanceID == id {
				return IsOngoingScheme(c)
			}
		}
	}
	return false
}
