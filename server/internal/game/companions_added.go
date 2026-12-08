package game

import "github.com/google/uuid"

// companions_added.go — S82 GAP9 seam S9-05 (#6479): companions added in
// the middle of a game, and a triggered ability's "if it's the first time
// this ability has resolved this game".
//
//	The Keeper of Kaldra  "When The Keeper of Kaldra enters the battlefield,
//	                       if it's the first time this ability has resolved
//	                       this game, add Helm of Kaldra, Shield of Kaldra,
//	                       and Sword of Kaldra as your companions. (You can
//	                       pay {3} to put one into your hand from outside the
//	                       game, once each. Use tokens to represent those
//	                       cards.)"
//
// A companion is a card outside the game in Player.Companion (companion.go,
// ADR 0172). That container was always a zone, so it holds any number of
// cards, and each IsCompanion card in it offers the companion special
// action on its own (CompanionOffer; the card leaving the container is its
// "once"). Adding companions is minting the named cards from the card
// database (OutsideCollection, CR 707.13's Oracle reference, the owner's
// Q2 a) into that container, owned by the player, revealed to the table as
// the starting companion is (revealCompanionsLocked). The view lists every
// companion waiting (PlayerView.companions), not only the first.
//
// The resolution memory is data in Game.OnlyOnceTriggered, under keys of
// its own (resolvedThisGameKey) that no trigger key can equal: it names the
// physical card (its instance ID, which a zone change keeps), since "this
// game" outlives the object (CR 400.7). No field, no func reachable from
// Game: the closure census does not move, and the snapshot already carries
// the map.

// AddCompanionsFromOutsideForEffect adds, as `player`'s companions, a card
// from the card database for each name in `names` (a name the database
// does not know is skipped), and answers the cards added. Each is revealed
// to every seated player.
//
// Caller must hold g.mu (write).
func (g *Game) AddCompanionsFromOutsideForEffect(player uuid.UUID, names []string) []uuid.UUID {
	p := g.playerByIDLocked(player)
	if p == nil || p.Eliminated || OutsideCollection == nil {
		return nil
	}
	var all []uuid.UUID
	for _, s := range g.Seats {
		if s != nil {
			all = append(all, s.ID)
		}
	}
	var out []uuid.UUID
	for _, name := range names {
		template, ok := OutsideCollection.Named(name)
		if !ok {
			continue
		}
		c := template
		c.InstanceID = uuid.New()
		g.noteCreatedSourceLocked(c.InstanceID)
		c.Owner = player
		c.Controller = player
		c.IsSideboard = false
		c.IsCommander = false
		c.IsCompanion = true
		c.NotFromStartingDeck = true
		c.Counters = nil
		c.Stickers = nil
		c.CounterStampedAt = nil
		c.LostLastCounter = false
		c.Tapped = false
		c.ClearKnown()
		c.AddKnowersAll(all)
		if p.Companion == nil {
			p.Companion = newZone(ZoneOutside, p.ID)
		}
		p.Companion.PushTop(c)
		out = append(out, c.InstanceID)
		g.EmitEvent(Event{
			Kind:   EventCompanionRevealed,
			Actor:  p.ID,
			CardID: c.InstanceID,
			Label:  c.Name,
		})
	}
	return out
}

// resolvedThisGameKey is the Game.OnlyOnceTriggered key of "the ability
// `key` of the card `card` has resolved this game". Trigger keys are
// ObjectTallyKey's (an ID, an epoch and a key joined by "|"), which never
// start with this prefix.
func resolvedThisGameKey(card uuid.UUID, key string) string {
	return "resolved-this-game|" + card.String() + "|" + key
}

// ResolvedThisGameForEffect reports whether the ability `key` of the card
// `card` has resolved this game (NoteResolvedThisGameForEffect).
//
// Caller must hold g.mu.
func (g *Game) ResolvedThisGameForEffect(card uuid.UUID, key string) bool {
	return g.OnlyOnceTriggered[resolvedThisGameKey(card, key)] > 0
}

// NoteResolvedThisGameForEffect records that the ability `key` of the card
// `card` has resolved: "if it's the first time this ability has resolved
// this game" is false for it from now on, whatever zones the card passes
// through.
//
// Caller must hold g.mu (write).
func (g *Game) NoteResolvedThisGameForEffect(card uuid.UUID, key string) {
	if g.OnlyOnceTriggered == nil {
		g.OnlyOnceTriggered = make(map[string]int)
	}
	g.OnlyOnceTriggered[resolvedThisGameKey(card, key)]++
}
