package heuristic

import (
	"fmt"
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// push_pings.go — #6610 (look42): the bot's pings in the all-in kill
// check, mana-cost rows included.
//
// The kill search (lethal_search.go) counts the bot's free pings beside
// a line of casts, and once blocks are declared pingFinish (free rows)
// and activationKill (one row, as often as the open mana pays it, eng15)
// fire the pings that finish a seat beside the unblocked attack. But the
// swing itself was planned without them: lethalPush, the all-in check
// the attack planner reads, priced printed power alone. A {2}: 1 damage
// artifact with four lands open beside a 5/5 and a 2/2 into a seat on 5
// with one 3/3 was "not lethal", so the bot at 3 life kept its creatures
// home, and the pings it could pay for were never part of an attack.
//
// With Config.PingKills, Config.ActivationKills and
// Config.RepeatedActivationKills, on the bot's own turn from the
// beginning of combat to the declare-attackers step, lethalPush adds the
// most the bot's pings deal def: either its free pings (pingSources) or
// the one mana-cost ping row the open mana pays most often, which is
// what pingFinish and activationKill each fire later. The two are not
// added together, since neither fires for a kill that needs the other.
// The swing it is added to is the one without the activated and self
// pumps, which spend the same mana. A creature that pays for its own
// ping (counters or {T}) is left out of the swing. A seat with an attack
// tax the bot pays (kill_tax.go) is left to the swing alone.
//
// Before combat the mana may still go to a spell, and in look42's games
// it always had: the first main phase tapped the bot out, and combat
// came with no mana for any ping. So holdPingKillMana keeps it: in the
// precombat main phase, a cast or activation that spends the mana a
// swing-and-pings kill needs waits for the second main phase, as
// taxed_kill_hold.go does for an attack tax.

// pushPingsOn is whether the switches this file reads are on.
func (p *Policy) pushPingsOn() bool {
	return p.cfg.PingKills && p.cfg.ActivationKills && p.cfg.RepeatedActivationKills
}

// pushPingReach is the damage the bot's pings can add at def to a swing
// declared this combat, and the creatures that pay for them; zero
// outside its window.
func (p *Policy) pushPingReach(st *state, def *SeatEval) (int, map[string]bool) {
	if !p.pushPingsOn() || st.view == nil || !st.myTurn {
		return 0, nil
	}
	switch st.step {
	case "begin_combat", "declare_attackers":
	default:
		return 0, nil
	}
	free, mana, spent := p.pingReach(st, def, p.pingUnits(st))
	return max(free, mana), spent
}

// pingUnits is the mana the bot's untapped sources other than its
// creatures make: what pays for pings beside a swing.
func (p *Policy) pingUnits(st *state) []manaUnit {
	mm := p.manaModel(st)
	mm.noCreatures = true
	return st.manaAvailable(mm)
}

// pingReach is what the bot's free pings deal def, and what its best
// mana-cost ping row deals it paid from units, with the creatures that
// pay for the larger (which then do not attack). A seat with an attack
// tax the bot pays has no mana pings counted: the tax takes the mana.
func (p *Policy) pingReach(st *state, def *SeatEval, units []manaUnit) (free, mana int, spent map[string]bool) {
	if def.CantLoseLife || st.starSparesFace(p.cfg, def.ID) {
		return 0, 0, nil
	}
	srcs := p.pingSources(st)
	free, spent = pingTotal(srcs)
	for _, s := range srcs {
		if isCreature(s.src) && !s.counters {
			// A {T} pinger that attacks is tapped: it pings or it swings.
			if spent == nil {
				spent = map[string]bool{}
			}
			spent[s.src.InstanceID] = true
		}
	}
	if p.cfg.KillPaysAttackTax {
		if tax, known := st.seatAttackTax(def.ID); !known || tax > 0 {
			return free, 0, spent
		}
	}
	bestSrc := ""
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me || c.Unimplemented {
			continue
		}
		for j := range c.ActivatedAbilities {
			row := &c.ActivatedAbilities[j]
			one := p.manaPingAt(st, c, row, def.ID)
			if one <= 0 {
				continue
			}
			if n := manaPingTimes(c, row, units); n*one > mana {
				mana, bestSrc = n*one, ""
				if row.TapCost && isCreature(c) {
					bestSrc = c.InstanceID
				}
			}
		}
	}
	if mana <= free {
		return free, mana, spent
	}
	if bestSrc == "" {
		return free, mana, nil
	}
	return free, mana, map[string]bool{bestSrc: true}
}

// manaPingAt is what one activation of c's mana-cost ping row deals
// player seat, a counted loss (Ishkanah's one for each Spider) read off
// the board: zero for a row that costs anything but mana (and perhaps
// {T}), that cannot target seat, whose amount is an X, or whose damage
// is infect's.
func (p *Policy) manaPingAt(st *state, c *protocol.CardView, row *protocol.ActivatedAbilityView, seat string) int {
	if row.Purpose == nil || row.ManaCost == "" || row.LifeCost != 0 || row.EnergyCost != 0 || row.EnergyCostX || row.LoyaltyCost != nil ||
		row.SacrificeSelf || row.SacrificeLabel != "" || row.MillCost != 0 || row.Exhausted || row.OnceUsed ||
		row.CantActivate != "" || row.ConditionUnmet || row.SorcerySpeed ||
		row.CounterCostN > 0 || row.CounterCostAmong || row.CounterCostVariable || row.CounterCostAdd != 0 {
		return 0
	}
	switch row.TargetMode {
	case "any", "player", "opponent", "":
	default:
		return 0
	}
	if row.LegalTargets != nil && !slices.Contains(row.LegalTargets.Players, seat) {
		return 0
	}
	e := p.countedLossEntry(st, entryAt(row.Purpose, 0))
	if e == nil || e.DamageIsX {
		return 0
	}
	n := e.LifeLoss
	if !hasKeyword(c, "infect") {
		n += e.Damage
	}
	return n
}

// manaPingTimes is how many times units pay for c's row in a row: once
// for a {T} row or one that says "only once", none for an X.
func manaPingTimes(c *protocol.CardView, row *protocol.ActivatedAbilityView, units []manaUnit) int {
	cost := row.ManaCost
	if row.ChargedManaCost != nil {
		cost = *row.ChargedManaCost
	}
	if strings.ContainsAny(cost, "XYZ") {
		return 0
	}
	limit := 20
	if row.TapCost {
		if c.Tapped || c.ActivationSick() {
			return 0
		}
		limit = 1
	}
	if strings.Contains(strings.ToLower(row.Label), "only once") {
		limit = 1
	}
	mc := parseManaCost(cost, 0)
	n := 0
	for ; n < limit; n++ {
		left, ok := payMana(units, mc, nil)
		if !ok {
			break
		}
		units = left
	}
	return n
}

// pushPingsKill reports whether the swing at def kills with the bot's
// pings added (pushPingReach): attackers are the swing before any pump
// that spends mana, the pingers that pay for their pings taken out.
func (p *Policy) pushPingsKill(st *state, def *SeatEval, attackers, elsewhere, blockers []*protocol.CardView) bool {
	reach, spent := p.pushPingReach(st, def)
	if reach <= 0 {
		return false
	}
	sw := withoutSpent(attackers, spent)
	sw = append(sw, elsewhere...)
	through := lethalCombat(st, def.ID, sw, blockers)
	return through+reach >= def.Life && !p.pushGainShort(st, def, sw, through+reach, func(set []*protocol.CardView) int {
		return lethalCombat(st, def.ID, set, blockers) + reach
	})
}

// withoutSpent is attackers less the creatures in spent.
func withoutSpent(attackers []*protocol.CardView, spent map[string]bool) []*protocol.CardView {
	out := make([]*protocol.CardView, 0, len(attackers))
	for _, a := range attackers {
		if !spent[a.InstanceID] {
			out = append(out, a)
		}
	}
	return out
}

// holdPingKillMana is the main-phase half: in the bot's own precombat
// main phase, when the all-in swing and the mana-cost pings its open
// mana pays for kill a seat the swing alone does not, and the move about
// to be made spends mana that leaves the pings short, the move waits:
// the turn's land drop is made instead if there is one, else the bot
// passes to combat (swingFirst, as taxed_kill_hold.go does for an attack
// tax). A ping itself, and a cast that is a piece of a kill line
// (killPieceOf), are made as before.
func (p *Policy) holdPingKillMana(st *state, moves []legal.Move, d aiseat.Decision) (aiseat.Decision, bool) {
	if !p.pushPingsOn() || st.view == nil || !st.myTurn || !st.sorcerySpeed ||
		st.step != "precombat_main" || d.Index < 0 || d.Index >= len(moves) {
		return d, false
	}
	m := moves[d.Index]
	spend, card, ok := p.moveManaSpend(st, m)
	if !ok || spend <= 0 {
		return d, false
	}
	var cost manaCost
	switch m.Kind {
	case legal.KindCast:
		cp := decode[castParams](m.Params)
		c, ok := st.planCastCost(m, card, cp)
		if !ok {
			return d, false
		}
		cost = c
	case legal.KindActivate:
		ap := decode[activateParams](m.Params)
		if src := st.bf[ap.SourceCardID]; src != nil && pingEntry(activatedRow(src, ap.AbilityIndex)) > 0 {
			return d, false
		}
		cost = parseManaCost(m.Cost.Mana, 0)
	default:
		return d, false
	}
	units := p.pingUnits(st)
	left, paid := payMana(units, cost, nil)
	if !paid {
		left = nil
	}
	b := p.lethalBoardOf(st)
	var dead *SeatEval
	for _, o := range b.opps {
		if b.baseHits[o.ID] >= o.Life {
			// The swing kills alone: developAfterKill's.
			continue
		}
		free, mana, spent := p.pingReach(st, o, units)
		if mana <= free || p.teamDamage(st, o, nil, nil, nil, spent, nil, false, nil, b.spare)+mana < o.Life {
			continue
		}
		free2, mana2, spent2 := p.pingReach(st, o, left)
		if p.teamDamage(st, o, nil, nil, nil, spent2, nil, false, nil, b.spare)+max(free2, mana2) >= o.Life {
			continue
		}
		dead = o
		break
	}
	if dead == nil {
		return d, false
	}
	if m.Kind == legal.KindCast {
		cp := decode[castParams](m.Params)
		if p.killPieceOf(st, d.Index, m, card, cp, cost, b) != nil {
			return d, false
		}
	}
	name := m.Label
	if card != nil {
		name = card.Name
	}
	d2, ok := p.swingFirst(st, moves, d, dead, &protocol.CardView{Name: name})
	if ok {
		d2.Reason += fmt.Sprintf(" (it would spend %d of the mana the pings beside the swing need)", spend)
	}
	return d2, ok
}
