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

//
// #8191's Config.SweepSparesKeyword reads the other side, a sweep that
// spares the creatures with a keyword (Sweep.SparesKeyword): Earthquake's
// and Earth's "each creature without flying". Only attack_sweep.go read
// SparesKeyword, for a defending_player sweep (Scalding Salamander,
// #7499), so every other such sweep read as Partial alone: the bot's own
// Earthquake was priced as killing the fliers too. With the switch on, a
// creature with the keyword is not in the sweep, and one without it is in
// the whole printed set. Off, SparesKeyword is read only where it was.
//
// #8191 also declared OnlyKeyword on the "with flying" sweeps #8100 left
// bare. Heaven (Heaven // Earth) was one: it was cast twice at an end
// step as a "wipe" with no flier on the battlefield (seeds 11500305 r8,
// 11500300 r10).
//
// #8368's Config.SweepSparesCounter reads a counter the same way
// (Sweep.SparesCounter): Oblivion Stone's "each nonland permanent without
// a fate counter on it". Declared Partial and nothing else, the wipe was
// priced at half of every permanent, and SweepStopsNextKill, which skips
// a partial sweep, never saw it. At 1 life with no creatures, against four
// opposing creatures due to attack, the bot cast a 3/3 over the wipe (seed
// 8383305, round 8, judged-8ba342f9-1528-s3). With the switch on, a
// permanent with the counter is not in the sweep, and every other one is
// in the whole printed set.

// onlyKeywordSpares reports whether sweep s spares permanent c because c
// lacks the keyword the sweep's class must have, or has the keyword the
// sweep spares (spared), and whether s names its whole set, so its
// Partial share no longer applies (exact).
func (st *state) onlyKeywordSpares(c *protocol.CardView, s *protocol.SweepView) (spared, exact bool) {
	if st.sweepOnlyKeyword && s.OnlyKeyword != "" {
		if !hasKeyword(c, s.OnlyKeyword) {
			return true, false
		}
		exact = true
	}
	if st.sweepSparesKeyword && s.SparesKeyword != "" {
		if hasKeyword(c, s.SparesKeyword) {
			return true, false
		}
		exact = true
	}
	if st.sweepSparesCounter && s.SparesCounter != "" {
		if c.Counters[s.SparesCounter] > 0 {
			return true, false
		}
		exact = true
	}
	return false, exact
}
