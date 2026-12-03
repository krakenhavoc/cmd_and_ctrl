package game

import "github.com/google/uuid"

// ForgetCommanderDamageForEffect is "Remove all commander damage that
// <commander> dealt to you": it zeroes the CR 903.10a total one commander
// (by card instance ID) has dealt to `player`, and nothing else. The other
// commanders' totals, and every other player's, stay. It reports whether
// there was a total to clear.
//
// Not a loss of life and not a replacement of damage: the damage was dealt
// and the commander's running total, which only the 21-damage state-based
// action reads (IsDeadByCommanderDamage), is set back to zero. Caller must
// hold g.mu.
func (g *Game) ForgetCommanderDamageForEffect(player, commander uuid.UUID) bool {
	p := g.playerByIDLocked(player)
	if p == nil {
		return false
	}
	if n, ok := p.CommanderDamage[commander]; ok {
		delete(p.CommanderDamage, commander)
		return n > 0
	}
	return false
}
