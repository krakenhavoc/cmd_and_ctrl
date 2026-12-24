package heuristic

import (
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// cast_pick.go is #7322's Config.CastPickNeedsMana: a permanent whose
// triggered row lets the bot cast an opponent's graveyard card this turn,
// paying for it (TargetPurpose.CastsThisTurn, #6699: Dire Fleet Daredevil,
// the one card that declares it), is held while the best such spell would
// be stranded: payable on a turn the bot casts the permanent with its whole
// mana but not with what is left after it now.
//
// OTC 390018, turn 12: the bot cast Cazur first and Daredevil with its
// last two lands, so the spell it exiled could not be paid for and stayed
// in exile, and the Daredevil was a 2/1 first striker.
//
// This prices the cast alone. Which card the trigger then picks is
// returned_card.go's (#6699), and "best" here is its price
// (castFromGraveyardValue), so a spell that pick would give nothing for (a
// counterspell, a wipe that costs the bot more than it takes) holds
// nothing back. Neither price is added to the other.
//
// A spell's cost is its printed one, as returned_card.go reads it: the
// view does not say what a graveyard card's own modifier makes it cost, so
// Blasphemous Act is {8}{R} here whatever the board. Mana of any type pays
// for it, as the Daredevil prints (CR 609.4b), so the count of units it may
// spend is the test, untapped Treasures included. A spell the bot could not
// pay for even on a full turn keeps nothing back: the permanent is cast as
// the body it is.

// castPickDeclined is a held cast's price: below passing, as the other
// declined casts are.
const castPickDeclined = -1.0

// castsPickThisTurn reports whether one of c's triggered rows declares a
// target entry whose graveyard pick the bot may cast this turn.
func castsPickThisTurn(c *protocol.CardView) bool {
	if c == nil {
		return false
	}
	for _, r := range c.AbilityRows {
		if r.Kind != "triggered" || r.Purpose == nil || r.Purpose.Targets == nil {
			continue
		}
		for _, e := range *r.Purpose.Targets {
			if e.CastsThisTurn {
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
	if !p.cfg.CastPickNeedsMana || !castsPickThisTurn(card) {
		return false
	}
	cost, ok := st.planCastCost(m, card, cp)
	if !ok {
		return false
	}
	mm := p.manaModel(st)
	units := append(st.manaAvailable(mm), st.oneShotUnits()...)
	left, ok := payMana(slices.Clone(units), cost, nil)
	if !ok {
		return false
	}
	// The mana a turn that casts nothing else would have: what is
	// untapped now and every source of the bot's that is tapped.
	full := len(units) + st.tappedManaUnits(mm)
	reach := full - cost.total()
	var best *protocol.CardView
	bestV := 0.0
	for i := range st.view.Seats {
		if st.view.Seats[i].ID == st.me {
			continue
		}
		for j := range st.view.Seats[i].Graveyard.Cards {
			c := &st.view.Seats[i].Graveyard.Cards[j]
			if !isType(c, "instant") && !isType(c, "sorcery") {
				continue
			}
			if c.ManaCost == "" || strings.Contains(c.ManaCost, "X") || manaValue(c.ManaCost, 0) > reach {
				continue
			}
			if v := p.castFromGraveyardValue(st, c); v > bestV {
				best, bestV = c, v
			}
		}
	}
	if best == nil {
		return false
	}
	spell := manaCost{generic: manaValue(best.ManaCost, 0), admits: st.castAdmits(best, "exile", 0, 0)}
	_, payable := payMana(left, spell, nil)
	return !payable
}

// oneShotUnits is the mana the bot's untapped Treasures and their like make
// now: the largest row of each permanent whose mana costs the permanent
// itself, which manaAvailable leaves out as not repeatable.
func (st *state) oneShotUnits() []manaUnit {
	var out []manaUnit
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me || c.Tapped || (isCreature(c) && c.ActivationSick()) || repeatableMana(c) > 0 {
			continue
		}
		var best []manaUnit
		for j := range c.ManaAbilities {
			ab := &c.ManaAbilities[j]
			if (!ab.SacrificeCost && !ab.ExileSelf) || ab.AddsNoMana || ab.ConditionUnmet || ab.CantActivate != "" ||
				len(ab.Restrictions) > 0 || manaValue(ab.ManaCost, 0) > 0 {
				continue
			}
			if u := abilityUnits(ab); len(u) > len(best) {
				best = u
			}
		}
		out = append(out, best...)
	}
	return out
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
