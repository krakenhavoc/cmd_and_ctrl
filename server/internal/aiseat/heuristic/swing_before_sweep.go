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
// A creature of the bot's that its sorcery-speed sweep removes has nothing
// to lose by attacking first: a blocker that kills it only does what the
// sweep would, and there is no crack-back to stay home for once the board
// is gone. The second main phase still comes before any opponent attacks,
// so the sweep is as good against the board it was for.
//
// In the bot's first main phase a sweep it picks waits for the second
// (its land drop first, as sweep_after_kill.go does) when
//
//   - the sweep removes all of every creature of the bot's that can attack
//     this turn: one that lives through it wants its blockers swept first;
//   - those creatures are sure of sweepSwingSure damage (sureSwing);
//   - it is no instant, which may be held for another reason; and
//   - its mana cost is not reduced on this board (Blasphemous Act's {1}
//     less per creature is gone once combat kills some).
//
// A creature with a {T} ability stays home and is not counted, because its
// mana may be what pays for the sweep.
//
// Attacking and then not sweeping would be worse than sweeping first, so
// until the sweep is cast keepSweepAfterSwing makes no move that spends
// mana during combat, and in the second main phase casts the sweep over
// any other pick that may spend mana, or a pass. A sweep that combat left
// worth less than PassThreshold is kept.

// sweepSwingSure is the least sure damage worth attacking for before the
// sweep. One or two points are not worth showing the opponents the line,
// with a combat to act in before the sweep. The number is a judgement from
// few positions: with 2, three labelled wipes (judged-8e410fd4-1052-s1,
// judged-f946faf5-1108-s1, plan-sweep-f1022c92-2018-s0) waited for 2
// damage each.
const sweepSwingSure = 3

// sweepSwing is the sweep the bot put off to this turn's second main phase
// and the creatures of its own that attack before it.
type sweepSwing struct {
	seat   string
	turn   int
	card   string
	name   string
	doomed map[string]bool
}

// liveSweepSwing is the sweep put off this turn, nil when there is none.
func (p *Policy) liveSweepSwing(st *state) *sweepSwing {
	sw := p.swing
	if !p.cfg.SwingBeforeSweep || sw == nil || sw.seat != st.me || sw.turn != st.turn {
		return nil
	}
	return sw
}

// swingBeforeSweep is the move that replaces sweep cast d in this window,
// and whether d is one to replace. Every first-main-phase decision
// answers the question again, so a sweep that is no longer the pick after
// the land drop is not waited for.
func (p *Policy) swingBeforeSweep(st *state, moves []legal.Move, d aiseat.Decision) (aiseat.Decision, bool) {
	if !p.cfg.SwingBeforeSweep || st.view == nil || !st.myTurn || st.step != "precombat_main" {
		return d, false
	}
	p.swing = nil
	if !st.sorcerySpeed || d.Index < 0 || d.Index >= len(moves) || moves[d.Index].Kind != legal.KindCast ||
		len(st.generalVals) != len(moves) || st.generalVals[d.Index] <= p.cfg.PassThreshold {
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
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me || !isCreature(c) || c.Tapped || (c.SummoningSick && !hasKeyword(c, "haste")) ||
			hasKeyword(c, "defender") || hasRestriction(c, "cant_attack") {
			continue
		}
		if !removes(c) {
			return d, false
		}
		if !hasTapAbility(c) {
			doomed[c.InstanceID] = true
		}
	}
	sure := st.sureSwing(doomed)
	if sure < sweepSwingSure {
		return d, false
	}
	d2, ok := p.landOrCombat(st, moves, d, fmt.Sprintf(
		"%s waits for the second main phase: the creatures it removes attack first for %d sure damage", card.Name, sure))
	if ok {
		p.swing = &sweepSwing{seat: st.me, turn: st.turn, card: cp.InstanceID, name: card.Name, doomed: doomed}
	}
	return d2, ok
}

// sureSwing is the damage the creatures in doomed are sure to deal: the
// power of each that has an opponent to attack, for no attack tax, with no
// untapped creature that can block it.
func (st *state) sureSwing(doomed map[string]bool) int {
	sure := 0
	for id := range doomed {
		atk := st.bf[id]
		if atk == nil || combatPower(atk) <= 0 {
			continue
		}
		for _, o := range st.opps {
			if o.Eliminated || o.NoDamage || o.CantLoseLife || !st.seatOpenTo(o.ID, atk) {
				continue
			}
			if tax, known := st.seatAttackTax(o.ID); !known || tax > 0 {
				continue
			}
			sure += combatPower(atk)
			break
		}
	}
	return sure
}

// keepSweepAfterSwing is the move that replaces d while a sweep is put
// off: a pass for a move that spends mana during the bot's combat, and the
// sweep itself in the second main phase for a pass or a move that spends
// mana. A free move (a land, a loyalty ability) goes first, and the next
// window asks again.
func (p *Policy) keepSweepAfterSwing(st *state, moves []legal.Move, d aiseat.Decision) (aiseat.Decision, bool) {
	sw := p.liveSweepSwing(st)
	if sw == nil || !st.myTurn || d.Index < 0 || d.Index >= len(moves) || st.step == "precombat_main" {
		return d, false
	}
	m := moves[d.Index]
	if m.Kind != legal.KindPass && st.sureFree(m) {
		return d, false
	}
	if !st.sorcerySpeed || st.step != "postcombat_main" {
		if m.Kind == legal.KindPass || st.step == "end" || st.step == "cleanup" {
			return d, false
		}
		for i := range moves {
			if moves[i].Kind == legal.KindPass {
				return aiseat.Decision{Index: i, Reason: sw.name + " is cast after combat: its mana is kept"}, true
			}
		}
		return d, false
	}
	isSweep := func(i int) bool {
		return moves[i].Kind == legal.KindCast && decode[castParams](moves[i].Params).InstanceID == sw.card
	}
	if isSweep(d.Index) {
		p.swing = nil
		return d, false
	}
	if len(st.generalVals) != len(moves) {
		return d, false
	}
	best, bestVal := -1, p.cfg.PassThreshold
	for i := range moves {
		if isSweep(i) && st.generalVals[i] > bestVal {
			best, bestVal = i, st.generalVals[i]
		}
	}
	if best < 0 {
		return d, false
	}
	p.swing = nil
	return aiseat.Decision{Index: best, Reason: fmt.Sprintf("%s was put off for the attack (+%.2f)", sw.name, bestVal)}, true
}

// sureFree reports whether m surely leaves the mana for the sweep: a land,
// a choice, or an ability with no mana cost of a permanent. A cast, a mana
// ability and an ability whose cost is not on a battlefield row (an encore
// from the graveyard) are not.
func (st *state) sureFree(m legal.Move) bool {
	switch m.Kind {
	case legal.KindCast, legal.KindMana:
		return false
	case legal.KindActivate:
		if st.bf[decode[activateParams](m.Params).SourceCardID] == nil {
			return false
		}
	}
	return st.manaSpentBy(m) <= 0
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
// blocked: an open seat first, the attack focus on a tie. It reports false
// when none is left to send. A creature whose own death drains count the
// sweep's deaths (Syr Konrad) attacks only an open seat.
func (p *Policy) sweepSwingAttack(st *state, moves []legal.Move, focus string) (aiseat.Decision, bool) {
	sw := p.liveSweepSwing(st)
	if sw == nil {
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
		if blocked && len(deathDrainRows(atk)) > 0 {
			// Syr Konrad must live to see the sweep's deaths.
			continue
		}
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
