package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// emperor_range.go — a wipe reaches only the caster's range of influence
// (#8523, Config.EmperorSweepRange).
//
// CR 801.10: "Spells and abilities can't affect objects or players
// outside their controller's range of influence." At an Emperor table a
// general's range is 1 (CR 809.3a), so a general's Wrath of God destroys
// its own creatures, its emperor's and those of the one opposing general
// beside it, and nothing else; the engine skips the rest (ADR 0250 §3).
// sweepValueFor priced every board at the table, so a wipe there looked
// as if it took all three opposing boards while it really took mostly
// the bot's own team's. With the switch, a permanent whose controller is
// outside the bot's range is no part of the wipe's price.
//
// It reads PlayerView.RangeOfInfluence and InRange only, so it is inert
// at every table without a limited range.

// outOfMyRange reports whether player `id` is outside the bot's range of
// influence (CR 801.2). False at a table without limited ranges, for the
// bot itself, and for an ID the view doesn't seat.
func (st *state) outOfMyRange(id string) bool {
	if st.view == nil || id == "" || id == st.me {
		return false
	}
	known := false
	for i := range st.view.Seats {
		s := &st.view.Seats[i]
		if s.ID == id {
			known = true
		}
		if s.ID == st.me && s.RangeOfInfluence == 0 {
			return false
		}
	}
	if !known {
		return false
	}
	for i := range st.view.Seats {
		if s := &st.view.Seats[i]; s.ID == st.me {
			return !slices.Contains(s.InRange, id)
		}
	}
	return false
}

// sweepOutOfRange reports a creature the bot's own sweep can't reach at a
// table with limited ranges (Config.SweepDeathsInRange, #10329): CR
// 801.10 spares it, so it is no death of the sweep's. Data188 saw a
// general's Deadly Tempest priced "its deaths drain 27 for lethal" with
// Syr Konrad out (seed 18830001, round 7) while 16 of the 28 creatures
// were the opposing emperor's and the far teammate's, out of range: 11
// died, and the general it called dead lived at 6.
func (st *state) sweepOutOfRange(c *protocol.CardView) bool {
	return st.sweepDeathsInRange && st.outOfMyRange(c.Controller)
}
