package game

import "github.com/google/uuid"

// SorcerySpeedOpenForEffect reports whether `player` could cast a sorcery
// right now (CR 307.1): the one sorcery-timing read, SorcerySpeedOpenLocked,
// for an activation Condition. "Activate only as a sorcery" on a MANA ability
// (Grinning Ignus, S82 older-set gap c005) is such a condition: a spell or
// ability being paid for is already on the stack (CR 601.2a, 602.2a), so the
// mana can never fund one, and it is added only from an empty stack in a main
// phase of the player's own turn.
//
// CALLER MUST ALREADY HOLD g.mu (read or write): an activation Condition runs
// under it on every path that asks one.
func (g *Game) SorcerySpeedOpenForEffect(player uuid.UUID) bool {
	if g == nil || player == uuid.Nil || g.State != StateActive || g.MulligansOpen {
		return false
	}
	return g.SorcerySpeedOpenLocked(player)
}
