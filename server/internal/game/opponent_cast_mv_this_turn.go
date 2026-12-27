package game

import "github.com/google/uuid"

// OpponentCastSpellWithManaValueAtMostThisTurnForEffect reports whether a
// player other than `you` cast a spell this turn whose mana value, as it
// became cast, was `max` or less (CR 202.3, 601.2i; an X spell counts its X):
// Yuan-Ti Scaleshield's "if an opponent has cast a spell with mana value 3 or
// less this turn" (S82 GAP7 f105, #6479). A spell cast and then countered
// still counts, as it was cast; a copy was never cast (CR 707.10). It reads
// TurnTally.SpellManaValues, which is kept for every caster.
//
// Caller must hold g.mu (read or write).
func (g *Game) OpponentCastSpellWithManaValueAtMostThisTurnForEffect(you uuid.UUID, max int) bool {
	for _, r := range g.TurnTally.SpellManaValues {
		if g.IsOpponent(you, r.Player) && r.ManaValue <= max {
			return true
		}
	}
	return false
}
