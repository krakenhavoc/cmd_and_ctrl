package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// raceForcingExtra is the attacker a committed race or attrition plan
// still sends at its own seat once its swing is declared, when that
// attacker forces a block it survives (Config.RaceSendsForcingExtras,
// #7413, #3615 judged47).
//
// raceAttack keeps every creature outside the plan's swing home as the
// reserve its crack-back check counted on. judged47's window
// (`judged-0bdd883b-895-s3`, seed 7566300, round 5): Seacoast Drake
// raced a seat on 2 with no flier, and Fire-Field Ogre (4/2 first
// strike) stayed home. The seat's only blocker was Ancient Hydra 5/1,
// which dies to the Ogre's first-strike damage before it deals any. The
// Ogre's attack kills the seat unless the Hydra blocks it, and the Hydra
// dies blocking it.
//
// An attacker qualifies when the swing's damage now plus its own reaches
// the seat's life (an unblocked attacker kills), no creature at the seat
// kills it in a block (blockerDies, first strike read) and the seat's
// creatures that could block it together deal less than its toughness
// (no gang block kills it either). The reserve it leaves is priced as
// one block: the bot's life must stay above the plan's crack-back plus
// the biggest power among its opponents' creatures.
func (p *Policy) raceForcingExtra(st *state, moves []legal.Move, plan *racePlan) (aiseat.Decision, bool) {
	if !p.cfg.RaceSendsForcingExtras || plan == nil || plan.target == "" || st.myEval == nil {
		return aiseat.Decision{}, false
	}
	def := st.evals[plan.target]
	if def == nil || def.NoDamage || def.CantLoseLife {
		return aiseat.Decision{}, false
	}
	biggest := 0
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me && isCreature(c) {
			biggest = max(biggest, combatPower(c))
		}
	}
	if st.myEval.Life <= plan.crack+biggest {
		return aiseat.Decision{}, false
	}
	inSwing := make(map[string]bool, len(plan.swing))
	for _, c := range plan.swing {
		inSwing[c.InstanceID] = true
	}
	blockers := defenderBlockers(st, plan.target)
	best, bestPower := -1, 0
	for i := range moves {
		if !plainAttack(moves[i]) {
			continue
		}
		ap := decode[attackParams](moves[i].Params)
		if inSwing[ap.Attacker] || ap.Target != plan.target || attackTaxValue(moves[i]) > 0 {
			continue
		}
		atk := st.bf[ap.Attacker]
		if atk == nil || plan.now+combatDamage(atk) < def.Life {
			continue
		}
		survives, gang := true, 0
		for _, b := range blockers {
			if !couldBlock(st, plan.target, atk, b) {
				continue
			}
			if blockerDies(b, atk) {
				survives = false
				break
			}
			gang += max(combatPower(b), 0)
		}
		if !survives || gang >= effectiveToughness(atk) && gang > 0 && countBlockers(st, plan.target, atk, blockers) > 1 {
			continue
		}
		if best < 0 || combatPower(atk) > bestPower {
			best, bestPower = i, combatPower(atk)
		}
	}
	if best < 0 {
		return aiseat.Decision{}, false
	}
	atk := st.bf[decode[attackParams](moves[best].Params).Attacker]
	return aiseat.Decision{
		Index: best,
		Reason: fmt.Sprintf("attack: the race's swing is declared; %s forces a block it survives at a seat on %d (crack-back %d + %d < my %d)",
			atk.Name, def.Life, plan.crack, biggest, st.myEval.Life),
	}, true
}

// countBlockers is how many of blockers could block atk at seat.
func countBlockers(st *state, seat string, atk *protocol.CardView, blockers []*protocol.CardView) int {
	n := 0
	for _, b := range blockers {
		if couldBlock(st, seat, atk, b) {
			n++
		}
	}
	return n
}
