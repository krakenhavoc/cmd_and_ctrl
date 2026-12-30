package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// wipe_reserve_pressure.go is judged74's Config.WipeReserveUnderPressure
// (#8130): the wipe kept for later (wipe_reserve.go) shrinks with the
// threat the wipe takes now.
//
// #6658's reserve charges a cast sweep for the board the opponents build
// with the cards still in their hands: KeepWipeReserve whole once their
// mean hand is four cards. It does not ask who the board in front of the
// wipe threatens. At 16 life, the table's lowest, on round 6, Deadly
// Tempest took Hakbal, Omo, Evercoat Ursine, Rampant Frogantua and
// Incubation Druid (14 power) for the bot's Mirko and Myr Retriever. Its
// board price was +3.83, the full reserve took 3.00 and the card 1.20, so
// it was −0.37 and the bot cast Necromancy on a Haywire Mite (+0.90)
// instead (judged-8e410fd4-1052-s1, seed 7474205). A wipe held for a
// later board is no use to a seat that this board kills first.
//
// So the reserve is scaled by min(1, 2·(1 − P/life)), floored at zero,
// where P is the power of the opponents' creatures the sweep removes whole
// and life is the bot's: whole while that board threatens less than half
// the bot's life, gone once it threatens all of it. Deadly Tempest's 14
// power at 16 life keeps a quarter (0.75), so it is +1.88. A turn-3 Day of
// Judgment on a 1/1 and a Plague Belcher at 40 life keeps all of it
// (judged-d33b07ff-591-s1 still waits: its board price is +4.38, so even a
// tenth off the reserve would cast it). The
// creatures counted are those sweepStopsKillValue counts: no partial sweep,
// no attacking-creatures sweep, nothing the cast spares or its controller
// saves for free. Off, the arena's `heuristic-without:WipeReserveUnderPressure`,
// the reserve is whole.

// wipeReserveShare is the share of the wipe reserve a cast of sweeps
// keeps: 1 with the switch off, with no live life or with nothing of the
// opponents' removed, and min(1, 2·(1 − P/life)) (at least 0) otherwise.
func (st *state) wipeReserveShare(cfg Config, sweeps []protocol.SweepView, x int, spares map[string]bool) float64 {
	if !cfg.WipeReserveUnderPressure || len(sweeps) == 0 {
		return 1
	}
	life := st.myLife()
	if life <= 0 {
		return 1
	}
	saved := st.freelySaved(cfg, sweeps)
	power := 0
	for _, c := range st.bfCards() {
		if c.Controller == st.me || !isCreature(c) || spares[c.InstanceID] || saved[c.InstanceID] || c.Power <= 0 {
			continue
		}
		for i := range sweeps {
			s := &sweeps[i]
			if s.Matches == "attacking_creatures" || s.Partial {
				continue
			}
			if st.sweepShare(c, s, x) > 0 {
				power += c.Power
				break
			}
		}
	}
	return max(0, min(1, 2*(1-float64(power)/float64(life))))
}
