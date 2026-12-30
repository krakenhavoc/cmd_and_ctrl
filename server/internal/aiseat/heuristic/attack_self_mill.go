package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_self_mill.go is Config.AttackMillsKeepLibrary (#8654): an
// attacker whose own mandatory "whenever this creature attacks, mill N
// cards" trigger would leave the bot's library under the floor
// MillsKeepLibrary keeps (self_mill.go, selfMillShort) stays home, unless
// the attack sets up a kill of the seat it attacks (lethalPush).
//
// In data123's seed 12270302 (round 14) dsc-death-toll attacked with
// Winter, Cynical Opportunist at a library of 3. Her mill took all three,
// and the seat lost to its next draw at 39 life. The attack dealt 2 damage
// to a seat at 10. Her row now declares Fires self_attacks and SelfMills
// 3, as do Kagha, Shadow Archdruid's, Screaming Phantom's and Diviner of
// Mist's. An optional row (World Shaper's, Hedge Shredder's) declares
// none: its confirm is the may-mill answer's. It reads the same floor, so it is on only with MillsKeepLibrary.
// Off (BaselineConfig and `heuristic-without:AttackMillsKeepLibrary`) the
// attack is priced as before.

//
// #8706 added two the row's fixed SelfMills couldn't say. Blight Titan's
// "whenever this creature enters or attacks, mill two cards" is one row:
// it declares the attack's mill, and its OwnEntry (own_entry) lets
// p.entersSelfMills read the same mill for a cast. The Sabertooth Wizard's
// "mill cards equal to its power" declares SelfMillsCounted source_power,
// read here as the attacker's power now.

// attackSelfMills is the cards atk's own mandatory attack triggers declare
// they mill from the bot's library.
func attackSelfMills(atk *protocol.CardView) int {
	n := 0
	for ri := range atk.AbilityRows {
		r := &atk.AbilityRows[ri]
		if r.Kind == "triggered" && r.Purpose != nil && r.Purpose.Fires == "self_attacks" {
			n += max(r.Purpose.SelfMills, 0)
			if r.Purpose.SelfMillsCounted == "source_power" {
				n += max(atk.Power, 0)
			}
		}
	}
	return n
}

// attackMillsShort reports how many cards atk's attack at target mills
// the bot when that leaves the library under the floor and the attack
// sets up no kill of target.
func (p *Policy) attackMillsShort(st *state, atk *protocol.CardView, target string) (int, bool) {
	if !p.cfg.AttackMillsKeepLibrary || atk == nil || atk.Controller != st.me {
		return 0, false
	}
	n := attackSelfMills(atk)
	if !p.selfMillShort(st, n) {
		return n, false
	}
	for _, o := range st.opps {
		if o.ID == target && p.lethalPushNow(st, o) {
			return n, false
		}
	}
	return n, true
}

// attackSelfMillGate checks decideAttack's pick d. When its attacker's
// attack trigger mills the library under the floor for no kill, it picks
// again without that creature's attacks, or passes. ok is false when d
// stands.
func (p *Policy) attackSelfMillGate(st *state, moves []legal.Move, d aiseat.Decision) (aiseat.Decision, bool) {
	if !p.cfg.AttackMillsKeepLibrary || d.Index < 0 || d.Index >= len(moves) || moves[d.Index].Kind != legal.KindAttack || st.seat == nil {
		return d, false
	}
	short := func(m legal.Move) (int, bool) {
		if m.Kind != legal.KindAttack {
			return 0, false
		}
		ap := decode[attackParams](m.Params)
		return p.attackMillsShort(st, st.bf[ap.Attacker], ap.Target)
	}
	n, bad := short(moves[d.Index])
	if !bad {
		return d, false
	}
	name := st.bf[decode[attackParams](moves[d.Index].Params).Attacker].Name
	why := fmt.Sprintf("attack: %s's attack trigger mills %d from a library of %d, under the floor, for no kill (#8654)", name, n, st.seat.Library.Count)
	var kept []legal.Move
	var index []int
	for i, m := range moves {
		if _, bad := short(m); bad {
			continue
		}
		kept = append(kept, m)
		index = append(index, i)
	}
	if d2, ok := p.decideAttack(st, kept); ok && d2.Index >= 0 && d2.Index < len(index) {
		d2.Index = index[d2.Index]
		d2.Reason = why + "; " + d2.Reason
		return d2, true
	}
	for i, m := range moves {
		if m.Kind == legal.KindPass {
			return aiseat.Decision{Index: i, Reason: why}, true
		}
	}
	return d, false
}
