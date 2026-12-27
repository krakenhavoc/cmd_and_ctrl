package game

// out_of_scope.go — the cards C2 has decided not to play (#8353, owner
// decision 2026-12-27): the four Un cards whose mana is a half or
// infinite. The mana pool holds whole mana, and four joke cards don't
// earn it another unit. They stay legal to bring to a Casual table, and
// the deck check and the card view say what they can't do.

// OutOfScopeCard is what a player is told about one such card.
type OutOfScopeCard struct {
	// Note is the whole sentence, written for a player.
	Note string
	// CantCast is true when the card's own mana cost is the problem, so
	// it can never be cast.
	CantCast bool
}

// outOfScopeCards is keyed by Scryfall oracle ID.
var outOfScopeCards = map[string]OutOfScopeCard{
	"b0d1c34c-30f1-4c07-9527-38b49231eb9f": { // Little Girl, {HW}
		Note: "This card can't be cast here: its cost is half a mana, and C2 has no half mana.", CantCast: true},
	"20578bbb-7dc9-4ea1-a974-fa149b0e6438": { // Mons's Goblin Waiters, "Add {HR}"
		Note: "This card can't make its mana here: C2 has no half mana."},
	"6b3d54a0-278a-4785-a508-8ed928425356": { // Mox Lotus, "Add {∞}"
		Note: "This card can't make its infinite mana here: C2 has no infinite mana."},
	"6538fb05-7cc6-4bb9-9b57-11f4f07b5e59": { // Urza's Fun House, "Add {∞}"
		Note: "This card can't make its infinite mana here: C2 has no infinite mana."},
}

// OutOfScope reports what a player is told about a card C2 has decided
// not to play, and whether oracleID is one.
func OutOfScope(oracleID string) (OutOfScopeCard, bool) {
	c, ok := outOfScopeCards[oracleID]
	return c, ok
}
