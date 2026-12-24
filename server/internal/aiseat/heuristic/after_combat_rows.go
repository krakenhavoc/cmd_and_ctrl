package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// after_combat_rows.go is #7620's Config.LifeLossDrawsAfterCombat: a
// loyalty ability that draws "a card for each opponent who lost life this
// turn" (a declared DrawsCounted) is priced by the opponents who have, and
// its planeswalker waits for the second main phase when the bot's attack
// will add to them.
//
// Undeclared, the row kept the flat ActivateBase before and after combat
// alike, and a planeswalker's one activation a turn went before combat to
// whichever ability priced highest there. In judged-f169e2ec-642-s2 the bot
// had an attack open at two opponents who had lost no life yet and spent
// Kaito's activation first.
//
// With the switch on:
//
//   - the row is worth ActivateBase and the cards it draws now (drawsValue),
//     an opponent counted when the log shows it losing life, or taking
//     damage, this turn;
//   - in the bot's precombat main with the stack empty, the opponents an
//     open attacker reaches are added: each attacker that can attack and
//     that an opponent's untapped creatures can't block hits one opponent
//     (a maximum matching, one attacker to a seat);
//   - every loyalty ability of that planeswalker priced below what the
//     row is worth after that attack waits. The abilities are all on offer
//     again in the second main phase, where the choice is made afresh on
//     what the attack really did, so waiting gives up nothing but an
//     ability that would help the attack, whose price carries that.

// drawsOpponentsLostLife is the row's declared count (DrawsCounted).
const drawsOpponentsLostLife = "opponents_lost_life"

// lifeLossDrawRow reports whether row draws for the opponents who lost
// life this turn.
func (p *Policy) lifeLossDrawRow(row *protocol.ActivatedAbilityView) bool {
	return p.cfg.LifeLossDrawsAfterCombat && row != nil && row.Purpose != nil && row.Purpose.DrawsCounted == drawsOpponentsLostLife
}

// lostLifeThisTurn is the opponents still in the game the log shows losing
// life or taking damage this turn. The log is the view's recent tail, so a
// loss that has left it is not counted.
func (st *state) lostLifeThisTurn() map[string]bool {
	out := map[string]bool{}
	turn := st.view.Turn.Seq
	hit := map[int]bool{}
	for i := len(st.view.Log) - 1; i >= 0; i-- {
		e := &st.view.Log[i]
		if e.Turn != 0 && e.Turn < turn {
			break
		}
		switch {
		case e.Turn != turn:
		case e.Kind == protocol.LogLife && e.Amount < 0:
			hit[e.Seat] = true
		case e.Kind == protocol.LogDamage && e.TargetSeat != nil && e.Amount > 0:
			hit[*e.TargetSeat] = true
		}
	}
	for i := range st.view.Seats {
		s := &st.view.Seats[i]
		if hit[s.Seat] && slices.ContainsFunc(st.opps, func(o *SeatEval) bool { return o.ID == s.ID }) {
			out[s.ID] = true
		}
	}
	return out
}

// openHits is how many opponents not in already the bot's attack this turn
// can reach unblocked, one attacker to a seat.
func (st *state) openHits(already map[string]bool) int {
	var defs []*SeatEval
	for _, o := range st.opps {
		if !already[o.ID] && !o.Eliminated && !o.NoDamage && !o.CantLoseLife {
			defs = append(defs, o)
		}
	}
	var open [][]int
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me || !isCreature(c) || c.Tapped || combatPower(c) <= 0 ||
			(c.SummoningSick && !hasKeyword(c, "haste")) ||
			hasKeyword(c, "defender") || hasKeyword(c, "infect") || hasRestriction(c, "cant_attack") {
			continue
		}
		seats := make([]int, len(defs))
		for j, o := range defs {
			if !slices.ContainsFunc(defenderBlockers(st, o.ID), func(b *protocol.CardView) bool { return couldBlock(st, o.ID, c, b) }) {
				seats[j] = 1
			}
		}
		open = append(open, seats)
	}
	if len(open) == 0 || len(defs) == 0 {
		return 0
	}
	return maxWeightMatching(open, len(defs))
}

// lifeLossDraws is the cards a life-loss draw row draws: now, or once this
// turn's attack is over while st.pricedAfterCombat is set.
func (st *state) lifeLossDraws() float64 {
	lost := st.lostLifeThisTurn()
	n := len(lost)
	if st.pricedAfterCombat {
		n += st.openHits(lost)
	}
	return float64(n)
}

// waitsForCombat reports whether m, priced v, is a loyalty ability of a
// planeswalker with a life-loss draw that will be worth more after this
// turn's attack than m is now.
func (p *Policy) waitsForCombat(st *state, moves []legal.Move, m legal.Move, v float64) bool {
	if !p.cfg.LifeLossDrawsAfterCombat || !st.sorcerySpeed || st.step != "precombat_main" || !st.loyaltyNoMana(m) {
		return false
	}
	second := false
	for _, u := range st.view.Turn.Upcoming {
		second = second || u.Step == "postcombat_main"
	}
	if !second {
		return false
	}
	src := st.bf[decode[activateParams](m.Params).SourceCardID]
	for _, o := range moves {
		if o.Kind != legal.KindActivate {
			continue
		}
		ap := decode[activateParams](o.Params)
		if ap.SourceCardID != src.InstanceID || !p.lifeLossDrawRow(rowAt(src, ap.AbilityIndex)) {
			continue
		}
		if st.openHits(st.lostLifeThisTurn()) == 0 {
			return false
		}
		st.pricedAfterCombat = true
		later, _ := p.valueOf(st, o)
		st.pricedAfterCombat = false
		return later > v && later > p.cfg.PassThreshold
	}
	return false
}
