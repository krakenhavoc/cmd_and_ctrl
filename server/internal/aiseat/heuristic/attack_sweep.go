package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_sweep.go is Config.AttackCountsOwnSweep (#7499): the creatures an
// attacker's own attack trigger kills at the seat it attacks.
//
// Scalding Salamander's "whenever this creature attacks, you may have it
// deal 1 damage to each creature without flying defending player controls"
// resolves before blocks. judged-eb7fca4d-1025-s3: the bot sent it at a
// seat with a 3/2 its trigger does not kill, over one whose only creatures
// were a 1/1 and a 2/1. The price read each seat's blockers as they stood.
//
// The catalog declares such a row as Fires self_attacks with a Sweep of
// the defending player's creatures (Sweep.DefendingPlayer, SparesKeyword).
// With the switch on, attackValue and the wide swing (attack_wide.go) take
// the creatures the sweeps of the attackers at that seat kill out of its
// blockers, and add what each one the new attackers kill is worth, as a
// blocker that dies is priced. Two sweeps' damage adds up. A sweep whose
// amount or spared set the row does not declare is not counted.

// sweepNote opens what attackValue adds to its reason for a sweep.
const sweepNote = " (its trigger kills "

// withoutSweepNote is attackValue's reason as attackValueOf gave it, for a
// reader that matches it whole: without the sweep's note, or the pump's
// (attack_own_pump.go).
func withoutSweepNote(reason string) string {
	base, _, _ := strings.Cut(reason, sweepNote)
	base, _, _ = strings.Cut(base, ownPumpNote)
	return base
}

// ownSweepKills lists the creatures seat controls that the declared attack
// sweeps of attackers, attacking it, kill. Nil with the switch off and once
// the attack is no longer to come: the board then shows it.
func (p *Policy) ownSweepKills(st *state, seat string, attackers []*protocol.CardView) []*protocol.CardView {
	if !p.cfg.AttackCountsOwnSweep || st.view == nil || !st.myTurn || !st.attackToCome() {
		return nil
	}
	type sweep struct {
		src *protocol.CardView
		s   *protocol.SweepView
		n   int
	}
	var sweeps []sweep
	for _, a := range attackers {
		// A token put onto the battlefield attacking never attacked.
		if a.Controller != st.me || a.Unimplemented || strings.HasPrefix(a.InstanceID, "attack-token:") {
			continue
		}
		for i := range a.AbilityRows {
			r := &a.AbilityRows[i]
			if r.Kind != "triggered" || r.Purpose == nil || r.Purpose.Fires != "self_attacks" || r.Purpose.Sweep == nil {
				continue
			}
			s := r.Purpose.Sweep
			if !s.DefendingPlayer || s.AmountIsX || s.AmountCounted != "" || s.Amount <= 0 || (s.How != "damage" && s.How != "minus") {
				continue
			}
			n := s.Amount
			if s.How == "damage" {
				n = ampDamage(n, a.Colors, damageOnlyAmps(st.ampsOf(st.me)))
			}
			sweeps = append(sweeps, sweep{a, s, n})
		}
	}
	if len(sweeps) == 0 {
		return nil
	}
	var out []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != seat || !isCreature(c) {
			continue
		}
		left, dead := effectiveToughness(c), false
		for _, w := range sweeps {
			if !sweepClassHolds(c, w.s.Matches) || (w.s.SparesKeyword != "" && hasKeyword(c, w.s.SparesKeyword)) {
				continue
			}
			switch w.s.How {
			case "minus":
				left -= w.n
				dead = dead || left <= 0
			case "damage":
				if protectedFrom(c, w.src) || hasKeyword(c, "indestructible") {
					continue
				}
				left -= w.n
				dead = dead || left <= 0 || hasKeyword(w.src, "deathtouch")
			}
		}
		if dead {
			out = append(out, c)
		}
	}
	return out
}

// ownSweep is what the attack sweeps of declared and added, all attacking
// seat, do there: the seat's untapped creatures left to block, and what the
// creatures only added's sweeps kill are worth.
func (p *Policy) ownSweep(st *state, seat string, declared, added []*protocol.CardView) (blockers []*protocol.CardView, value float64) {
	blockers = defenderBlockers(st, seat)
	all := append(append(make([]*protocol.CardView, 0, len(declared)+len(added)), declared...), added...)
	killed := p.ownSweepKills(st, seat, all)
	if len(killed) == 0 {
		return blockers, 0
	}
	before := p.ownSweepKills(st, seat, declared)
	for _, c := range killed {
		if !containsCard(before, c) {
			value += p.defenderBlockerLoss(st, c)
		}
	}
	left := blockers[:0]
	for _, b := range blockers {
		if !containsCard(killed, b) {
			left = append(left, b)
		}
	}
	return left, value
}

// attackingSeat lists the bot's creatures already attacking seat.
func (st *state) attackingSeat(seat string) []*protocol.CardView {
	var out []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		if c := &st.view.Battlefield.Cards[i]; c.Controller == st.me && c.AttackingTarget == seat {
			out = append(out, c)
		}
	}
	return out
}
