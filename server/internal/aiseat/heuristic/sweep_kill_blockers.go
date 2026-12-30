package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// sweep_kill_blockers.go is judged134's Config.SweepStopsKillKeepsBlockers
// (#10079): a sweep that takes the bot's own blockers can open a kill at a
// seat before the one it stops.
//
// stopsNextKill (low_life_picks.go) walks the seats in turn order to the
// first one whose swing kills the bot against today's blockers. A seat
// before it was read against today's blockers only. For a destroy or stun
// pick (#7500) that is the whole story: gone holds an opponent's creature,
// so the blockers kept are today's. A sweep (#8077) takes the bot's own
// creatures too. At 8 life, with an Ape 5/5 and a Trailtracker Scout 1/3
// untapped, Starstorm for 8 was cast for "it stops the attack that kills
// me next": it took the 13 power of the seat two turns away, and the Ape
// and the Scout. The next seat's Carrion Feeder (9/9) survived 8 damage,
// met no blocker, and eliminated the bot (seed 13410401, round 9, seq
// 1724). Before the wipe either creature chumped it.
//
// Under the switch each seat the walk passes is read again with what it
// keeps against the blockers the sweep leaves. A seat that then kills the
// bot ends the walk with no kill stopped, and if today's blockers hold
// that seat off, the sweep is what opens its kill: it is charged
// LethalBonus, the price SweepStopsNextKill pays a sweep that stops one.
// Without the charge Starstorm's own price for that board was +4.90 and it
// was still cast. Off (the baseline and
// `heuristic-without:SweepStopsKillKeepsBlockers`) only the seats from the
// first killing one on are read against the blockers left, and nothing is
// charged.

// keptBlockersKill reports a seat whose creatures left by gone, grown as
// stopsNextKill grows them, deal at least life through the bot's blockers
// that are not in gone.
func keptBlockersKill(st *state, seat string, left []*protocol.CardView, gone map[string]bool, kept []*protocol.CardView, life int) bool {
	return len(left) > 0 && crackBackPower(st, st.grownTeam(seat, left, gone), kept) >= life
}

// sweepOpensKillCost is LethalBonus, and the reason's note, for sweeps that
// open the next lethal swing at the bot: a seat before the bot's next turn
// that today's blockers hold off kills it through the blockers the sweeps
// leave. It reads life as SweepStopsNextKill does (DangerLife or less,
// any life under SweepStopsKillAnyLife). Zero with the switch off.
func (p *Policy) sweepOpensKillCost(st *state, sweeps []protocol.SweepView, x int, spares map[string]bool) (float64, string) {
	if !p.cfg.SweepStopsKillKeepsBlockers || !p.cfg.SweepStopsNextKill || !p.cfg.PriceSweeps || len(sweeps) == 0 || st.view == nil {
		return 0, ""
	}
	life := st.myLife()
	if life <= 0 || life > st.w.DangerLife && !p.cfg.SweepStopsKillAnyLife {
		return 0, ""
	}
	gone, _ := p.sweepGone(st, sweeps, x, spares)
	if _, opens := st.nextKillWalk(life, gone, p.cfg.LowLifeSkipsTeammate, true, p.cfg.KillWalkReadsRange); !opens {
		return 0, ""
	}
	return p.cfg.LethalBonus, " (it takes the blockers that hold off the attack that kills me next)"
}
