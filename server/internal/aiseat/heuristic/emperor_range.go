package heuristic

import "slices"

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
