package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// lone_attack.go — #7450: a lone attacker's grants in the kill.
//
// Squall, SeeD Mercenary's "Whenever a creature you control attacks
// alone, it gains double strike until end of turn" doubles what one
// creature deals when it is the only attacker (CR 506.5), and each
// exalted permanent the bot controls adds +1/+1 to it. The attack plan
// priced every attacker at its printed power and the all-in push counts
// the whole team, where no attacker is alone. judged43's window
// judged-1c9d2e24-1607-s1: Glamer Spinners 2/4 flying, alone, deals 4 to
// a seat at 3 with no flier or reach, and the bot passed.
//
// With Config.LoneAttackGrants, decideAttack first asks whether one
// creature, declared alone with these grants, kills a seat past every
// blocker it has (lethalCombat). When it does, that creature is declared
// and nothing joins it: a second attacker would end the grants.

// loneGrants is what attacking alone adds to the attacker: the +1/+1 of
// each exalted permanent the bot controls, and double strike when one
// of its triggered rows grants it to the lone attacker.
type loneGrants struct {
	exalted      int
	doubleStrike bool
}

func (g loneGrants) any() bool { return g.exalted > 0 || g.doubleStrike }

// ownLoneGrants reads the bot's battlefield for loneGrants.
func (st *state) ownLoneGrants() loneGrants {
	var g loneGrants
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me {
			continue
		}
		if hasKeyword(c, "exalted") {
			g.exalted++
		}
		for j := range c.AbilityRows {
			r := &c.AbilityRows[j]
			if r.Kind != "triggered" {
				continue
			}
			l := strings.ToLower(r.Label)
			if strings.Contains(l, "lone attacker gains") && strings.Contains(l, "double strike") {
				g.doubleStrike = true
			}
		}
	}
	return g
}

// alone is atk as it deals damage attacking alone under g.
func (g loneGrants) alone(atk *protocol.CardView) *protocol.CardView {
	c := *atk
	c.Power += g.exalted
	c.Toughness += g.exalted
	if g.doubleStrike && !hasKeyword(&c, "double strike") {
		c.Abilities = append(append([]string(nil), c.Abilities...), "double strike")
	}
	return &c
}

// loneKills reports whether atk, attacking def alone under g, deals at
// least def's life past the blockers def has.
func (p *Policy) loneKills(st *state, g loneGrants, atk *protocol.CardView, def string) bool {
	e := st.evals[def]
	if e == nil || e.Life <= 0 || e.NoDamage || e.CantLoseLife || hasKeyword(atk, "infect") {
		return false
	}
	return lethalCombat(st, def, []*protocol.CardView{g.alone(atk)}, defenderBlockers(st, def)) >= e.Life
}

// loneAttack is decideAttack's first question under
// Config.LoneAttackGrants. Nothing declared yet: the cheapest creature
// that kills a seat alone is declared at it. One creature declared and
// killing its seat alone: nothing more is declared (stop true), since a
// second attacker ends the grants. ok is false when neither holds.
func (p *Policy) loneAttack(st *state, moves []legal.Move) (d aiseat.Decision, stop, ok bool) {
	if !p.cfg.LoneAttackGrants {
		return aiseat.Decision{}, false, false
	}
	g := st.ownLoneGrants()
	if !g.any() {
		return aiseat.Decision{}, false, false
	}
	var declared []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		if c := &st.view.Battlefield.Cards[i]; c.Controller == st.me && c.AttackingTarget != "" {
			declared = append(declared, c)
		}
	}
	switch len(declared) {
	case 0:
	case 1:
		if p.loneKills(st, g, declared[0], declared[0].AttackingTarget) {
			return aiseat.Decision{}, true, true
		}
		return aiseat.Decision{}, false, false
	default:
		return aiseat.Decision{}, false, false
	}
	best, bestVal := -1, 0.0
	for i := range moves {
		if !plainAttack(moves[i]) {
			continue
		}
		ap := decode[attackParams](moves[i].Params)
		atk := st.bf[ap.Attacker]
		if atk == nil || st.evals[ap.Target] == nil || !p.loneKills(st, g, atk, ap.Target) {
			continue
		}
		if v := st.w.CreatureValue(atk); best < 0 || v < bestVal {
			best, bestVal = i, v
		}
	}
	if best < 0 {
		return aiseat.Decision{}, false, false
	}
	return aiseat.Decision{Index: best, Reason: "attack: alone for the kill"}, false, true
}
