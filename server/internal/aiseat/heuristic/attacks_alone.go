package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attacks_alone.go is Config.AttacksAloneKill (#7450): one attacker,
// declared alone (CR 506.5), whose "attacks alone" triggers make the kill.
//
// Squall, SeeD Mercenary gives a creature that attacks alone double
// strike. The swing (lethalPush) prices every attacker as it stands and
// sends them together, so it never saw the grant: in
// judged-1c9d2e24-1607-s1 (#3615 judged43) a seat at 3 life had no flier
// for Glamer Spinners (2/4 flying), whose lone attack deals 4, and the
// bot, at 7 life under that seat's Havoc Festival, stayed home.
//
// With the switch, when no swing kills, the bot looks for one attacker
// that kills a seat alone, past the seat's best block, with every
// instance of exalted it controls (CR 702.83a) and every declared
// LoneAttackerPump added. It sends that attacker, and then declares
// nothing beside it: a second attacker would undo the grant. A grant that
// makes no kill changes nothing.

// loneGrants is what the bot's permanents give a creature of its own that
// attacks alone. A source the stack already removes gives nothing.
func (st *state) loneGrants() []*protocol.PumpView {
	var out []*protocol.PumpView
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me {
			continue
		}
		var gives []*protocol.PumpView
		for _, a := range c.Abilities {
			if strings.EqualFold(strings.TrimSpace(a), "exalted") {
				gives = append(gives, &protocol.PumpView{Power: 1, Toughness: 1})
			}
		}
		for ri := range c.AbilityRows {
			r := &c.AbilityRows[ri]
			if r.Kind == "triggered" && !c.Unimplemented && r.Purpose != nil &&
				r.Purpose.Fires == "creature_attacks_alone" && r.Purpose.LoneAttackerPump != nil {
				gives = append(gives, r.Purpose.LoneAttackerPump)
			}
		}
		if len(gives) > 0 && !st.doomedOnStack(c, true, true) {
			out = append(out, gives...)
		}
	}
	return out
}

// loneKill reports whether atk, attacking def alone with grants added,
// kills it, and the damage to spare.
func (p *Policy) loneKill(st *state, def *SeatEval, atk *protocol.CardView, grants []*protocol.PumpView) (int, bool) {
	if def.Life <= 0 || def.Eliminated || def.NoDamage {
		return 0, false
	}
	rows := make([]*protocol.PurposeView, len(grants))
	for i, g := range grants {
		rows[i] = &protocol.PurposeView{Pump: g}
	}
	alone := []*protocol.CardView{pumped(atk, rows)}
	if p.trackKill(st, def, alone) {
		return 0, true
	}
	if def.CantLoseLife {
		return 0, false
	}
	spare := lethalCombat(st, def.ID, alone, defenderBlockers(st, def.ID)) - def.Life
	return spare, spare >= 0
}

// loneAttack is the attack of the one creature whose "attacks alone"
// grants kill a seat. decided is false when there is none, and the attack
// is planned as usual. Once that creature is declared it is true with ok
// false: nothing joins it.
func (p *Policy) loneAttack(st *state, moves []legal.Move) (d aiseat.Decision, ok, decided bool) {
	if !p.cfg.AttacksAloneKill {
		return d, false, false
	}
	grants := st.loneGrants()
	if len(grants) == 0 {
		return d, false, false
	}
	if n := st.myAttackers(); n > 1 {
		return d, false, false
	} else if n == 1 {
		for i := range st.view.Battlefield.Cards {
			c := &st.view.Battlefield.Cards[i]
			if c.Controller != st.me || c.AttackingTarget == "" {
				continue
			}
			def := st.evals[c.AttackingTarget]
			if def == nil {
				return d, false, false
			}
			_, kills := p.loneKill(st, def, c, grants)
			return d, false, kills
		}
	}
	// A creature that has to attack (CR 508.1d) would join any other.
	must := ""
	for i := range moves {
		if !plainAttack(moves[i]) {
			continue
		}
		c := st.bf[decode[attackParams](moves[i].Params).Attacker]
		if c == nil || !c.MustAttack || c.InstanceID == must {
			continue
		}
		if must != "" {
			return d, false, false
		}
		must = c.InstanceID
	}
	best, bestScale, bestSpare := -1, 0.0, 0
	for i := range moves {
		if !plainAttack(moves[i]) {
			continue
		}
		ap := decode[attackParams](moves[i].Params)
		atk, def := st.bf[ap.Attacker], st.evals[ap.Target]
		if atk == nil || def == nil || cantAttackAlone(atk) || (must != "" && ap.Attacker != must) {
			continue
		}
		spare, kills := p.loneKill(st, def, atk, grants)
		if !kills {
			continue
		}
		// The seat that threatens the bot most, then the surest kill.
		scale := st.threatDamageScale(ap.Target)
		if best < 0 || scale > bestScale || (scale == bestScale && spare > bestSpare) {
			best, bestScale, bestSpare = i, scale, spare
		}
	}
	if best < 0 {
		return d, false, false
	}
	return aiseat.Decision{Index: best, Reason: "attack: alone, for the kill its attacks-alone triggers make"}, true, true
}

// cantAttackAlone reads "can't attack alone" off c's static rows (Pet
// Sehlat): such a creature needs a companion, which undoes the grant.
func cantAttackAlone(c *protocol.CardView) bool {
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if l := strings.ToLower(r.Label); r.Kind == "static" && strings.Contains(l, "can't attack") && strings.Contains(l, "alone") {
			return true
		}
	}
	return false
}
