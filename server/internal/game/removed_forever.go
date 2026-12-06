package game

import "github.com/google/uuid"

// removed_forever.go — AWOL (S82 GAP7 f177, #6479): "Exile target attacking
// creature. Then remove it from the game. Then put it into the
// absolutely-removed-from-the-freaking-game-forever zone."
//
// Exile is what "remove from the game" means today, so the first two steps
// are one exile. The third zone is one no effect can name, look in, count or
// move a card out of: nothing in the Comprehensive Rules refers to it, so
// the card is simply taken out of every zone, the way CR 704.5d takes a
// token out, and announced as a move to nowhere. It cannot come back
// (a flicker, Riftsweeper or "return target exiled card" finds nothing).
// Nothing is kept: the game has no use for the object and nothing may ask
// for it.

// RemoveFromGameForeverForEffect takes the card out of exile and out of the
// game for good. It does nothing, and reports false, for a card that is not
// in exile (a commander a replacement sent to the command zone is not in
// the zone this step puts cards into). Caller must hold g.mu.
func (g *Game) RemoveFromGameForeverForEffect(cardID uuid.UUID) bool {
	if g.Exile == nil {
		return false
	}
	name := ""
	if _, pos := g.locateCardLocked(cardID); pos >= 0 && pos < len(g.Exile.Cards) && g.Exile.Cards[pos].InstanceID == cardID {
		name = g.publicNameOfLocked(&g.Exile.Cards[pos])
	}
	if _, err := g.Exile.Remove(cardID); err != nil {
		return false
	}
	ev := Event{Kind: EventZoneMove, CardID: cardID, OldZone: ZoneExile}
	if name != "" {
		ev.PublicNames = map[uuid.UUID]string{cardID: name}
	}
	g.EmitEvent(ev)
	return true
}
