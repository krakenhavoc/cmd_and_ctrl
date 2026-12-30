package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// drain_loop.go is Config.DrainLoopLethal (#8011): an opponent holding
// both halves of a life drain loop has won the moment anyone else loses
// life.
//
// Sanguine Bond ("whenever you gain life, target opponent loses that much
// life") declares a life_gain row with LoseLifeThatMuch. Exquisite Blood
// and Bloodthirsty Conqueror ("whenever an opponent loses life, you gain
// that much life") declare an opponent_loses_life row with
// GainLifeThatMuch. On one seat the two feed each other: any life an
// opponent of that seat loses is gained, drained again, and gained
// again, and every Bond trigger must target an opponent, so the loop
// ends only when the seat has none left (CR 732: it is mandatory, and no
// player can stop it).
//
// Before this the heuristic saw two enchantments of no special worth. In
// the bot76 audit's seed 7610607 (turn 12) esper-control, at 12 life, cast
// Day of Judgment into an aristocrats seat holding Syr Konrad, Exquisite
// Blood and Sanguine Bond: Konrad's 1 damage for the bot's own Y'shtola
// started the loop, and the bot went from 14 to 0 in its own main phase.
// Go for the Throat at Konrad, whose "another creature dies" does not see
// its own death, was the top candidate at +4.20.
//
// With the switch on:
//
//   - a sweep whose deaths make any player but the loop seat lose life
//     (deathDrainsOn, sweep_drains.go) is refused, as one whose drains
//     take the bot's whole life is;
//   - removal at a half the loop seat holds only one of is priced at
//     least LethalClockFloor (threatRemovalValue);
//   - a counter at a permanent spell that is the half its controller
//     lacks, the other half being on the battlefield, is priced at least
//     LethalClockFloor (counterThreatOf).
//
// Not covered: the bot's other moves that make an opponent of the loop
// seat lose life (an attack at another seat, a burn spell, a life
// payment); #8011 lists them.

// drainLoopHalves reports whether c declares the drain half of the loop
// (life_gain with LoseLifeThatMuch) and the gain half (opponent_loses_life
// with GainLifeThatMuch).
func drainLoopHalves(c *protocol.CardView) (drain, gain bool) {
	if c == nil || c.Unimplemented {
		return false, false
	}
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind != "triggered" || r.Purpose == nil {
			continue
		}
		switch {
		case r.Purpose.Fires == "life_gain" && r.Purpose.LoseLifeThatMuch:
			drain = true
		case r.Purpose.Fires == "opponent_loses_life" && r.Purpose.GainLifeThatMuch:
			gain = true
		}
	}
	return drain, gain
}

// drainLoopCounts is how many permanents of each half each opposing seat
// controls.
func (st *state) drainLoopCounts() (drains, gains map[string]int) {
	drains, gains = map[string]int{}, map[string]int{}
	for _, c := range st.bfCards() {
		if c.Controller == st.me {
			continue
		}
		d, g := drainLoopHalves(c)
		if d {
			drains[c.Controller]++
		}
		if g {
			gains[c.Controller]++
		}
	}
	return drains, gains
}

// drainLoopSeats is the opposing seats holding both halves, and whether
// there is any.
func (st *state) drainLoopSeats(cfg Config) (map[string]bool, bool) {
	if !cfg.DrainLoopLethal || st.view == nil {
		return nil, false
	}
	drains, gains := st.drainLoopCounts()
	seats := map[string]bool{}
	for id, n := range drains {
		if n > 0 && gains[id] > 0 {
			if e := st.evals[id]; e == nil || !e.Eliminated {
				seats[id] = true
			}
		}
	}
	return seats, len(seats) > 0
}

// drainLoopPiece reports whether removing opposing permanent c breaks an
// assembled loop: its controller holds both halves and c is the only
// permanent of its half.
func (st *state) drainLoopPiece(cfg Config, c *protocol.CardView) bool {
	if !cfg.DrainLoopLethal || c == nil || c.Controller == st.me || st.bf[c.InstanceID] == nil {
		return false
	}
	d, g := drainLoopHalves(c)
	if !d && !g {
		return false
	}
	drains, gains := st.drainLoopCounts()
	id := c.Controller
	if drains[id] == 0 || gains[id] == 0 {
		return false
	}
	return (d && drains[id] == 1) || (g && gains[id] == 1)
}

// drainLoopCompletes reports whether permanent spell c, cast by an
// opponent, is the half its controller lacks while the other is on the
// battlefield.
func (st *state) drainLoopCompletes(cfg Config, c *protocol.CardView, caster string) bool {
	if !cfg.DrainLoopLethal || c == nil || caster == st.me || caster == "" {
		return false
	}
	d, g := drainLoopHalves(c)
	if !d && !g {
		return false
	}
	drains, gains := st.drainLoopCounts()
	return (d && drains[caster] == 0 && gains[caster] > 0) || (g && gains[caster] == 0 && drains[caster] > 0)
}

// sweepStartsDrainLoop reports whether the creatures the sweeps kill at X
// make a player other than a loop seat lose life through the declared
// death drains: the loop then drains every opponent of that seat, the bot
// among them.
func (st *state) sweepStartsDrainLoop(cfg Config, sweeps []protocol.SweepView, x int, spares map[string]bool) bool {
	loops, ok := st.drainLoopSeats(cfg)
	if !ok || len(sweeps) == 0 || (st.myEval != nil && st.myEval.CantLoseLife) {
		return false
	}
	if !st.partialSweepDeaths {
		spares = nil // #9144
	}
	sure := st.sweepDeaths(sweeps, x, spares)
	may := st.sweepMayKill(sweeps, x, spares, sure)
	if len(sure) == 0 && len(may) == 0 {
		return false
	}
	for _, s := range st.view.Seats {
		if loops[s.ID] {
			continue
		}
		if e := st.evals[s.ID]; e != nil && (e.Eliminated || e.CantLoseLife) {
			continue
		}
		if st.deathDrainsOn(s.ID, "", sure, cfg.DrainOthersOnly) > 0 {
			return true
		}
		// #9144: a partial sweep starts it when it is expected to drain 1.
		if may != nil && partialShare*float64(st.deathDrainsOn(s.ID, "", may, cfg.DrainOthersOnly)) >= 1 {
			return true
		}
	}
	return false
}
