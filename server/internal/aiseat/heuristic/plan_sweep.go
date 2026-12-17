package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// plan_sweep.go is Config.PlanKeepsSweeps (#6710): the turn plan keeps a
// declared sweep whole.
//
// §4's order casts the draws before the rest, and a declared sweep goes
// first only among the rest. A creature whose entry draws (Mulldrifter)
// is a draw, so a plan of Mulldrifter and Damnation cast Mulldrifter
// first and then wiped it: the plan priced the body it was about to
// destroy (t0, seed 5015, the lost-games pass of #3615). A player casts
// the wipe first and the body after. So a permanent the plan's sweep
// would remove from the bot's own board, and that makes no mana this
// turn, is ordered with the rest, after the sweep.
//
// The two-turn comparison (rocknow.go) weighs a mana source now against
// the turn's line, and next turn's set is priced from the hand alone. A
// sweep's price is what it removes from the board as it stands; next
// turn that board has attacked the bot. Solemn Simulacrum now and the
// commander next turn outscored Damnation now against six Goblins and
// Purphoros, and the Goblins killed the other seat that turn (t0, seed
// 5020). A line holding a sweep is left alone, as a line holding a move
// the plan cannot model is.

// orderBodiesAfterSweeps moves a candidate permanent that one of the
// window's declared sweeps would remove after the sweeps, by giving it
// §4's last class. A mana source keeps its place when the sweep may need
// its mana; with Config.PlanSweepsPaidFirst (#6722), only then.
func (p *Policy) orderBodiesAfterSweeps(st *state, cands []*planCandidate) {
	if !p.cfg.PlanKeepsSweeps {
		return
	}
	type sweepOf struct {
		views []protocol.SweepView
		x     int
	}
	var sweeps []sweepOf
	for _, c := range cands {
		if !c.sweep {
			continue
		}
		cp := decode[castParams](c.move.Params)
		sweeps = append(sweeps, sweepOf{views: castPurpose(c.card, cp).sweeps, x: cp.XValue})
	}
	if len(sweeps) == 0 {
		return
	}
	// #6722: a body that adds mana keeps its place only when a sweep needs
	// that mana. When the mana on hand pays every sweep, the body is cast
	// after them too: Kynaios and Tiro's end-step land put it first, and
	// Blasphemous Act then killed the commander it had just cast.
	sweepsPaid := p.cfg.PlanSweepsPaidFirst && sweepsPayable(st.manaAvailable(p.manaModel(st)), cands)
	for _, c := range cands {
		if c.sweep || c.class == 2 || (len(c.adds) > 0 && !sweepsPaid) || !isPermanentSpell(c.card) || isLand(c.card) {
			continue
		}
		body := *c.card
		body.Controller = st.me
		for _, s := range sweeps {
			hit := false
			for i := range s.views {
				if st.sweepRemoves(&body, &s.views[i], st.me, s.x) > 0 {
					hit = true
					break
				}
			}
			if hit {
				c.class, c.baseClass = 2, 2
				break
			}
		}
	}
}

// sweepsPayable reports whether the mana in base pays each of the
// candidates' sweeps on its own, without what any other candidate adds.
func sweepsPayable(base []manaUnit, cands []*planCandidate) bool {
	for _, c := range cands {
		if !c.sweep {
			continue
		}
		if _, ok := payMana(append([]manaUnit(nil), base...), c.cost, nil); !ok {
			return false
		}
	}
	return true
}

// lineHoldsSweep reports whether the turn's line casts a declared sweep
// (Config.PlanKeepsSweeps): the two-turn comparison leaves it alone.
func (p *Policy) lineHoldsSweep(st *state, cands []*planCandidate, moves []legal.Move, line []int) bool {
	if !p.cfg.PlanKeepsSweeps {
		return false
	}
	for _, idx := range line {
		if k := p.candidateFor(st, cands, moves, idx); k >= 0 && cands[k].sweep {
			return true
		}
	}
	return false
}
