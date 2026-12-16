package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// wipe_reserve.go is #6658's Config.KeepWipeReserve: a wipe in hand is
// kept for a board worth wiping.
//
// ADR 0126 §4 prices a declared sweep by what it removes now: the change
// in ScoreEval with those permanents off the board (sweepValue). What it
// does not count is what the wipe is worth kept. A Day of Judgment spent
// on a 1/1 and a 3/3 is not there for the board the opponents build with
// the cards still in their hands, and in the round-7 judged games the bot
// cast Day of Judgment on turn 3 into two small creatures, Austere
// Command into three small boards, and Wrath of God to kill one Firebrand
// Archer, each because nothing else on offer cleared it.
//
// So a cast whose statement declares a sweep pays a reserve,
// KeepWipeReserve times the live opponents' mean hand size over
// wipeReserveHand (capped at one): the threats still to come. With full
// hands the reserve is whole; once the opponents have emptied their hands
// onto the board, the wipe is worth what it removes. A sweep of attacking
// creatures (Aetherize) is a combat answer, not a wipe kept for later,
// and pays nothing.

// keepWipeReserve is Config.KeepWipeReserve's default: enough that a
// 2-for-1 on small creatures against full hands (3.2 for Day of Judgment
// on a 1/1 and a Plague Belcher, judged-d33b07ff-591-s1) stays below
// PassThreshold, and small against the boards the judged windows wiped
// (6.1 and more for three seats' creatures), so a cheap board waits and a
// real one does not.
const keepWipeReserve = 3.0

// wipeReserveHand is the mean opponent hand size at which the whole
// reserve applies.
const wipeReserveHand = 4.0

// wipeReserve is what casting sweeps spends of the wipe kept for later
// (Config.KeepWipeReserve): zero for no sweep, for a sweep of attacking
// creatures only, and with the knob off.
func (st *state) wipeReserve(cfg Config, sweeps []protocol.SweepView) float64 {
	if cfg.KeepWipeReserve <= 0 || !cfg.PriceSweeps || len(sweeps) == 0 {
		return 0
	}
	combat := true
	for i := range sweeps {
		if sweeps[i].Matches != "attacking_creatures" {
			combat = false
			break
		}
	}
	if combat || len(st.opps) == 0 {
		return 0
	}
	hand := 0
	for _, o := range st.opps {
		hand += o.Hand
	}
	share := float64(hand) / float64(len(st.opps)) / wipeReserveHand
	if share > 1 {
		share = 1
	}
	return cfg.KeepWipeReserve * share
}
