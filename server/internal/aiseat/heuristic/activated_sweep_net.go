package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// activated_sweep_net.go is judged111's Config.ActivatedSweepNetsBoard
// (#9043): an activated wipe that is declared Partial is priced at half of
// the whole wipe, not at a wipe of half of each permanent.
//
// Nevinyrral's Disk takes artifacts, creatures and enchantments. The
// smallest class that holds the three is nonland permanents, so its sweep
// is Partial, and sweepValue takes partialShare of every permanent. Every
// loss is counted (the commander's body, Thought Vessel, the Disk itself),
// but ScoreEval also weighs the strongest opponent (OpponentMax), and there
// a half is not half of the whole. In seed 11110307, round 7, the Disk
// would take 37.8 from the bot and 13.7, 31.4 and 26.7 from the others.
// Taken whole, the strongest opponent falls from 41.2 to 15.5, because
// another seat becomes the strongest, and the wipe is worth -1.00. By
// halves it falls to 25.5, more than half as far, and the same wipe read
// +0.91. In an end step the leftover bar is zero (ADR 0126 §5), so the bot
// fired it from the best board at the table.
//
// The maximum is convex in the share taken, so halving each permanent never
// reads a wipe as worse than half of the whole, only as better. With the
// switch on the price is partialShare of the whole wipe's: its sign is the
// whole wipe's sign, and a wipe that helps the bot is still worth about what
// it was. Only a Partial sweep that names no exception is read this way: one
// that names it (a counter or a keyword, only_keyword_sweep.go) is read whole
// already.
//
// A wipe that only takes the opponents' permanents is left alone, and so is
// a cast one. The bonus for an attack it stops (sweep_stops_kill.go) and the
// death drains are added afterwards, as before.

// activatedSweepExcess is how much purposeValue overstates the activated
// sweeps in ps at X: their price by halves less half of their whole price.
// Zero with the switch off and for sweeps it does not read.
func (p *Policy) activatedSweepExcess(st *state, ps purposeSet, x int) float64 {
	if !p.cfg.ActivatedSweepNetsBoard || !p.cfg.PriceSweeps || len(ps.sweeps) == 0 {
		return 0
	}
	sweeps, byVote := p.splitVoteSweeps(ps.sweeps)
	if len(sweeps) == 0 || len(byVote) > 0 {
		return 0
	}
	whole := make([]protocol.SweepView, len(sweeps))
	for i, s := range sweeps {
		if !s.Partial || s.OpponentsOnly || s.KeepsOneOfEachType ||
			s.SparesCounter != "" || s.OnlyKeyword != "" || s.SparesKeyword != "" {
			return 0
		}
		s.Partial = false
		whole[i] = s
	}
	halves := p.sweepValue(st, sweeps, x, ps.sweepSpares)
	return max(0, halves-partialShare*p.sweepValue(st, whole, x, ps.sweepSpares))
}
