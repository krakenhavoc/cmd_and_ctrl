package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// swing_before_sweep.go is Config.SwingBeforeSweep (#8117): the creatures
// the bot's own sweep is about to remove attack before it.
//
// A sweep the bot casts at sorcery speed does in its second main phase
// what it would have done in its first. A creature of the bot's that the
// sweep removes has nothing to lose by attacking first: a blocker that
// kills it only does what the sweep would, a blocker it trades with would
// have died to the sweep too, and there is no crack-back to stay home for
// once the board is gone. Of the 20 first-main-phase wipes in bot99's 24
// games, 14 removed an untapped creature of the bot's that could have
// attacked: Austere Command before Anya, Merciless Angel swung at a seat
// on 44 with no untapped creature (9900100 round 6), Toxic Deluge for 8
// before an 8/10 Aminatou (9900104 round 6).
//
// With the switch on, in the bot's first main phase with combat still to
// come, a sweep cast it picks waits for the second main phase (its land
// drop first, as sweep_after_kill.go's swingFirst does) when
//
//   - the sweep removes all of every creature of the bot's that can attack
//     this turn, and at least one of those has power: a creature that
//     lives through it wants the sweep first, to clear its blockers;
//   - those of them with an opponent to attack that no untapped creature
//     can block them at have 2 or more power between them
//     (doomedAttackOpen), so the damage is sure: without that, 9 suite
//     positions whose wipe is the label read the wait as a miss, and the
//     gain is a chump block's worth;
//   - the cast is no instant (cast in the first main phase it is a
//     sorcery-speed choice anyway, but an instant may be held for
//     another reason); and
//   - its mana cost is not reduced on this board (Blasphemous Act's {1}
//     less per creature is gone once combat kills some).
//
// The creatures it removes are remembered for the turn. In the
// declare-attackers step each attacks, before any other attack plan, at
// the seat where it is least likely to be blocked (an open seat first,
// the attack focus on a tie), with no attack tax. The sweep is priced
// again in the second main phase on the board combat leaves.

// sweepSwing is the creatures of the bot's that the sweep it put off to
// the second main phase removes, for the rest of that turn.
type sweepSwing struct {
	seat   string
	turn   int
	doomed map[string]bool
}

// swingBeforeSweep is the move that replaces sweep cast d in this window,
// and whether d is one to replace.
func (p *Policy) swingBeforeSweep(st *state, moves []legal.Move, d aiseat.Decision) (aiseat.Decision, bool) {
	if !p.cfg.SwingBeforeSweep || st.view == nil || !st.myTurn || !st.sorcerySpeed || st.step != "precombat_main" ||
		d.Index < 0 || d.Index >= len(moves) || moves[d.Index].Kind != legal.KindCast {
		return d, false
	}
	m := moves[d.Index]
	cp := decode[castParams](m.Params)
	card := st.castCard(cp)
	if card == nil || instantSpeed(card) {
		return d, false
	}
	var sweeps []protocol.SweepView
	for _, pv := range castPurposeViews(card, cp) {
		if pv.Sweep != nil {
			sweeps = append(sweeps, *pv.Sweep)
		}
	}
	if len(sweeps) == 0 {
		return d, false
	}
	if m.Cost != nil && m.Cost.Mana != "" && card.ManaCost != "" &&
		manaValue(m.Cost.Mana, cp.XValue) < manaValue(card.ManaCost, cp.XValue) {
		return d, false
	}
	sweeps, spares := st.countedSweeps(sweeps, cp.Targets)
	removes := func(c *protocol.CardView) bool {
		if spares[c.InstanceID] {
			return false
		}
		for j := range sweeps {
			if st.sweepShare(c, &sweeps[j], cp.XValue) >= 1 {
				return true
			}
		}
		return false
	}
	doomed := map[string]bool{}
	power := 0
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me || !isCreature(c) || c.Tapped || (c.SummoningSick && !hasKeyword(c, "haste")) ||
			hasKeyword(c, "defender") || hasRestriction(c, "cant_attack") {
			continue
		}
		if !removes(c) {
			return d, false
		}
		doomed[c.InstanceID] = true
		power += max(combatPower(c), 0)
	}
	if power <= 0 || !st.doomedAttackOpen(doomed) {
		return d, false
	}
	p.swing = &sweepSwing{seat: st.me, turn: st.turn, doomed: doomed}
	why := fmt.Sprintf("%s waits for the second main phase: the %d power it removes attacks first", card.Name, power)
	return p.landOrCombat(st, moves, d, why)
}

// sweepSwingSure is the least damage the swing is sure to deal: the
// creatures in doomed that have an opponent to attack that no untapped
// creature can block them at must add up to at least this much power.
// One point (judged-d3615cc7-559-s3's lone Pitiless Plunderer) is not
// worth handing the table a combat before the wipe.
const sweepSwingSure = 2

// doomedAttackOpen reports whether the creatures in doomed that have an
// opponent no untapped creature can block them at have sweepSwingSure
// power between them: damage the swing is sure to deal.
func (st *state) doomedAttackOpen(doomed map[string]bool) bool {
	sure := 0
	for id := range doomed {
		atk := st.bf[id]
		if atk == nil || combatPower(atk) <= 0 {
			continue
		}
		for _, o := range st.opps {
			if !o.Eliminated && !o.NoDamage && !o.CantLoseLife && st.seatOpenTo(o.ID, atk) {
				sure += combatPower(atk)
				break
			}
		}
	}
	return sure >= sweepSwingSure
}

// seatOpenTo reports whether no untapped creature of seat could block atk.
func (st *state) seatOpenTo(seat string, atk *protocol.CardView) bool {
	for _, b := range defenderBlockers(st, seat) {
		if couldBlock(st, seat, atk, b) {
			return false
		}
	}
	return true
}

// sweepSwingAttack declares one of the creatures swingBeforeSweep
// remembered this turn, at the seat where it is least likely to be
// blocked.
func (p *Policy) sweepSwingAttack(st *state, moves []legal.Move, focus string) (aiseat.Decision, bool) {
	sw := p.swing
	if !p.cfg.SwingBeforeSweep || sw == nil || sw.seat != st.me || sw.turn != st.turn {
		return aiseat.Decision{}, false
	}
	best, bestVal, open := -1, 0.0, false
	for i := range moves {
		if !plainAttack(moves[i]) || attackTaxValue(moves[i]) > 0 {
			continue
		}
		ap := decode[attackParams](moves[i].Params)
		atk, def := st.bf[ap.Attacker], st.evals[ap.Target]
		if atk == nil || !sw.doomed[atk.InstanceID] || def == nil || def.Eliminated || def.NoDamage || combatPower(atk) <= 0 {
			continue
		}
		blocked := !st.seatOpenTo(ap.Target, atk)
		v := float64(combatPower(atk))
		if blocked {
			v /= 4
		}
		if ap.Target == focus {
			v += 0.5
		}
		if v > bestVal {
			best, bestVal, open = i, v, !blocked
		}
	}
	if best < 0 {
		return aiseat.Decision{}, false
	}
	where := "a seat that can block it"
	if open {
		where = "an open seat"
	}
	return aiseat.Decision{Index: best, Reason: "attack: my own sweep removes it after combat, so it swings at " + where}, true
}
