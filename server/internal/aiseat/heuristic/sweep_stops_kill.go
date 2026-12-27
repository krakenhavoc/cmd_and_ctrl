package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// sweep_stops_kill.go is bot88's Config.SweepStopsNextKill (#8077): at low
// life, a wipe that stops the attack that kills the bot next is worth
// LethalBonus.
//
// A sweep is priced by the board it takes (sweepValue, ADR 0126 §4), less
// the wipe kept for later (wipe_reserve.go). That price does not say the
// creatures it takes are the ones about to kill the bot. At 1 life, facing
// a 7/5 Demon that had hit it the turn before, the bot cast its commander
// (+4.75) over Austere Command's two creature modes (+4.11), which killed
// the Demon (seed 8800306, round 9). At 7 life, facing 8 power, it cast
// Loran of the Third Path (+4.29) over Day of Judgment (+2.91) (seed
// 8800200, round 8). #7500's LowLifePicks already gives a destroy or stun
// trigger LethalBonus when the creature it takes is what makes the next
// lethal attack lethal (stopsNextKill), and a cast sweep now gets the same.
//
// Only a creature the sweep removes whole counts: a partial sweep's
// survivors are unknown, unless the sweep names them by a counter
// (Oblivion Stone's fate counters, SweepSparesCounter, #8368). A bounce counts, because the creature is gone for
// that attack. A creature its controller can save for free does not count
// (freelySaved). An attacking-creatures sweep (Aetherize) is a combat
// answer, priced in combat. The bot's own creatures the sweep removes
// can't block that attack. A sweep that itself costs the bot life, through
// the death drains it sets off at the bot (sweep_drains.go) or an X paid in
// life (Toxic Deluge, xlife_sweep.go), gets no bonus. Those prices already
// weigh the life, and at 8 life a Wrath of God in front of Syr Konrad or a
// Deluge for 7 beside Cauldron of Essence saves nothing
// (judged-94e1dc0d-1987-s0, judged-f7c3a541-1604-s1).

// sweepStopsKillValue is LethalBonus for sweeps that, at Weights.DangerLife
// or less, leave the first opponent whose swing kills the bot unable to
// kill it. Zero otherwise, and with the switch off.
func (p *Policy) sweepStopsKillValue(st *state, card *protocol.CardView, sweeps []protocol.SweepView, x int, spares map[string]bool) (float64, string) {
	if !p.cfg.SweepStopsNextKill || !p.cfg.PriceSweeps || len(sweeps) == 0 || st.view == nil {
		return 0, ""
	}
	life := st.myLife()
	if life <= 0 || life > st.w.DangerLife {
		return 0, ""
	}
	if (x > 0 && card != nil && paysXLife(card)) || st.sweepDrainLossSparing(sweeps, x, spares, p.cfg.DrainOthersOnly) > 0 {
		return 0, ""
	}
	saved := st.freelySaved(p.cfg, sweeps)
	gone := map[string]bool{}
	theirs := false
	for _, c := range st.bf {
		if !isCreature(c) || spares[c.InstanceID] || saved[c.InstanceID] {
			continue
		}
		for i := range sweeps {
			s := &sweeps[i]
			if s.Matches == "attacking_creatures" || (s.Partial && !p.countedSpares(s)) {
				continue
			}
			if st.sweepShare(c, s, x) > 0 {
				gone[c.InstanceID] = true
				theirs = theirs || c.Controller != st.me
				break
			}
		}
	}
	if !theirs || !st.stopsNextKill(life, gone, p.cfg.LowLifeSkipsTeammate) {
		return 0, ""
	}
	return p.cfg.LethalBonus, " (it stops the attack that kills me next)"
}

// countedSpares reports a partial sweep whose survivors are all named by
// its SparesCounter, read under Config.SweepSparesCounter (#8368): a
// permanent with the counter is spared and every other one is taken whole
// (only_keyword_sweep.go), so sweepShare's answer is exact.
func (p *Policy) countedSpares(s *protocol.SweepView) bool {
	return p.cfg.SweepSparesCounter && s.SparesCounter != ""
}
