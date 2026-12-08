package game

import "github.com/google/uuid"

// secret_commanders.go — S82 GAP10 seam S10-03 (#6479): secret
// commanders. Command From the Shadows, a conspiracy:
//
//	"(Start the game with this conspiracy face up in the command zone.)
//	 Players play with each of their commanders face down and secret
//	 until they cast them for the first time."
//
// The rule is about who may know a card, so it is data the engine already
// carries: a card's KnownBy set, which the view's per-viewer redaction
// reads (protocol.FilterViewFor: a non-knower sees a back with no name,
// types, colours, cost or commander mark). As the game begins
// (beginPregameLocked) every commander card in a command zone is known to
// every seated player, CR 400.2's public zone; at a table where this
// conspiracy is in play each one is known to its owner alone instead.
// Casting it puts it on the stack, a public zone, so every player learns
// it (markCardKnownInZoneLocked) and keeps knowing it wherever it goes
// afterwards: the first cast is the reveal. The lobby's seat line hides
// the commanders too (internal/lobby, CardsMakeCommandersSecret).
//
// "At the table" means some seat starts the game with the conspiracy: in
// its sideboard before the game begins, face up among its conspiracies
// once it has (ADR 0227). It is read through a catalog hook, as
// CommanderTaxInLife is: nothing new is reachable from Game.

// CatalogSecretCommanders is the catalog hook for a conspiracy whose
// static makes every player's commanders secret until first cast
// (CardDef.SecretCommanders); carddef.go's init wires it. Nil (no
// catalog) means none does.
var CatalogSecretCommanders func(oracleID string) bool

// makesCommandersSecret reports whether c is a conspiracy that makes
// commanders secret.
func makesCommandersSecret(c *Card) bool {
	if CatalogSecretCommanders == nil || !IsConspiracy(*c) || c.FaceDown {
		return false
	}
	key := CatalogKey(*c)
	return key != "" && CatalogSecretCommanders(key)
}

// CardsMakeCommandersSecret reports whether a deck's cards include such a
// conspiracy (its sideboard, where a conspiracy is listed). The lobby asks
// it of a seat's deck as the deck is seated.
func CardsMakeCommandersSecret(cards []Card) bool {
	for i := range cards {
		if makesCommandersSecret(&cards[i]) {
			return true
		}
	}
	return false
}

// SecretCommanders reports whether this game's commanders are secret
// until first cast. Takes the read lock.
func (g *Game) SecretCommanders() bool {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.secretCommandersLocked()
}

// secretCommandersLocked reports whether some seat starts the game with a
// conspiracy that makes commanders secret: face up among its conspiracies,
// or still in its sideboard before the game begins.
//
// Caller must hold g.mu.
func (g *Game) secretCommandersLocked() bool {
	for _, p := range g.Seats {
		if p == nil {
			continue
		}
		for _, z := range []*Zone{p.Emblems, p.Sideboard} {
			if z == nil {
				continue
			}
			for i := range z.Cards {
				if makesCommandersSecret(&z.Cards[i]) {
					return true
				}
			}
		}
	}
	return false
}

// commandZoneKnowersLocked is who learns `c`, a card in p's command zone,
// as the game begins: every seated player (CR 400.2), or for a commander
// at a table with secret commanders its owner alone.
//
// Caller must hold g.mu.
func (g *Game) commandZoneKnowersLocked(p *Player, c *Card, all []uuid.UUID, secret bool) []uuid.UUID {
	if secret && c.IsCommander {
		return []uuid.UUID{p.ID}
	}
	return all
}

// commanderRevealedLocked reports whether every seated player knows the
// commander `c`: it has been revealed, by a first cast or by going to any
// public zone.
//
// Caller must hold g.mu.
func (g *Game) commanderRevealedLocked(c *Card) bool {
	for _, p := range g.Seats {
		if p == nil || p.Eliminated {
			continue
		}
		if !c.IsKnownTo(p.ID) {
			return false
		}
	}
	return true
}
