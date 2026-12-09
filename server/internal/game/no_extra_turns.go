package game

import "github.com/google/uuid"

// no_extra_turns.go — S82 GAP10 seam S10-16 (#6479): "It can't cause you to
// take extra turns" (Niv-Mizzet's Diary, the owner's Q27 reading: the
// copy's extra-turn effects give you no extra turn).
//
// The Diary copies an imprinted card and offers its cast; the copy carries
// Card.NoExtraTurnsFor (the Diary's controller), and the spell keeps it on
// the stack. While that spell resolves, TakeExtraTurnsForEffect queues no
// turn for that player: "can't" beats the effect (CR 101.2), and the rest of
// the spell still happens. Data on the card, read off the resolving item, so
// nothing new is reachable from Game.

// MarkNoExtraTurnsForEffect stamps "it can't cause `player` to take extra
// turns" on the object `cardID`. Reports whether it was found.
//
// Caller must hold g.mu (write).
func (g *Game) MarkNoExtraTurnsForEffect(cardID, player uuid.UUID) bool {
	c := g.findCardByIDLocked(cardID)
	if c == nil {
		return false
	}
	c.NoExtraTurnsFor = player
	return true
}

// extraTurnBarredLocked reports whether the spell resolving now can't cause
// `player` to take extra turns. Caller must hold g.mu.
func (g *Game) extraTurnBarredLocked(player uuid.UUID) bool {
	if player == uuid.Nil || !g.resolutionOpen || g.resolving == nil || g.resolving.item == nil {
		return false
	}
	item := g.resolving.item
	if item.Kind != StackItemSpell {
		return false
	}
	c := g.findCardByIDLocked(item.SourceCardID)
	return c != nil && c.NoExtraTurnsFor == player
}
