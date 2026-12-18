package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sweep_after_kill.go is Config.SweepAfterKill (#6724): when the bot's
// all-in swing already kills a seat this turn, a sweep waits for the
// second main phase.
//
// In two of the games the heuristic lost to the pin (#3615 round 11,
// curated A 1018 and C 1020 sw, seeds 1000–1023) the swing on board
// killed a seat and the bot cast a sweep in its first main phase
// instead: Wrath of God with three attackers facing a seat at 4 and no
// blockers, and an overloaded Vandalblast whose Hangarback Walker left
// four flying Thopters to block a swing that had killed a seat at 23.
// Neither kill happened. A sweep cast after combat does what it would
// have done before it, so in the first main phase, with a seat the
// swing kills (the kill search's own count, lethalBoardOf) and the bot's
// pick a sweep after which the swing kills fewer seats (the creatures it
// removes neither attack nor block) and whose line kills no more
// (lineKills), the bot plays its best land drop or goes to combat
// instead. A sweep after which the swing still kills as many (Olivia's
// Wrath clearing every blocker and sparing the Vampires, Austere
// Command's artifacts and enchantments) is left alone.

// sweepAfterKill is the move that replaces a sweep in this window, and
// whether d is one to replace.
func (p *Policy) sweepAfterKill(st *state, moves []legal.Move, d aiseat.Decision) (aiseat.Decision, bool) {
	if !p.cfg.SweepAfterKill || st.view == nil || !st.sorcerySpeed || st.step != "precombat_main" ||
		d.Index < 0 || d.Index >= len(moves) || moves[d.Index].Kind != legal.KindCast {
		return d, false
	}
	m := moves[d.Index]
	cp := decode[castParams](m.Params)
	card := castFaceOf(st.castSource(cp.InstanceID), cp.Face)
	if card == nil {
		return d, false
	}
	var sweeps []protocol.SweepView
	for _, pv := range castPurposeViews(card, cp) {
		if pv.Sweep != nil {
			sweeps = append(sweeps, *pv.Sweep)
		}
	}
	if len(sweeps) == 0 {
		return d, false
	}
	b := p.lethalBoardOf(st)
	var dead *SeatEval
	alone := 0
	for _, o := range b.opps {
		if b.baseHits[o.ID] >= o.Life {
			alone++
			if dead == nil {
				dead = o
			}
		}
	}
	if dead == nil {
		return d, false
	}
	// A sweep after which the swing still kills as many seats (Olivia's
	// Wrath clearing every blocker and sparing the Vampires, Austere
	// Command's artifacts) is cast now.
	if st.sweptSwingKills(sweeps, cp, b.opps) >= alone {
		return d, false
	}
	// A sweep that opens a bigger kill than the swing alone (its line
	// kills more seats) is cast now.
	if cost, ok := st.planCastCost(m, card, cp); ok {
		if k := p.killPieceOf(st, d.Index, m, card, cp, cost, b); k != nil {
			if plan, ok := p.lineKills(st, b, []*killPiece{k}, nil); ok && plan.kills > alone {
				return d, false
			}
		}
	}
	pass, best, bestVal := -1, -1, p.cfg.PassThreshold
	for i := range moves {
		switch moves[i].Kind {
		case legal.KindPass:
			if pass < 0 {
				pass = i
			}
		case legal.KindLand:
			if len(st.generalVals) == len(moves) && st.generalVals[i] > bestVal {
				best, bestVal = i, st.generalVals[i]
			}
		}
	}
	name := dead.ID
	for _, s := range st.view.Seats {
		if s.ID == dead.ID {
			name = s.Name
		}
	}
	why := fmt.Sprintf("the swing kills %s: %s waits for the second main phase", name, card.Name)
	if best >= 0 {
		return aiseat.Decision{Index: best, Reason: fmt.Sprintf("land drop (+%.2f); %s", bestVal, why)}, true
	}
	if pass >= 0 {
		return aiseat.Decision{Index: pass, Reason: why}, true
	}
	return d, false
}

// sweptSwingKills is how many of the opponents in opps the bot's
// all-in swing kills once the sweeps, cast with cp, have resolved: the
// creatures they remove (sweepShare, counted amounts read on this
// board) neither attack nor block.
func (st *state) sweptSwingKills(sweeps []protocol.SweepView, cp castParams, opps []*SeatEval) int {
	sweeps, spares := st.countedSweeps(sweeps, cp.Targets)
	removed := func(c *protocol.CardView) bool {
		if spares[c.InstanceID] {
			return false
		}
		for j := range sweeps {
			if st.sweepShare(c, &sweeps[j], cp.XValue) >= 0.5 {
				return true
			}
		}
		return false
	}
	var attackers []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me || !isCreature(c) || c.Tapped || c.SummoningSick || c.AttackingTarget != "" ||
			hasKeyword(c, "defender") || hasRestriction(c, "cant_attack") || removed(c) {
			continue
		}
		attackers = append(attackers, c)
	}
	kills := 0
	for _, o := range opps {
		var blockers []*protocol.CardView
		for _, c := range defenderBlockers(st, o.ID) {
			if !removed(c) {
				blockers = append(blockers, c)
			}
		}
		if lethalCombat(st, o.ID, attackers, blockers) >= o.Life {
			kills++
		}
	}
	return kills
}
