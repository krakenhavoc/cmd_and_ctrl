package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// raceFreeExtra is the attacker a committed race or attrition plan
// still sends once its own swing is declared (Config.RaceSendsFreeExtras,
// #3615 judged40).
//
// raceAttack reads every creature outside the plan's swing as the
// reserve its crack-back check counted on, and stops. A creature that
// can't block (a Phoenix of Ash, a decayed Zombie) is no part of that
// reserve, and a vigilant one stays a blocker while it attacks. When no
// creature at the defending seat can block it either (freeAttack), its
// attack is damage for nothing: judged40's Phoenix of Ash, flying and
// unable to block, stayed home on 2 power with no flier across the
// table (`judged-3062907e-1217-s3`).
//
// The plan's target is taken first, then the seat with the least life.
// It reports false when no such attacker is on offer.
func (p *Policy) raceFreeExtra(st *state, moves []legal.Move, plan *racePlan) (aiseat.Decision, bool) {
	if !p.cfg.RaceSendsFreeExtras {
		return aiseat.Decision{}, false
	}
	inSwing := make(map[string]bool, len(plan.swing))
	for _, c := range plan.swing {
		inSwing[c.InstanceID] = true
	}
	best, bestOnTarget, bestLife := -1, false, 0
	for i := range moves {
		if !plainAttack(moves[i]) {
			continue
		}
		ap := decode[attackParams](moves[i].Params)
		if inSwing[ap.Attacker] {
			continue
		}
		atk, def := st.bf[ap.Attacker], st.evals[ap.Target]
		if atk == nil || def == nil {
			continue
		}
		if !hasRestriction(atk, "cant_block") && !hasKeyword(atk, "vigilance") {
			continue
		}
		if attackTaxValue(moves[i]) > 0 || !p.freeAttack(st, moves[i]) {
			continue
		}
		onTarget := ap.Target == plan.target
		switch {
		case best < 0,
			onTarget && !bestOnTarget,
			onTarget == bestOnTarget && def.Life < bestLife:
			best, bestOnTarget, bestLife = i, onTarget, def.Life
		}
	}
	if best < 0 {
		return aiseat.Decision{}, false
	}
	atk := st.bf[decode[attackParams](moves[best].Params).Attacker]
	why := "can't block"
	if !hasRestriction(atk, "cant_block") {
		why = "vigilance"
	}
	return aiseat.Decision{
		Index:  best,
		Reason: fmt.Sprintf("attack: the race's swing is declared; %s (%s) is no reserve and nothing blocks it, free damage", atk.Name, why),
	}, true
}
