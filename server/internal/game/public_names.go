package game

import "github.com/google/uuid"

// Event.PublicNames: the names a log line needs after the object is gone
// (#3609).
//
// The public log resolves a line's card against the viewer's CURRENT
// view, so a token that has since ceased to exist (CR 111.7, CR 704.5d)
// is in no zone and its lines read "a card". Nothing about a token is
// hidden — mintTokenLocked makes every seat a knower — so there is
// nothing to protect by forgetting it. The name rides the event that
// mentions the token, captured while the token can still be found, and
// the log falls back to it only when the view has no such card.
//
// It is carried on the event rather than in a per-game map for one
// reason: events already survive Clone, undo (RestoreFrom truncates the
// list), persistence and the log fold's cache, and a side table would
// have to be taught each of them.
//
// Only a token that is face up and known to every seat is captured. A
// hidden-zone or face-down card is never named here, which is what keeps
// the fallback fail-closed.
//
// A card can also outlive its name (#7646): a double-faced card turns
// over, an Adventure is its creature again once it resolves, and a copy
// that dies is itself again. The view then has the card under another
// name, so Event.NamesThen keeps the one it had. It is a field of its own
// because it is no fallback: the log reads it only for a card the view
// still has, and prints it only to a viewer who may identify that card.

// publicNameOfLocked is the name a card may be printed under in the log
// after it has gone, or "" when it may not be. Caller must hold g.mu.
func (g *Game) publicNameOfLocked(c *Card) string {
	if c == nil || !IsTokenPtr(c) || c.FaceDown {
		return ""
	}
	for _, s := range g.Seats {
		if !c.IsKnownTo(s.ID) {
			return ""
		}
	}
	return EffectiveOf(c).Name
}

// nameThenOfLocked is the name to keep for c, a nontoken card in zone, or
// "" when it may not be named or is not worth keeping. An ordinary card's
// name never changes, so only a card with more than one face, a copy, or a
// spell (a permanent spell can enter as a copy) is kept, and only face up,
// in a public zone and known to every seat. Caller must hold g.mu.
func (g *Game) nameThenOfLocked(c *Card, zone ZoneKind) string {
	if len(c.Faces) <= 1 && c.PrintedSelf == nil && zone != ZoneStack {
		return ""
	}
	if IsTokenPtr(c) || c.FaceDown || zone == ZoneHand || zone == ZoneLibrary {
		return ""
	}
	for _, s := range g.Seats {
		if !c.IsKnownTo(s.ID) {
			return ""
		}
	}
	return EffectiveOf(c).Name
}

// stampPublicNamesLocked records, on ev, the public name of every token
// it references that is still findable, and the name then of every card
// whose name can change (NamesThen). A name already on the event
// (a caller that captured it before removing the object) is kept.
func (g *Game) stampPublicNamesLocked(ev *Event) {
	for _, id := range [...]uuid.UUID{ev.CardID, ev.Target, ev.Source} {
		if id == uuid.Nil {
			continue
		}
		if _, ok := ev.PublicNames[id]; ok {
			continue
		}
		z, pos := g.locateCardLocked(id)
		if z == nil || pos < 0 || pos >= len(z.Cards) {
			continue
		}
		name := g.publicNameOfLocked(&z.Cards[pos])
		if name == "" {
			if then := g.nameThenOfLocked(&z.Cards[pos], z.Kind); then != "" {
				if ev.NamesThen == nil {
					ev.NamesThen = make(map[uuid.UUID]string, 2)
				}
				ev.NamesThen[id] = then
			}
			continue
		}
		if ev.PublicNames == nil {
			ev.PublicNames = make(map[uuid.UUID]string, 2)
		}
		ev.PublicNames[id] = name
	}
}
