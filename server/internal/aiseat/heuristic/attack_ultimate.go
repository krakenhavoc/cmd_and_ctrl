package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_ultimate.go is #6897's two attack-target prices.
//
// Config.AttackUltimates: an opponent's planeswalker one or two turns
// from its ultimate is attacked before any race or attrition plan. Lord
// Windgrace on 7 loyalty (+2 a turn) reaches its −11 board wipe in two
// turns, and the race and attrition plans, which price seats and not
// planeswalkers, sent vigilant Atraxa at a player instead (seed 24403
// round 6), and Evolution Sage at Windgrace's controller with Windgrace
// on 9 (seed 24401 round 10). An attack that pushes the ultimate back by
// at least a turn is priced at the walker's attack value plus the
// walker's worth again (the ultimate it delays) and taken first when that
// clears the pass bar; a seat the swing kills still comes first.
//
// Config.UntaxedFocus: the focus bonus does not pay an attack tax. With
// an untaxed seat open to the same attacker, Tireless Provisioner paid
// {2}{2} into Ghostly Prison and Sphere of Safety because the focus seat
// was behind them (seed 24401 round 8). The focus bonus now goes to a
// taxed attack only when the attacker has no untaxed seat to hit.

// ultimateCost is the most loyalty an ability of w removes when it is an
// ultimate (more than w enters with, CR 306.5b), and the most any of its
// abilities adds. ok is false when w has no such ability.
func ultimateCost(w *protocol.CardView) (ult, plus int, ok bool) {
	for i := range w.ActivatedAbilities {
		a := &w.ActivatedAbilities[i]
		if a.LoyaltyCost == nil || a.LoyaltyCostX {
			continue
		}
		c := *a.LoyaltyCost
		if c > plus {
			plus = c
		}
		if -c > ult {
			ult = -c
		}
	}
	start := w.StartingLoyalty
	return ult, plus, ult > 0 && ult > start
}

// turnsToUltimate is how many of its controller's turns w needs, adding
// its best plus each turn, before it can pay its ultimate with loyalty
// left: 0 when it can now. ok is false when it never can.
func turnsToUltimate(w *protocol.CardView, loyalty int) (int, bool) {
	ult, plus, ok := ultimateCost(w)
	if !ok {
		return 0, false
	}
	if loyalty >= ult {
		return 0, true
	}
	if plus <= 0 {
		return 0, false
	}
	return (ult - loyalty + plus - 1) / plus, true
}

// ultimateDelay is how many turns an attack of power dealt to w puts its
// ultimate back, when w is within two turns of it. 0 otherwise.
func ultimateDelay(w *protocol.CardView, left, power int) int {
	now, ok := turnsToUltimate(w, left)
	if !ok || now > 2 {
		return 0
	}
	after := left - power
	if after <= 0 {
		return 3 - now // dead: the ultimate is gone
	}
	later, ok := turnsToUltimate(w, after)
	if !ok {
		return 3 - now
	}
	return later - now
}

// urgentWalkerAttack is the best attack at an opponent's planeswalker
// near its ultimate, priced with the ultimate it delays. ok is false
// when none clears the pass bar.
func (p *Policy) urgentWalkerAttack(st *state, moves []legal.Move, home []*protocol.CardView, keepHome, available int) (aiseat.Decision, bool) {
	if !p.cfg.AttackUltimates || !p.cfg.AttackPlaneswalkers {
		return aiseat.Decision{}, false
	}
	best, bestVal, bestReason := -1, 0.0, ""
	for i := range moves {
		if !plainAttack(moves[i]) {
			continue
		}
		ap := decode[attackParams](moves[i].Params)
		atk, w := st.bf[ap.Attacker], st.bf[ap.Target]
		if atk == nil || w == nil || st.evals[ap.Target] != nil || !isType(w, "planeswalker") {
			continue
		}
		left := w.Counters["loyalty"]
		for j := range st.view.Battlefield.Cards {
			c := &st.view.Battlefield.Cards[j]
			if c.Controller == st.me && c.AttackingTarget == w.InstanceID && c.InstanceID != atk.InstanceID {
				left -= combatPower(c)
			}
		}
		d := ultimateDelay(w, left, combatPower(atk))
		if d <= 0 || p.blockKeepsUltimate(st, atk, w, left) {
			continue
		}
		v, reason, ok := p.walkerAttack(st, moves[i], atk, home, nil, nil, keepHome, available)
		if !ok || v <= 0 {
			continue
		}
		v += st.permanentValue(w) * p.cfg.RemovalConfidence
		reason += fmt.Sprintf(" (puts its ultimate back %d turn(s))", d)
		if best < 0 || v > bestVal {
			best, bestVal, bestReason = i, v, reason
		}
	}
	if best < 0 || bestVal <= p.cfg.PassThreshold {
		return aiseat.Decision{}, false
	}
	return aiseat.Decision{Index: best, Reason: fmt.Sprintf("attack: %s (+%.2f)", bestReason, bestVal)}, true
}

// untaxedSeatAttackers is the set of attackers with an attack at an
// opponent (not a planeswalker) that costs nothing.
func untaxedSeatAttackers(st *state, moves []legal.Move) map[string]bool {
	out := map[string]bool{}
	for i := range moves {
		if !plainAttack(moves[i]) || attackTaxValue(moves[i]) > 0 {
			continue
		}
		ap := decode[attackParams](moves[i].Params)
		if e := st.evals[ap.Target]; e != nil && !e.Eliminated && !e.NoDamage {
			out[ap.Attacker] = true
		}
	}
	return out
}

// redirectToUltimate sends an attack the bot has chosen at a seat to that
// seat's planeswalker near its ultimate instead, when the same attacker
// may attack it and the damage puts the ultimate back: the same
// defender's creatures can block either attack, so the walker is the
// better use of it. d is returned unchanged otherwise.
func (p *Policy) redirectToUltimate(st *state, moves []legal.Move, d aiseat.Decision) aiseat.Decision {
	if !p.cfg.AttackUltimates || !p.cfg.AttackPlaneswalkers || d.Index < 0 || d.Index >= len(moves) || !plainAttack(moves[d.Index]) {
		return d
	}
	chosen := decode[attackParams](moves[d.Index].Params)
	atk := st.bf[chosen.Attacker]
	if atk == nil || st.evals[chosen.Target] == nil {
		return d
	}
	tax := attackTaxValue(moves[d.Index])
	best, bestDelay := -1, 0
	for i := range moves {
		if !plainAttack(moves[i]) || attackTaxValue(moves[i]) > tax {
			continue
		}
		ap := decode[attackParams](moves[i].Params)
		w := st.bf[ap.Target]
		if ap.Attacker != chosen.Attacker || w == nil || w.Controller != chosen.Target || !isType(w, "planeswalker") {
			continue
		}
		left := w.Counters["loyalty"]
		for j := range st.view.Battlefield.Cards {
			c := &st.view.Battlefield.Cards[j]
			if c.Controller == st.me && c.AttackingTarget == w.InstanceID {
				left -= combatPower(c)
			}
		}
		if dl := ultimateDelay(w, left, combatPower(atk)); dl > bestDelay {
			best, bestDelay = i, dl
		}
	}
	if best < 0 {
		return d
	}
	w := st.bf[decode[attackParams](moves[best].Params).Target]
	return aiseat.Decision{Index: best, Reason: fmt.Sprintf("%s; at %s instead, its ultimate put back %d turn(s)", d.Reason, w.Name, bestDelay)}
}
