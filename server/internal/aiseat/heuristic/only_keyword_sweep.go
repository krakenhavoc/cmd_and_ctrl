package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// only_keyword_sweep.go is #8100's Config.SweepOnlyKeyword: a sweep that
// removes only the creatures with a keyword says so (Sweep.OnlyKeyword).
//
// Whiptongue Hydra's "destroy all creatures with flying" declared
// Sweep{creatures, destroy, Partial} and nothing else, so every reader
// took all creatures as the upper bound and half of each as the
// presumed share. While the Hydra was on the stack, dyingAnyway read a
// Walking Ballista with no flying as half lost, and three seats fired
// their counters at a player's face, two of them until the Ballista
// died (judged-a8b4e0d2-966-s3, seed 7272104).
//
// With the switch on, a permanent without the keyword is not in the
// sweep at all, and one with it is in the whole printed set, so the
// Partial share no longer applies to it. Off, OnlyKeyword is ignored
// and the sweep reads as Partial alone, as before.

// onlyKeywordSpares reports whether sweep s spares permanent c because c
// lacks the keyword the sweep's class must have (spared), and whether s
// names its whole set, so its Partial share no longer applies (exact).
func (st *state) onlyKeywordSpares(c *protocol.CardView, s *protocol.SweepView) (spared, exact bool) {
	if !st.sweepOnlyKeyword || s.OnlyKeyword == "" {
		return false, false
	}
	if !hasKeyword(c, s.OnlyKeyword) {
		return true, false
	}
	return false, true
}
