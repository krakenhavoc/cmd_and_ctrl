package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// cast_pick.go is #7322's Config.CastPickNeedsMana: a permanent whose
// enters row exiles an instant or sorcery card from an opponent's
// graveyard and lets the bot cast it this turn only (TargetPurpose.CastsPick:
// Dire Fleet Daredevil) is held while the best such spell would be
// stranded, payable on a turn the bot casts the permanent with its whole
// mana but not with what is left after it now.
//
// OTC 390018, turn 12: the bot cast Cazur first and Daredevil with its
// last two lands, exiled Blasphemous Act (three mana with six creatures
// out) and could not pay for it, so the Act stayed in exile and the
// Daredevil was a 2/1 first striker. Held, it comes down a turn later
// with the mana for the Act.
//
// A spell's cost is the graveyard card's CostOnBoard when the view stamps
// one (its own modifier on this board) and its printed cost otherwise;
// mana of any type pays for it (CR 609.4b), so the count of units left
// is the test. A spell the bot could not pay for even on a full turn
// keeps nothing back: the permanent is cast as the body it is.

// castPickDeclined is a held cast's price: below passing, as the other
// declined casts are.
const castPickDeclined = -1.0

// declaresCastsPick reports whether one of c's rows declares a target
// entry that casts its graveyard pick this turn.
func declaresCastsPick(c *protocol.CardView) bool {
	if c == nil {
		return false
	}
	for _, r := range c.AbilityRows {
		if r.Purpose == nil || r.Purpose.Targets == nil {
			continue
		}
		for _, e := range *r.Purpose.Targets {
			if e.CastsPick {
				return true
			}
		}
	}
	return false
}

// strandsCastPick reports whether casting `card` with move m now would
// strand the best spell its enters row could exile (see the file
// comment). False with the flag off, for a card that declares no such
// row, or when the model cannot price the cast.
func (p *Policy) strandsCastPick(st *state, card *protocol.CardView, m legal.Move, cp castParams) bool {
	if !p.cfg.CastPickNeedsMana || !declaresCastsPick(card) {
		return false
	}
	cost, ok := st.planCastCost(m, card, cp)
	if !ok {
		return false
	}
	mm := p.manaModel(st)
	units := st.manaAvailable(mm)
	left, ok := payMana(append([]manaUnit(nil), units...), cost, nil)
	if !ok {
		return false
	}
	// The mana a turn that casts nothing else would have: what is
	// untapped now and every source of the bot's that is tapped.
	full := len(units) + st.tappedManaUnits(mm)
	reach := full - cost.total()
	bestV, bestCost := 0.0, -1
	for i := range st.view.Seats {
		if st.view.Seats[i].ID == st.me {
			continue
		}
		for j := range st.view.Seats[i].Graveyard.Cards {
			c := &st.view.Seats[i].Graveyard.Cards[j]
			if !isType(c, "instant") && !isType(c, "sorcery") {
				continue
			}
			s := c.CostOnBoard
			if s == "" {
				s = c.ManaCost
			}
			if s == "" || strings.Contains(s, "X") {
				continue
			}
			n := parseManaCost(s, 0).total()
			if n > reach {
				continue
			}
			if v := st.cardValue(p.cfg, c); bestCost < 0 || v > bestV {
				bestV, bestCost = v, n
			}
		}
	}
	return bestCost >= 0 && bestCost > len(left)
}

// tappedManaUnits counts the mana the bot's tapped sources make once
// untapped: each tapped permanent it controls with a repeatable mana
// ability, read as manaAvailable reads an untapped one.
func (st *state) tappedManaUnits(mm manaModel) int {
	n := 0
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me || !c.Tapped {
			continue
		}
		if src, ok := manaSourceOf(c, mm); ok && src.input == 0 {
			n += len(src.units)
		}
	}
	return n
}
