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

// #9910 (Config.SweepStopsKillAnyLife, bot287): the DangerLife gate
// left a wipe that stops a lethal swing above it unpriced. At 14 life,
// heads-up against Valgavoth (10/10 flying) and Rakdos, Lord of Riots
// (6/6 flying), Cataclysmic Prospecting for 8 kills Rakdos, so the swing
// is 10; it was −0.77, a commander was cast instead, and the bot died
// that round (seed 28700202, round 12). stopsNextKill already asks that
// the swing reach the bot's life, so under the switch that is the gate.

// sweepStopsKillValue is LethalBonus for sweeps that, at Weights.DangerLife
// or less (at any life under SweepStopsKillAnyLife), leave the first
// opponent whose swing kills the bot unable to kill it. Zero otherwise,
// and with the switch off.
func (p *Policy) sweepStopsKillValue(st *state, card *protocol.CardView, sweeps []protocol.SweepView, x int, spares map[string]bool) (float64, string) {
	if !p.cfg.SweepStopsNextKill || !p.cfg.PriceSweeps || len(sweeps) == 0 || st.view == nil {
		return 0, ""
	}
	life := st.myLife()
	if life <= 0 || life > st.w.DangerLife && !p.cfg.SweepStopsKillAnyLife {
		// #9910: under SweepStopsKillAnyLife, stopsNextKill's own test
		// (the swing reaches the bot's life) is the only gate.
		return 0, ""
	}
	if (x > 0 && card != nil && paysXLife(card)) || st.sweepDrainLoss(sweeps, x, spares, p.cfg.DrainOthersOnly) > 0 {
		return 0, ""
	}
	gone, theirs := p.sweepGone(st, sweeps, x, spares)
	if !theirs {
		return 0, ""
	}
	// #10401 (sweep_own_attackers.go): an instant that takes the bot's
	// own attackers waits for the attack it stops.
	if p.sweepWaitsForTheirCombat(st, card, gone) {
		return 0, ""
	}
	// #10079 (sweep_kill_blockers.go): under SweepStopsKillKeepsBlockers
	// a seat whose kill the sweep opens ends the walk with nothing stopped.
	if stops, _ := st.nextKillWalk(life, gone, p.cfg.LowLifeSkipsTeammate, p.cfg.SweepStopsKillKeepsBlockers); !stops {
		return 0, ""
	}
	return p.cfg.LethalBonus, " (it stops the attack that kills me next)"
}

// sweepGone is the creatures sweeps take whole, as sweepStopsKillValue
// counts them, and whether one of them is an opponent's.
func (p *Policy) sweepGone(st *state, sweeps []protocol.SweepView, x int, spares map[string]bool) (map[string]bool, bool) {
	saved := st.freelySaved(p.cfg, sweeps)
	gone := map[string]bool{}
	theirs := false
	for _, c := range st.bfCards() {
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
	return gone, theirs
}

// countedSpares reports a partial sweep whose survivors are all named by
// its SparesCounter, read under Config.SweepSparesCounter (#8368): a
// permanent with the counter is spared and every other one is taken whole
// (only_keyword_sweep.go), so sweepShare's answer is exact.
func (p *Policy) countedSpares(s *protocol.SweepView) bool {
	return p.cfg.SweepSparesCounter && s.SparesCounter != ""
}
