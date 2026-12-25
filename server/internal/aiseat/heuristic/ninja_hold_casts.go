package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"

// ninja_hold_casts.go is #8272's Config.NinjaHoldKeepsCasts.
//
// spendsNinjutsuMana (#8146) holds a precombat cast that would spend a
// held Ninja's ninjutsu mana, because "the second main phase still offers
// the cast with the same mana". #8190 (activationSpendsNinjaHold) kept
// that mana from activations and sinks. Nothing kept it from the other
// casts: one that leaves the ninjutsu cost payable is still cast, alone
// or as the turn plan's first member, and it can spend the held cast's
// mana. By the second main phase the held cast is no longer affordable.
//
// bot129's seed 12901000 game 15519579, round 10: at 14 life under
// Avenger of Zendikar and twelve Plants, dimir-ninjas held Kindred
// Dominance (+65.77) for a Ninja's ninjutsu, cast Silver-Fur Master →
// Ledger Shredder (+6.56) as its plan, didn't attack, and had 2 mana left
// in its second main phase. The Plants killed it the next turn.
//
// So, in the window where holdsNinja held a cast (held is the best one,
// priced heldVal), a cast i waits when what it leaves no longer pays the
// held cast and the held cast is worth more than v. For a plan, i is its
// first member and v the plan's total. Each window asks again, so a plan
// whose later member would spend the held cast's mana waits there.
func (p *Policy) castSpendsNinjaHold(st *state, moves []legal.Move, i int, v float64, held int, heldVal float64) bool {
	if !p.cfg.NinjaHoldKeepsCasts || i < 0 || held < 0 || i == held || i >= len(moves) || moves[i].Kind != legal.KindCast {
		return false
	}
	if heldVal <= v {
		return false
	}
	cost, ok := p.moveCost(st, moves[i])
	if !ok || cost.total() == 0 {
		return false
	}
	hc, ok := p.heldCastOf(st, moves, held, heldVal)
	return ok && costLeavesHeld(st.manaAvailable(p.manaModel(st)), cost, hc.cost)
}

// planSpendsNinjaHold reports whether the plan's first cast this turn
// spends the mana of the window's best cast held for ninjutsu, worth more
// than the plan (castSpendsNinjaHold). A plan whose first member is held
// for the end step casts nothing now.
func (p *Policy) planSpendsNinjaHold(st *state, moves []legal.Move, pl turnPlan, held int, heldVal float64) bool {
	if !p.cfg.NinjaHoldKeepsCasts || len(pl.members) == 0 || pl.isHeld(pl.members[0]) {
		return false
	}
	return p.castSpendsNinjaHold(st, moves, pl.members[0].index, pl.value, held, heldVal)
}

// ninjaHeldBest is the window's best cast that holdsNinja holds, by the
// prices decideGeneral gave it (st.generalVals), for a decision made
// after that loop: holdUp's line. -1 when it held none above the bar.
func (p *Policy) ninjaHeldBest(st *state, moves []legal.Move) (int, float64) {
	if !p.cfg.NinjaHoldKeepsCasts || len(st.generalVals) != len(moves) {
		return -1, 0
	}
	best, bestVal := -1, 0.0
	for i := range moves {
		v := st.generalVals[i]
		if v > p.cfg.PassThreshold && (best < 0 || v > bestVal) && p.holdsNinja(st, moves[i]) {
			best, bestVal = i, v
		}
	}
	return best, bestVal
}
