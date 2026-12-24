package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// fight_reflect.go is Config.FightReflectsDamage (#7892, #3615 data71): a
// fight whose fighter pays back the damage it is dealt is worth that
// damage at an opponent.
//
// Brash Taunter is indestructible and reads "Whenever this creature is
// dealt damage, it deals that much damage to target opponent. {2}{R},
// {T}: This creature fights another target creature." The fight is the
// card: aimed at the bot's own 6/6 it deals 6 to an opponent and costs
// the 6/6 one damage. The row is in the view as "It deals that much
// damage to target opponent", flagged damaged_payoff (#7099), and fight
// pricing never read it. ownDamagePayoff looks for an "is dealt damage"
// label, so a fight at the bot's own creature was one "with no payoff
// for the damage" (−1.00), and fightValue priced a fight at an
// opponent's creature by what it kills alone (−0.10 at a Tarmogoyf the
// Taunter cannot hurt). In data71's 32 games the fight was offered in 31
// windows and never used (seed 7100004, rounds 6–9; seed 7100007, round
// 14).
//
// With the switch, an activated fight row ("this creature fights another
// target creature", or "target creature you control fights another
// target creature") whose fighter is the bot's own creature with such a
// row is priced by fightValue plus the reflected damage: the victim's
// power, when it is dealt (not prevented by the fighter's protection), at
// the opponent the bot gains most from hurting (giftsValue, which
// carries the danger premium and LethalBonus). That holds whoever
// controls the victim. The move keeps the rest of the activation's
// pricing: the mana, the tap of a blocker the bot needs at home.

// reflectingFighter reports whether fighter has a damaged_payoff row that
// deals the damage it is dealt to someone else ("it deals that much
// damage to target opponent", "to any target").
func reflectingFighter(fighter *protocol.CardView) bool {
	for i := range fighter.AbilityRows {
		r := &fighter.AbilityRows[i]
		if r.Kind == "triggered" && r.DamagedPayoff && strings.Contains(strings.ToLower(r.Label), "that much damage to") {
			return true
		}
	}
	return false
}

// reflectFight returns the fighter and victim of an activated fight row
// the rule prices, or nils.
func (p *Policy) reflectFight(st *state, cp activateParams) (fighter, victim *protocol.CardView) {
	if !p.cfg.FightReflectsDamage || len(cp.Targets) == 0 {
		return nil, nil
	}
	src := st.bf[cp.SourceCardID]
	if src == nil || src.Controller != st.me {
		return nil, nil
	}
	row := rowAt(src, cp.AbilityIndex)
	if row == nil {
		return nil, nil
	}
	for _, t := range cp.Targets {
		if t.Kind != "card" || rowEntryFor(src, cp.AbilityIndex, t) != nil {
			return nil, nil
		}
	}
	switch {
	case twoPickFight.MatchString(row.Label) && len(cp.Targets) == 2:
		fighter, victim = st.bf[cp.Targets[0].ID], st.bf[cp.Targets[1].ID]
	case selfFight.MatchString(row.Label) && len(cp.Targets) == 1:
		fighter, victim = src, st.bf[cp.Targets[0].ID]
	default:
		return nil, nil
	}
	if fighter == nil || victim == nil || !isCreature(fighter) || !isCreature(victim) ||
		fighter.Controller != st.me || !reflectingFighter(fighter) {
		return nil, nil
	}
	return fighter, victim
}

// reflectedDamageValue is dmg dealt to the opponent the bot gains most
// from hurting, or 0 when no opponent is left.
func (p *Policy) reflectedDamageValue(st *state, dmg int) float64 {
	if dmg <= 0 {
		return 0
	}
	best, found := 0.0, false
	for _, s := range st.view.Seats {
		if s.ID == st.me {
			continue
		}
		if e := st.evals[s.ID]; e == nil || e.Eliminated {
			continue
		}
		v := p.giftsValue(st, map[string]*giftAmounts{s.ID: {damage: dmg}}, nil)
		if !found || v > best {
			best, found = v, true
		}
	}
	return max(best, 0)
}

// reflectFightPicks is opposingFightPicks for a reflecting fighter: it
// returns rowTargets without the fight's picks, the fight's value with
// the damage it reflects, and whether it priced the fight.
func (p *Policy) reflectFightPicks(st *state, cp activateParams, rowTargets []targetRef) ([]targetRef, float64, bool) {
	fighter, victim := p.reflectFight(st, cp)
	if fighter == nil {
		return rowTargets, 0, false
	}
	v, ok := p.fightValue(st, fighter, []targetRef{{Kind: "card", ID: victim.InstanceID}})
	if !ok {
		return rowTargets, 0, false
	}
	if !protectedFrom(fighter, victim) {
		v += p.reflectedDamageValue(st, max(victim.Power, 0))
	}
	rest := make([]targetRef, 0, len(rowTargets))
	for _, t := range rowTargets {
		if t.Kind == "card" && (t.ID == fighter.InstanceID || t.ID == victim.InstanceID) {
			continue
		}
		rest = append(rest, t)
	}
	return rest, v, true
}
