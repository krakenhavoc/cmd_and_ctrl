package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"

// plan_storm.go is Config.PlanStormLast (#8330, bot138): a spell with
// storm goes after the other casts of the turn plan.
//
// Storm copies a spell once for each other spell cast before it this turn
// (CR 702.40a), so a spell cast before it is a copy and one cast after it
// is not. Nothing on the wire said a spell had storm, so §4's order took
// it by value like any other spell, and the plan cast it first. In
// bot138's games four of ten storm casts came before another of the
// turn's own casts: seed 13800001 round 9 and seed 13810010 round 5 cast
// Elemental Eruption and then Winged Boots (one 4/4 Dragon, not two), and
// seed 13810000 round 6 cast it before Grapeshot (a Dragon short for one
// more damage).
//
// Purpose.Storm now says so (read off the card's rows, never declared),
// and such a member goes after the rest, beside a counted draw
// (planCountedDrawClass) and before a whole-hand discard, which would
// throw it away. Only the order moves: which casts the plan holds and what
// each is worth are unchanged.

// planStormClass is the place in §4's order of a storm spell: after the
// other spells, with a counted draw.
const planStormClass = planCountedDrawClass

// orderStormLast moves each candidate with storm after the other casts.
func (p *Policy) orderStormLast(cands []*planCandidate) {
	if !p.cfg.PlanStormLast {
		return
	}
	for _, c := range cands {
		if c.sweep || c.card == nil || c.card.Purpose == nil || c.card.Purpose.Storm == 0 {
			continue
		}
		c.class, c.baseClass = max(c.class, planStormClass), max(c.baseClass, planStormClass)
	}
}

// The plan's order reaches only its members, and a targeted cast is never
// one (planEligible): Grapeshot was cast before Talrand, Sky Summoner by
// the window's best single move (seed 13840013 round 8, +2.50 over
// +1.95, mana for both). castBeforeStorm is the same rule for that move:
// on the bot's own main phase with the stack empty, when the move it
// takes is a storm spell and another cast is on offer that the mana pays
// for together with it, that cast goes first: one above the window's bar,
// or one the turn's last window would make with the leftover mana
// (Talrand at +1.95 was, after the Grapeshot).
// Only a cast made at sorcery speed is moved ahead: an instant may be one
// a hold rule keeps for an opponent's turn. The storm spell is still on
// offer in the next window, one copy larger.

// castBeforeStorm is the move to make before the storm spell take, when
// there is one.
func (p *Policy) castBeforeStorm(st *state, moves []legal.Move, vals []float64, take int, bar float64) (int, bool) {
	if !p.cfg.PlanStormLast || take < 0 || !st.sorcerySpeed || st.stackBusy() || moves[take].Kind != legal.KindCast {
		return 0, false
	}
	sp := decode[castParams](moves[take].Params)
	storm := st.castSource(sp.InstanceID)
	if storm == nil || storm.Purpose == nil || storm.Purpose.Storm == 0 {
		return 0, false
	}
	stormCost, ok := st.planCastCost(moves[take], storm, sp)
	if !ok {
		return 0, false
	}
	base := st.manaAvailable(p.manaModel(st))
	best, bestVal := -1, 0.0
	for j := range moves {
		m := moves[j]
		if j == take || m.Kind != legal.KindCast || (best >= 0 && vals[j] <= bestVal) || p.instantSpeed(st, m) {
			continue
		}
		// Above the window's bar, or a cast the turn's last window makes
		// with the mana left over (ADR 0126 §5), which the storm spell
		// leaves when the two are paid together.
		if vals[j] <= bar && (vals[j] <= p.cfg.LeftoverThreshold || !p.leftoverEligible(st, m)) {
			continue
		}
		cp := decode[castParams](m.Params)
		c := st.castSource(cp.InstanceID)
		if c == nil || c.InstanceID == storm.InstanceID || isLand(c) || (c.Purpose != nil && c.Purpose.Storm > 0) {
			continue
		}
		cost, ok := st.planCastCost(m, c, cp)
		if !ok {
			continue
		}
		pair := []*planCandidate{{index: j, move: m, card: c, cost: cost}, {index: take, move: moves[take], card: storm, cost: stormCost}}
		if !planFeasible(base, pair, identityOrder(2), 3, nil) {
			continue
		}
		best, bestVal = j, vals[j]
	}
	return best, best >= 0
}
