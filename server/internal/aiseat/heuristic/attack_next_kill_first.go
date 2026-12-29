package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// attack_next_kill_first.go — #9813: a kill another seat takes first
// (Config.NextKillFirst).
//
// nextKillValue (attack_next_kill.go, #6609) pays NextKillBonus for
// damage that brings a seat within what the bot deals it on its next
// turn. At a four-seat table every other opponent takes a turn before
// that one. When one of them can already put the rest of the seat's
// life through its blockers, the seat dies on that player's turn, not
// the bot's: the bonus set up someone else's kill, usually the leader's,
// and the damage went to a seat that was dying anyway instead of a live
// threat.
//
// bot280's audit, seed 28000012 round 6: seat 1, the table's runaway
// leader (twice the second seat's Score), hits seat 0 to 15 with a 15
// power flyer. Seat 2 then sends Zinnia, Valley's Voice at seat 0 at
// +4.43, 3.00 of it "toward next turn's kill: life 15, reach 12", and
// the rest of its team after it; seat 0 drops to 6 and the leader's
// flyer kills it before seat 2 untaps.
//
// With the switch on, no bonus goes to an attack at def when an
// opponent other than def, taking a turn before the bot's next, has the
// power to deal def the life it has left once this attacker and the
// ones already declared at it connect. That opponent's creatures all
// untap and lose summoning sickness by its turn; def's creatures all
// stand as blockers, one per attacker (unblockedPower).
//
// The two-turn race (race.go) and the attrition plan (attrition.go) ask
// a narrower question: can another opponent finish the seat before the
// bot's next turn even if the bot deals it nothing now? Then a race
// there never gets its "next" and its "now" is wasted on a seat that is
// already dead, so neither starts a new line there. In the round above,
// seat 0 on 15 had no flyer for the leader's three 5/5 Demons, and seat
// 2's Emeria Angel and Bird followed Zinnia in "7 now + 12 next turn ≥
// their 15 life". The narrower test leaves a race whose own damage
// brings the seat within someone's reach: taking a seat out is worth
// something whoever finishes it, and judged-6574b032-1382-s1's race at
// the seat on 12 is right. A race already under way, with attackers
// declared at the seat, is finished as before: its plan may be what
// keeps the rest of the team home. The ordinary attack price, the
// threat scale and the kill this turn are unchanged.

// killTakenFirst reports whether an opponent who takes a turn before the
// bot's next can finish def once atk and the bot's attackers already
// declared at def connect.
func (st *state) killTakenFirst(def *SeatEval, atk *protocol.CardView) bool {
	if def == nil || def.Life <= 0 || def.CantLoseLife {
		return false
	}
	left := def.Life
	if !hasKeyword(atk, "infect") {
		left -= combatPower(atk)
	}
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if isCreature(c) && c.Controller == st.me && c.AttackingTarget == def.ID && c.InstanceID != atk.InstanceID &&
			!hasKeyword(c, "infect") && !canBeBlockedAt(st, def.ID, c) {
			left -= combatPower(c)
		}
	}
	return st.lifeTakenFirst(def, left)
}

// lifeTakenFirst reports whether an opponent other than def, taking a
// turn before the bot's next, can deal def left life through def's
// creatures. Nothing is left to take when left is 0 or less: that kill
// is this turn's.
func (st *state) lifeTakenFirst(def *SeatEval, left int) bool {
	if def == nil || def.Life <= 0 || def.CantLoseLife || left <= 0 {
		return false
	}
	var blockers []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		if c := &st.view.Battlefield.Cards[i]; c.Controller == def.ID && isCreature(c) {
			blockers = append(blockers, c)
		}
	}
	for _, o := range st.seatsBeforeUntap() {
		if o.ID == def.ID || st.ally(o.ID) || st.sameTeam(o.ID, def.ID) {
			continue
		}
		if unblockedPower(st, def.ID, st.swingOf(o.ID), blockers) >= left {
			return true
		}
	}
	return false
}

// swingOf is seat's creatures as they can attack on its own next turn:
// untapped and no longer summoning sick. Infect and defenders are left
// out: neither takes life.
func (st *state) swingOf(seat string) []*protocol.CardView {
	var out []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != seat || !isCreature(c) || hasKeyword(c, "defender") || hasKeyword(c, "infect") || combatPower(c) <= 0 {
			continue
		}
		cp := *c
		cp.Tapped, cp.SummoningSick, cp.AttackingTarget = false, false, ""
		out = append(out, &cp)
	}
	return out
}
