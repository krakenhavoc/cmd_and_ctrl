package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// clamp_returns.go is Config.ClampReturningHost (#7146). Bloodghast comes
// back from the graveyard whenever a land its owner controls enters, so
// with a land in hand a clamp takes its body for a turn, not the card. The
// bot charged the whole card and its rows, 3.80 against two cards at 2.40,
// and passed with four lands open and two more in hand
// (judged-507a68ad-927-s2). The row declares returns_source "landfall";
// a view frozen before that prices Bloodghast as before.

// clampReturnShare is the part of its body such a creature costs: the
// attack or the turn it misses.
const clampReturnShare = 0.5

// returnsOnLandfall reports whether c, if it dies, comes back for nothing
// with a land the bot holds.
func (st *state) returnsOnLandfall(c *protocol.CardView) bool {
	if c.IsToken || c.Owner != st.me || c.Unimplemented || len(c.ExiledIfItDies) > 0 {
		return false
	}
	if !slices.ContainsFunc(c.AbilityRows, func(r protocol.AbilityRowView) bool {
		return r.Kind == "triggered" && r.Purpose != nil && r.Purpose.ReturnsSource == "landfall"
	}) {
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
