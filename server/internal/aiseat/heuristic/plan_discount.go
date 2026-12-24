package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// plan_discount.go is what the turn plan knows about a cast that is worth
// more the earlier it goes (#6659, ADR 0136's amendment of 2026-12-23).
//
// Config.PlanCastDiscounts reads a declared cast_discount: a permanent
// under which the bot's later spells cost less. Each cast was charged what
// its own move charges now, so the plan never saw that Goreclaw, Terror of
// Qal Sisma, with six mana, leaves two that pay for Polukranos, World Eater
// at {G}{G}; it cast Rampaging Baloths alone. With the switch on
//
//   - a candidate that makes another candidate cheaper goes first in §4's
//     order with the mana sources, and the members after it are charged
//     less (planWalk);
//   - the two-turn comparison (rocknow.go) also weighs such a permanent
//     against the turn's line, next turn's casts charged less when it was
//     cast this turn.
//
// A discount already on the battlefield is in the move's own cost, so it
// is never counted twice.
//
// Config.PlanLandfallTwoTurns gives the same comparison to a permanent
// with a landfall payoff while the bot still has a land to play this turn.
// Its price counts that land's trigger (landfallCastValue), so cast next
// turn it is worth that much less. Tatyova, Benthic Druid at +9.45 lost to
// Wurmcoil Engine at +9.51 as if both could wait equally well, and the
// turn's land drew nothing.

// discountOn is the generic mana a cast of c costs less with source on the
// battlefield (CR 601.2f), by what source declares. Zero for a land, which
// is never cast, and for source itself.
func discountOn(source, c *protocol.CardView) int {
	if source == nil || c == nil || source.Purpose == nil || source.Purpose.CastDiscount == nil ||
		source.InstanceID == c.InstanceID || isLand(c) || !isPermanentSpell(source) {
		return 0
	}
	d := source.Purpose.CastDiscount
	if c.Power < d.MinPower {
		return 0
	}
	if d.Colors != "" && !hasAnyColor(c, d.Colors) {
		return 0
	}
	if d.Types != "" && !hasAnyTypeWord(c, d.Types) {
		return 0
	}
	return d.Amount
}

func hasAnyColor(c *protocol.CardView, letters string) bool {
	for _, col := range c.Colors {
		if col != "" && strings.Contains(letters, col) {
			return true
		}
	}
	return false
}

func hasAnyTypeWord(c *protocol.CardView, words string) bool {
	line := strings.Fields(strings.ToLower(c.TypeLine))
	for _, w := range strings.Fields(words) {
		for _, t := range line {
			if t == w {
				return true
			}
		}
	}
	return false
}

// less is c with n less generic mana. A discount never takes a coloured
// symbol off, nor the generic part below zero (CR 601.2f, 118.7a).
func (c manaCost) less(n int) manaCost {
	c.generic -= min(max(0, n), c.generic)
	return c
}

// noteDiscounts fills cheapens for each of cands that makes another of
// them cost less, by instance ID.
func (p *Policy) noteDiscounts(cands []*planCandidate) {
	if !p.cfg.PlanCastDiscounts {
		return
	}
	for _, c := range cands {
		if c.card.Purpose == nil || c.card.Purpose.CastDiscount == nil {
			continue
		}
		c.cheapens = nil
		for _, o := range cands {
			if n := min(discountOn(c.card, o.card), o.cost.generic); n > 0 {
				if c.cheapens == nil {
					c.cheapens = map[string]int{}
				}
				c.cheapens[o.card.InstanceID] = n
			}
		}
	}
}

// chargedAfter is c with what the members before it (seq, in cands) take
// off its cost. c itself when they take nothing.
func chargedAfter(cands []*planCandidate, seq []int, c *planCandidate) *planCandidate {
	n := 0
	for _, i := range seq {
		if by := cands[i].cheapens; by != nil {
			n += by[c.card.InstanceID]
		}
	}
	if n == 0 {
		return c
	}
	out := *c
	out.cost = c.cost.less(n)
	return &out
}

// mostSaved is the most the members in mask could take off each other's
// costs, whatever the order: the bound on a set's cost before its walk.
func mostSaved(cands []*planCandidate, mask uint) int {
	n := 0
	for i, c := range cands {
		if mask&(1<<i) == 0 || len(c.cheapens) == 0 {
			continue
		}
		for j, o := range cands {
			if mask&(1<<j) != 0 {
				n += c.cheapens[o.card.InstanceID]
			}
		}
	}
	return n
}

// discountedBy charges each of pool what it costs once the casts in now
// have resolved: next turn's spells, under a permanent cast this turn.
func (p *Policy) discountedBy(now, pool []*planCandidate) {
	if !p.cfg.PlanCastDiscounts {
		return
	}
	for _, c := range pool {
		n := 0
		for _, d := range now {
			n += discountOn(d.card, c.card)
		}
		c.cost = c.cost.less(n)
	}
}

// twoTurnSetup reports whether c is a cast the two-turn comparison weighs
// though it makes no mana: one that makes a card the bot holds cheaper, or
// that sees this turn's land.
func (p *Policy) twoTurnSetup(st *state, c *planCandidate) bool {
	if st.seat == nil || !isPermanentSpell(c.card) {
		return false
	}
	if p.cfg.PlanCastDiscounts && c.card.Purpose != nil && c.card.Purpose.CastDiscount != nil {
		for i := range st.seat.Hand.Cards {
			o := &st.seat.Hand.Cards[i]
			if min(discountOn(c.card, o), parseManaCost(o.ManaCost, 0).generic) > 0 {
				return true
			}
		}
		for i := range st.seat.Command.Cards {
			o := &st.seat.Command.Cards[i]
			if min(discountOn(c.card, o), parseManaCost(o.ManaCost, 0).generic+2*st.seat.CommanderCasts[o.InstanceID]) > 0 {
				return true
			}
		}
	}
	return p.landfallThisTurn(st, c.card) > 0
}

// landfallThisTurn is the part of c's price that is this turn's land drop
// triggering it, lost if c is cast on a later turn. Zero with
// PlanLandfallTwoTurns off.
func (p *Policy) landfallThisTurn(st *state, c *protocol.CardView) float64 {
	if !p.cfg.PlanLandfallTwoTurns {
		return 0
	}
	return p.landfallCastGain(st, c) * float64(st.landsThisTurn(c))
}

// lineCanWait reports whether every member of the turn's line (lineMask)
// that the order in mask leaves for next turn keeps its price a turn: a
// permanent that removes nothing. A removal spell is priced by the threat
// it answers now, as a sweep is by the board now (lineHoldsSweep), so no
// discount puts it off: in `judged-c3ad5edc-1189-s2` Bite Down on the
// Adeline whose next swing kills the bot goes before Goreclaw.
func lineCanWait(cands []*planCandidate, lineMask, mask uint) bool {
	for i, c := range cands {
		if (lineMask&^mask)&(1<<i) == 0 {
			continue
		}
		if !isPermanentSpell(c.card) || len(decode[castParams](c.move.Params).Targets) > 0 ||
			(c.card.Purpose != nil && c.card.Purpose.EntersRemovesCreature > 0) {
			return false
		}
	}
	return true
}
