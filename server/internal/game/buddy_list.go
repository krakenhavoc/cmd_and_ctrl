package game

import "github.com/google/uuid"

// buddy_list.go — the buddy list (Champion of the Hareish, a Mystery
// Booster 2 playtest card, #5465):
//
//	"Buddy list (As this creature enters, if any of its creature types
//	 isn't on your buddy list, write one of them on your buddy list.)"
//
// The rules have no buddy list. Its smallest honest model is a list of
// creature types that belongs to a player, grows as their cards write on
// it and is never erased: Player.BuddyList, carried by the snapshot and
// the clone. A word is written once (the list holds types, not counts),
// spelled as the creature-type vocabulary spells it, so "is on your buddy
// list" is a plain membership test. Each write is logged as the player's
// creature-type choice for the card that wrote it, so the table can read
// the list off the log.

// BuddyListForEffect is a copy of the player's buddy list, in the order
// written. Nil for an empty list or an unknown player.
//
// Caller must hold g.mu.
func (g *Game) BuddyListForEffect(player uuid.UUID) []string {
	p := g.playerByIDLocked(player)
	if p == nil || len(p.BuddyList) == 0 {
		return nil
	}
	return append([]string(nil), p.BuddyList...)
}

// OnBuddyListForEffect reports whether the creature type `word` is on the
// player's buddy list.
//
// Caller must hold g.mu.
func (g *Game) OnBuddyListForEffect(player uuid.UUID, word string) bool {
	t, ok := CanonicalCreatureType(word)
	if !ok {
		return false
	}
	p := g.playerByIDLocked(player)
	if p == nil {
		return false
	}
	for _, w := range p.BuddyList {
		if w == t {
			return true
		}
	}
	return false
}

// WriteOnBuddyListForEffect writes the creature type `word` on the
// player's buddy list for the card `source`. A word that is not a
// creature type, or is already on the list, is not written. Reports
// whether it was.
//
// Caller must hold g.mu (write).
func (g *Game) WriteOnBuddyListForEffect(player, source uuid.UUID, word string) bool {
	t, ok := CanonicalCreatureType(word)
	if !ok || g.OnBuddyListForEffect(player, t) {
		return false
	}
	p := g.playerByIDLocked(player)
	if p == nil || p.Eliminated {
		return false
	}
	// Always replaced, never appended in place: a clone shares the
	// backing array.
	list := make([]string, 0, len(p.BuddyList)+1)
	p.BuddyList = append(append(list, p.BuddyList...), t)
	g.EmitEvent(Event{Kind: EventCreatureTypeChosen, Actor: player, CardID: source, Label: t})
	return true
}
