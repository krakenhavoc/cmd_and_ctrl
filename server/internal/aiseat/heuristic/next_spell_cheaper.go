package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// next_spell_cheaper.go — #7896: an activated row that makes the bot's
// next spell this turn cheaper.
//
// Kaza, Roil Chaser's "{T}: The next instant or sorcery spell you cast
// this turn costs {X} less to cast, where X is the number of Wizards you
// control" declared only that it answers (value). The move list offers
// only the spells the open mana pays for now, so a spell the reduction
// would make castable was never offered, and nothing saw the activation
// as the step that unlocks it: in judged-53bb5a74-495-s2 two Mountains
// were open beside Kaza and Embrace the Unknown ({2}{R}), and the bot
// equipped Winged Boots and passed. #6903 and #7614 taught the turn plan
// a static reduction (plan_cost_cuts.go); a one-shot activated one was
// still invisible.
//
// The row now declares what it takes off (Purpose.NextSpellReduces, per
// "Wizard", instant or sorcery only), and under
// Config.PriceNextSpellReductions it is priced as #6665's
// next_spell_life.go prices a next spell paid in life: by the best card
// in the bot's hand it lets the bot cast in this window and could not
// otherwise, at nextSpellCheaperShare of what that card is worth. The
// reduction comes off generic mana only (CR 118.7a, 601.2f), and the
// card must be payable with the mana open after the activation. With no
// such card the row buys nothing and is below passing, so Kaza is not
// tapped for nothing.

// nextSpellCheaperShare is the share of the unlocked card's worth the
// activation is. The whole card: without the activation it is not cast
// this turn at all, and what the tap gives up (Kaza's attack) is charged
// as every tapped creature's is.
const nextSpellCheaperShare = 1.0

// nextSpellCheaperValue prices activation m of row, and whether row
// declares a next spell made cheaper under this Config.
func (p *Policy) nextSpellCheaperValue(st *state, m legal.Move, row *protocol.ActivatedAbilityView) (float64, bool) {
	if !p.cfg.PriceNextSpellReductions || row == nil || row.Purpose == nil {
		return 0, false
	}
	pp := row.Purpose
	if pp.NextSpellReduces == 0 && pp.NextSpellReducesPer == "" {
		return 0, false
	}
	off := pp.NextSpellReduces + st.myPermanentsOfSubtype(pp.NextSpellReducesPer)
	if off <= 0 {
		return idleNextSpellLife, true
	}
	mm := manaModel{filterLands: p.cfg.PlanFilterLands, triggerMana: p.cfg.PlanTriggerMana}
	units := st.manaAvailable(mm)
	if spent := st.manaSpentBy(m); spent > 0 {
		// The activation's own mana: Kaza costs none.
		return idleNextSpellLife, true
	}
	best, found := 0.0, false
	for _, c := range st.seatHand() {
		if isLand(&c) || c.ManaCost == "" || c.Unimplemented {
			continue
		}
		instant := isType(&c, "instant")
		if pp.NextSpellReducesInstantSorcery && !instant && !isType(&c, "sorcery") {
			continue
		}
		if !st.sorcerySpeed && !instant && !hasKeyword(&c, "flash") {
			continue
		}
		cost := parseManaCost(c.ManaCost, 0)
		if canPay(units, cost) {
			// Castable already: the row saves mana, not a card.
			continue
		}
		cost.generic = max(cost.generic-off, 0)
		if !canPay(units, cost) {
			continue
		}
		worth := p.resolvedValue(st, &c)
		if w := p.cfg.SpellPerMana * float64(manaValue(c.ManaCost, 0)); !isPermanentSpell(&c) && w > worth {
			worth = w
		}
		if v := nextSpellCheaperShare * worth; !found || v > best {
			best, found = v, true
		}
	}
	if !found || best <= 0 {
		return idleNextSpellLife, true
	}
	return best, true
}

// myPermanentsOfSubtype is how many permanents the bot controls whose
// type line names subtype sub. Zero for "".
func (st *state) myPermanentsOfSubtype(sub string) int {
	if sub == "" {
		return 0
	}
	n, low := 0, strings.ToLower(sub)
	for _, c := range st.bfCards() {
		if c.Controller == st.me && hasSubtypeWord(c, low) {
			n++
		}
	}
	return n
}
