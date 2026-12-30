package heuristic

import (
	"fmt"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// idle_enters.go is #6655's Config.ChargeIdleEnters: a permanent whose
// enters effect does nothing on this board, and would on a later one, is
// worth less cast now. idle_return.go is the same rule for a trigger that
// returns a card from the graveyard.
//
// Two kinds of card say so on the wire:
//
//   - Purpose.EntersDrawsWith: "when this enters, if you control a
//     creature with power 4 or greater, draw a card" (Garruk's Uprising,
//     judged-9ee8978a-780-s1). Without the creature nothing triggers (CR
//     603.4), and the card it would draw later is given up.
//   - {X} in a permanent's mana cost: its enters effect or its counters
//     count X, so at X=0 it does none of it. The Master of Keys at X=0
//     (judged-2eb709a2-589-s1) gives up the X that next turn's mana would
//     pay for, priced at SpellPerMana as X is anywhere else.
//
// The charge is that later effect discounted one turn (handTurnDiscount),
// and the value of the triggered row that was priced as live (one that
// cannot be the enters row, a dies or exert trigger, is not charged). It is a
// charge, not a refusal: with nothing better to do with the mana a body
// worth playing is still cast. A commander is not charged, nor a cast the
// bot cannot put off (from exile, or at a cost only offered now).
//
// Such a cast also waits behind a mana rock on offer
// (rockBeforeIdleEnters): the rock is as good now as later and makes mana
// from now on, and the other card gets better by waiting.

// idleEntersCost is what casting c now gives up when its enters effect
// does nothing yet, 0 for every other card.
func (p *Policy) idleEntersCost(st *state, c *protocol.CardView, cp castParams) float64 {
	if !p.cfg.ChargeIdleEnters || c == nil || c.Unimplemented || c.IsCommander || st.seat == nil ||
		cp.AlternativeCost != "" || (cp.FromZone != "" && cp.FromZone != "hand") ||
		isLand(c) || !(isCreature(c) || isPermanentSpell(c)) {
		return 0
	}
	var later float64
	switch {
	case c.Purpose != nil && c.Purpose.EntersDrawsWith != "":
		if st.controlsForDraw(c.Purpose.EntersDrawsWith) {
			return 0
		}
		later = st.w.Hand
	case (cp.XValue == 0 || p.castEdictXIdle(st, c, cp.XValue)) && strings.Contains(c.ManaCost, "{X}"):
		spare := len(st.nextTurnMana(p.manaModel(st), nil)) - manaValue(c.ManaCost, 0)
		later = p.cfg.SpellPerMana * float64(max(spare, 0))
	default:
		return 0
	}
	cost := handTurnDiscount * later
	// The first triggered row that may be the enters row. A row that
	// triggers on its own object dying or on an exert is skipped. With
	// Config.IdleEntersReadsEntersMark (#7711) an {X} permanent is charged
	// only for a row the view marks as its enters row (Enters, #7637), so
	// one whose trigger fires on something else is not; without it the
	// first other triggered row is charged. An EntersDrawsWith card always
	// has its enters row.
	onlyEnters := p.cfg.IdleEntersReadsEntersMark && (c.Purpose == nil || c.Purpose.EntersDrawsWith == "")
	for i := range c.AbilityRows {
		if r := &c.AbilityRows[i]; r.Kind != "triggered" || r.Dies || r.Exert != "" || (onlyEnters && !r.Enters) {
			continue
		}
		row := st.w.RowTriggered
		if isCreature(c) {
			row *= st.w.SickCreature // as resolvedValueFor priced it
		}
		return cost + row
	}
	return cost
}

// controlsForDraw reports whether the bot controls what an
// EntersDrawsWith condition names. A condition it does not know is taken
// as met.
func (st *state) controlsForDraw(with string) bool {
	for _, c := range st.bfCards() {
		if c.Controller != st.me {
			continue
		}
		switch with {
		case "creature_power_4":
			if isCreature(c) && c.Power >= 4 {
				return true
			}
		case "artifact":
			if isType(c, "artifact") {
				return true
			}
		default:
			return true
		}
	}
	return false
}

// rockBeforeIdleEnters replaces a decision that casts a permanent charged
// for an idle enters effect with the best mana rock on offer: the one
// that makes the most mana, then the dearer.
func (p *Policy) rockBeforeIdleEnters(st *state, moves []legal.Move, d aiseat.Decision) (aiseat.Decision, bool) {
	if !p.cfg.ChargeIdleEnters || !st.sorcerySpeed || d.Index < 0 || d.Index >= len(moves) ||
		moves[d.Index].Kind != legal.KindCast || len(st.generalVals) != len(moves) {
		return d, false
	}
	cp := decode[castParams](moves[d.Index].Params)
	if p.idleEntersCost(st, st.castSource(cp.InstanceID), cp) <= 0 {
		return d, false
	}
	best, bestAmt := -1, 0
	for i := range moves {
		if i == d.Index || (p.rampCastAmount(st, moves[i]) <= 0 && !p.isIdleRock(st, moves[i])) {
			continue
		}
		c := st.castSource(decode[castParams](moves[i].Params).InstanceID)
		amt := repeatableMana(c)
		if amt <= 0 || isCreature(c) {
			continue
		}
		if best < 0 || amt > bestAmt || (amt == bestAmt && st.generalVals[i] > st.generalVals[best]) {
			best, bestAmt = i, amt
		}
	}
	if best < 0 {
		return d, false
	}
	return aiseat.Decision{Index: best, Reason: fmt.Sprintf("a rock before %s, whose enters effect does nothing yet", moves[d.Index].Label)}, true
}
