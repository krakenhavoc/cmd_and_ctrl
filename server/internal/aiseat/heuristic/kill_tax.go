package heuristic

import (
	"regexp"
	"sort"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// kill_tax.go is #7121's Config.KillPaysAttackTax: the kill checks count
// only the attackers the bot's mana pays a seat's attack tax for
// (CR 508.1h: Propaganda, Ghostly Prison, Windborn Muse, Sphere of
// Safety, Baird).
//
// #3615's lead audit (closeout1) found a simic-ramp seat on 124 life with
// 25 untapped Overrun-pumped tramplers that declared no attacker at all
// (seed 124803, round 10). lethalPush said yes for two seats: the one on
// 45 with fourteen small blockers, and the group-hug seat on 15 behind
// Windborn Muse's {2} a creature. trimLethalPush kept the seat with the
// least life left, the taxed one; Overrun and Wurmcoil Engine had spent
// the mana, so no attack at it was offered, and the free kill on 45 had
// already been dropped. The kill search's swing (teamDamage) read the
// same board and had cast Overrun as "lethal" at the same seat. Of the
// audit's 117 lethal-line casts, 14 killed nobody that turn, 8 of them at
// the group-hug deck's tables.
//
// The tax was not the only thing in the way: the bot had taken Orzhov
// Advokist's two counters in its upkeep, so it could not attack that seat
// at all this turn. In a window that offers attacks the moves are the
// engine's own answer to who may attack whom (taxes it can pay one at a
// time, Advokist, Propaganda, a goad), so with the switch an all-in swing
// at a seat counts only the creatures offered an attack at it.
//
// With the switch, too, an all-in swing at a taxed seat is the attackers
// already declared at it plus, of the creatures that could still join,
// as many as the bot's untapped mana pays the tax for, the most powerful
// first. In the declare-attackers step the tax is the engine's own price
// for one creature (TurnView.AttackTargets); before combat it is read off
// the seat's permanents: a fixed {N} (attackTaxPer), or Sphere of
// Safety's {X} by the seat's enchantments. A tax of another {X} is not
// read, and the swing at that seat counts no attacker that has to pay
// it. The kill search counts the mana its line leaves. Off (BaselineConfig
// and the arena's `heuristic-killfreetax`) the swing counts every
// creature, as before.

// sphereTaxRe is Sphere of Safety's tax: {X} a creature, where X is the
// number of enchantments the taxing seat controls.
var sphereTaxRe = regexp.MustCompile(`(?i)^creatures can't attack you(?: or planeswalkers you control)? unless their controller pays \{x\} for each .*where x is the number of enchantments you control`)

// otherXTaxRe is any other {X} attack tax, whose size is not read.
var otherXTaxRe = regexp.MustCompile(`(?i)^creatures can't attack you(?: or planeswalkers you control)? unless their controller pays \{x\}`)

// seatAttackTax is the mana one creature pays to attack seat def, and
// whether the bot can read it.
func (st *state) seatAttackTax(def string) (int, bool) {
	if st.view == nil {
		return 0, true
	}
	if rows := st.view.Turn.AttackTargets; len(rows) > 0 {
		for i := range rows {
			if rows[i].ID == def {
				return manaValue(rows[i].Tax, 0), true
			}
		}
	}
	tax, known, enchantments, sphere := 0, true, 0, 0
	cards := st.view.Battlefield.Cards
	for i := range cards {
		c := &cards[i]
		if c.Controller != def {
			continue
		}
		if isType(c, "enchantment") {
			enchantments++
		}
		tax += attackTaxPer(c)
		for j := range c.AbilityRows {
			r := &c.AbilityRows[j]
			if r.Kind != "static" {
				continue
			}
			label := strings.TrimSpace(r.Label)
			switch {
			case sphereTaxRe.MatchString(label):
				sphere++
			case otherXTaxRe.MatchString(label):
				known = false
			}
		}
	}
	return tax + sphere*enchantments, known
}

// spareMana is the bot's untapped mana, as the turn plan counts it.
func (p *Policy) spareMana(st *state) int {
	return len(st.manaAvailable(p.manaModel(st)))
}

// payableSwing is attackers, the creatures an all-in swing at def would
// send, less the ones whose attack tax spare mana cannot pay: every
// creature already attacking def stays, and of the rest the most
// powerful ones the mana pays for. attackers is returned as it is when
// the switch is off or def charges nothing.
func (p *Policy) payableSwing(st *state, def string, attackers []*protocol.CardView, spare int) []*protocol.CardView {
	if !p.cfg.KillPaysAttackTax || len(attackers) == 0 {
		return attackers
	}
	tax, known := st.seatAttackTax(def)
	if known && tax <= 0 {
		return attackers
	}
	n := 0
	if known {
		n = max(spare, 0) / tax
	}
	out := make([]*protocol.CardView, 0, len(attackers))
	var joiners []*protocol.CardView
	for _, c := range attackers {
		// A creature already attacking paid as it was declared, and a
		// token a "whenever you attack" row makes enters attacking
		// (attackTokens marks it so).
		if c.AttackingTarget == def {
			out = append(out, c)
			continue
		}
		joiners = append(joiners, c)
	}
	if n >= len(joiners) {
		return attackers
	}
	sort.SliceStable(joiners, func(i, j int) bool { return swingHit(joiners[i]) > swingHit(joiners[j]) })
	return append(out, joiners[:n]...)
}

// swingHit is the damage a creature deals in one combat (combatPower),
// double strike counted twice.
func swingHit(c *protocol.CardView) int {
	if hasKeyword(c, "double strike") {
		return 2 * combatPower(c)
	}
	return combatPower(c)
}

// noteAttackOffers records, from a window's plain attack moves, which
// creatures may attack which seat (st.attackOffers). A window with no
// attack on offer records nothing.
func (p *Policy) noteAttackOffers(st *state, moves []legal.Move) {
	if !p.cfg.KillPaysAttackTax {
		return
	}
	var offers map[string]map[string]bool
	for i := range moves {
		if !plainAttack(moves[i]) {
			continue
		}
		ap := decode[attackParams](moves[i].Params)
		if offers == nil {
			offers = map[string]map[string]bool{}
		}
		if offers[ap.Target] == nil {
			offers[ap.Target] = map[string]bool{}
		}
		offers[ap.Target][ap.Attacker] = true
	}
	st.attackOffers = offers
	if m := st.crackMemory; m != nil {
		// #8623: the kill they remember read the offers before these.
		m.openedBases, m.opened = nil, nil
		// #9997: and so may the crack-backs keepValue remembers.
		m.focus = nil
		m.walkerGuards = nil
	}
}

// offeredAttack reports whether creature id may join an attack at seat
// def: always, unless the switch is on and the window's moves say who
// may attack whom and offer it no attack at def.
func (st *state) offeredAttack(cfg Config, def, id string) bool {
	if !cfg.KillPaysAttackTax || st.attackOffers == nil {
		return true
	}
	return st.attackOffers[def][id]
}
