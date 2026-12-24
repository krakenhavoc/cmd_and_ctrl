package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// clamp_returns.go is Config.ClampReturningHost (#7146). Bloodghast comes
// back from the graveyard whenever a land its owner controls enters, so
// with a land in hand a clamp takes its body for a turn, not the card. The
// bot charged the whole card and its rows, 3.80 against two cards at 2.40,
// and passed with four lands open and two more in hand
// (judged-507a68ad-927-s2). The row declares returns_source (returnsByItself,
// block_returns.go); a view frozen before that prices Bloodghast as before.
// Bloodghast is the one card that declares it on a trigger, and its trigger
// is landfall, so the land in hand is asked for here.

// clampReturnShare is the part of its body such a creature costs: the
// attack or the turn it misses.
const clampReturnShare = 0.5

// returnsNextLand reports whether c, if it dies, comes back for nothing
// with a land the bot holds.
func (st *state) returnsNextLand(c *protocol.CardView) bool {
	if c.Owner != st.me || len(c.ExiledIfItDies) > 0 || !returnsByItself(c) {
		return false
	}
	hand := st.seatHand()
	for i := range hand {
		if isLand(&hand[i]) {
			return true
		}
	}
	return false
}
