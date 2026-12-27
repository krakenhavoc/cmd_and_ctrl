package heuristic

import (
	"fmt"
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// turn_creature_attack.go — #8702: a creature only this turn attacks.
//
// A permanent that is a creature only until this turn ends
// (CardView.CreatureThisTurnOnly, #7833) is no blocker on any opponent's
// turn: a crewed Vehicle, an artifact Bello, Bard of the Brambles animates
// on its controller's turn, a Gideon. The attack planner still charged it
// for the defence it takes away, so it stayed home. In judged107's seed
// 10700302 round 12 the bot crewed Filigree Racer "to attack" and then
// attacked with Disa alone; in seed 10700100 round 5 Bello's indestructible
// Ghirapur Orrery stayed home at 31 life with nothing able to kill it.
//
// Like a borrowed creature (home_worth.go, #7640) it goes when the planner
// leaves it out, but unlike one it is the bot's to lose, so only at a seat
// where no set of untapped creatures that could block it kills it
// (gangKills). One whose {T} makes mana and has no vigilance is left out:
// attacking taps the mana it may still be wanted for, which a creature
// land's is. So is one with no power, and an attack that costs mana.

// turnCreature reports whether c is the bot's creature only this turn and
// free to attack without tapping a mana ability.
func turnCreature(c *protocol.CardView) bool {
	if !c.CreatureThisTurnOnly || combatPower(c) <= 0 {
		return false
	}
	if hasKeyword(c, "vigilance") {
		return true
	}
	return !slices.ContainsFunc(c.ManaAbilities, func(m protocol.ManaAbilityView) bool { return m.TapCost })
}

// turnCreatureAttack sends a creature only this turn that the planner
// left home at the seat its damage is worth most among those where no
// block kills it.
func (p *Policy) turnCreatureAttack(st *state, moves []legal.Move) (aiseat.Decision, bool) {
	if !p.cfg.TurnCreaturesAttack || !st.myTurn {
		return aiseat.Decision{}, false
	}
	best, bestVal, name := -1, 0.0, ""
	for i := range moves {
		if !plainAttack(moves[i]) || attackTaxValue(moves[i]) > 0 {
			continue
		}
		ap := decode[attackParams](moves[i].Params)
		atk, def := st.bf[ap.Attacker], st.evals[ap.Target]
		if atk == nil || def == nil || atk.Controller != st.me || !turnCreature(atk) ||
			def.NoDamage || def.CantLoseLife || def.Life <= 0 {
			continue
		}
		var able []*protocol.CardView
		for _, b := range defenderBlockers(st, ap.Target) {
			if couldBlock(st, ap.Target, atk, b) {
				able = append(able, b)
			}
		}
		if len(able) > 0 && gangKills(atk, able) {
			continue
		}
		v := float64(combatPower(atk)) * p.cfg.DamageToOpponent * st.threatDamageScale(ap.Target)
		if len(able) > 0 {
			v /= 2
		}
		if n, _ := declaredAgainst(st, ap.Target, true); n > 0 {
			v += p.cfg.LethalBonus
		}
		if v > bestVal {
			best, bestVal, name = i, v, atk.Name
		}
	}
	if best < 0 {
		return aiseat.Decision{}, false
	}
	return aiseat.Decision{
		Index:  best,
		Reason: fmt.Sprintf("attack: %s is a creature only this turn, so it blocks nothing at home, and no block kills it", name),
	}, true
}
