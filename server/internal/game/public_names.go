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
// A copy of a spell is the other object with that life (#7596): it is on
// the stack for every seat to read, and it ceases to exist as it leaves
// (CR 707.10a), so its own "resolved" line outlives it at once.
//
// Only a token or a spell copy that is face up and known to every seat is
// captured. A hidden-zone or face-down card is never named here, which is
// what keeps the fallback fail-closed.
//
// A player who leaves the game takes every card they own with them (CR
// 800.4a), so their EventPlayerEliminated carries the names of all of those
// that are public, and the log gives them to the lines it already has.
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
	if c == nil || (!IsTokenPtr(c) && !g.isSpellCopyLocked(c.InstanceID)) {
		return ""
	}
	return g.nameIfPublicLocked(c)
}

// nameIfPublicLocked is the name of a card that is face up and known to
// every seat, and "" for any other. For a caller that already knows the
// object is a token or a spell copy. Caller must hold g.mu.
func (g *Game) nameIfPublicLocked(c *Card) string {
	if c == nil || c.FaceDown {
		return ""
	}
	for _, s := range g.Seats {
		if !c.IsKnownTo(s.ID) {
			return ""
		}
	}
	return EffectiveOf(c).Name
}

// isSpellCopyLocked reports whether id is a copy of a spell on the stack:
// one waiting to resolve, the one resolving, or one whose resolution is
// parked behind its own prompt (Council's Judgment's vote), when neither
// StackMeta nor the resolving slot need hold it. Caller must hold g.mu.
func (g *Game) isSpellCopyLocked(id uuid.UUID) bool {
	if g.stackCopyLocked(id) {
		return true
	}
	t := g.pausedResolutionTail
	return t != nil && t.item != nil && t.item.ID == id && t.isSpell() && t.item.IsCopy
}

// spellCopyNamesLocked is the PublicNames of an event about the spell copy
// id, read while the copy is still on the stack: nil when it is not there
// or may not be named. Caller must hold g.mu.
func (g *Game) spellCopyNamesLocked(id uuid.UUID) map[uuid.UUID]string {
	c, ok := g.stackCardLocked(id)
	if !ok {
		return nil
	}
	name := g.nameIfPublicLocked(c)
	if name == "" {
		return nil
	}
	return map[uuid.UUID]string{id: name}
}

// lastPublicNameLocked is the name an earlier event captured for an object
// that is now in no zone, "" when none did. Caller must hold g.mu.
func (g *Game) lastPublicNameLocked(id uuid.UUID) string {
	for i := len(g.Events) - 1; i >= 0; i-- {
		if name := g.Events[i].PublicNames[id]; name != "" {
			return name
		}
	}
	return ""
}

// stampCounterSourceLocked records, on an EventCounterSpell, the card that
// did the countering (Event.CauseSource) and its public name (#7596). item
// is the stack item whose resolution countered: a spell's is its own card,
// an ability's names no card, and its source is read off the EventResolve
// it emitted as it began to resolve. That event is in the log however late
// the counter lands (a "counter it unless you pay" answered after the
// resolution closed, a counter paused on a CR 616 prompt, a restore), where
// the resolving slot is not. A counter with no such item, a sandbox one, is
// left as it is. Caller must hold g.mu.
func (g *Game) stampCounterSourceLocked(ev *Event, item uuid.UUID) {
	if item == uuid.Nil {
		return
	}
	var source uuid.UUID
	for i := len(g.Events) - 1; i >= 0; i-- {
		e := &g.Events[i]
		if e.Kind != EventResolve {
			continue
		}
		if e.CardID == item {
			source = item
			break
		}
		if e.ResolvedStackItemID == item {
			source = e.Source
			break
		}
	}
	if source == uuid.Nil {
		return
	}
	ev.CauseSource = &ObjectRef{ID: source, Epoch: g.cardObjectEpochLocked(source)}
	name := ""
	if z, pos := g.locateCardLocked(source); z == nil {
		name = g.lastPublicNameLocked(source)
	} else if pos >= 0 && pos < len(z.Cards) {
		name = g.publicNameOfLocked(&z.Cards[pos])
	}
	if name == "" {
		return
	}
	if ev.PublicNames == nil {
		ev.PublicNames = make(map[uuid.UUID]string, 2)
	}
	ev.PublicNames[source] = name
}

// departingPublicNamesLocked is the PublicNames of p's departure: the name
// of every card they own that is known to every seat, read
// before CR 800.4a takes the cards out of the game, so the lines already in
// the log keep them. Nil when the departure ends the game, which leaves the
// board where it is (ADR 0060 Decision 5). Caller must hold g.mu.
func (g *Game) departingPublicNamesLocked(p *Player) map[uuid.UUID]string {
	if !g.gameGoesOnWithoutLocked(p) {
		return nil
	}
	var names map[uuid.UUID]string
	add := func(z *Zone) {
		if z == nil {
			return
		}
		for i := range z.Cards {
			c := &z.Cards[i]
			if c.Owner != p.ID {
				continue
			}
			name := g.nameIfPublicLocked(c)
			if c.FaceDown && g.knownToEverySeatLocked(c) {
				// Just revealed (revealFaceDownOwnedByLocked).
				name = c.Name
			}
			if name == "" {
				continue
			}
			if names == nil {
				names = make(map[uuid.UUID]string)
			}
			names[c.InstanceID] = name
		}
	}
	add(g.Battlefield)
	add(g.Stack)
	add(g.Exile)
	add(g.PhasedOut)
	for _, s := range g.Seats {
		add(s.Library)
		add(s.Hand)
		add(s.Graveyard)
		add(s.Command)
		add(s.Companion)
	}
	return names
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
// and spell copy it references that is still findable, and the name then
// of every card whose name can change (NamesThen). A name already on the event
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
