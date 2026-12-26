package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// equip_cheaper_row.go — #8418: an Equipment with two equip rows pays
// the cheaper one.
//
// Puresteel Paladin with metalcraft grants every Equipment the bot
// controls "Equip {0}", beside the card's own Equip {7} (Kaldra
// Compleat), {5} (Batterskull) or {1} (Skullclamp). The enumerator
// offers both rows onto each host, and both attach the same Equipment
// to the same creature (CR 702.6a): the move does the same thing
// whichever row pays for it. The heuristic prices an equip by what the
// host gains, so the two tie, and the tie goes to the row offered
// first, the card's own. In data104's seed 10410500, round 14, that
// spent {7}, {5}, {2} and {1} on four equips Puresteel made free.
//
// The rule: an equip is priced as an idle equip (idleEquipMove) while
// another offered equip of the same Equipment onto the same host costs
// strictly less mana, and its cost is mana alone. The cheaper move is
// on offer, so the enumerator has found it payable; the costly one
// only spends what the cheaper keeps. Its other costs stay out: a row
// that also taps or sacrifices something isn't the same payment, and
// the rule leaves it to the move's own price.

// costlierEquipRow reports whether cp is an equip with a cheaper twin
// among the window's moves: same source, same host, a strictly lower
// charged mana cost, and nothing but mana to pay.
func (p *Policy) costlierEquipRow(st *state, cp activateParams) bool {
	if !p.cfg.EquipTakesCheaperRow || len(cp.Targets) != 1 {
		return false
	}
	src := st.bf[cp.SourceCardID]
	row := rowAt(src, cp.AbilityIndex)
	if row == nil || !row.Equip || !equipRowCostsOnlyMana(row) {
		return false
	}
	cost := chargedEquipCost(row)
	for _, m := range st.landChoices {
		if m.Kind != legal.KindActivate {
			continue
		}
		o := decode[activateParams](m.Params)
		if o.SourceCardID != cp.SourceCardID || o.AbilityIndex == cp.AbilityIndex ||
			len(o.Targets) != 1 || o.Targets[0].ID != cp.Targets[0].ID || o.XValue != 0 {
			continue
		}
		orow := rowAt(src, o.AbilityIndex)
		if orow == nil || !orow.Equip || !equipRowCostsOnlyMana(orow) {
			continue
		}
		if chargedEquipCost(orow) < cost {
			return true
		}
	}
	return false
}

// equipRowCostsOnlyMana reports whether an equip row's cost is mana and
// nothing else: no tap, energy, crew or other component.
func equipRowCostsOnlyMana(r *protocol.ActivatedAbilityView) bool {
	return rowCostsOnlyManaAndTaps(r) && !r.TapCost && r.EnergyCost == 0 && !r.Exert &&
		r.CrewCost == 0 && r.RevealCostN == 0 && !r.RevealHandCost
}

// chargedEquipCost is the mana value the engine charges for row now:
// ChargedManaCost when the view carries it (an empty one is free), the
// printed ManaCost otherwise.
func chargedEquipCost(r *protocol.ActivatedAbilityView) int {
	cost := r.ManaCost
	if r.ChargedManaCost != nil {
		cost = *r.ChargedManaCost
	}
	return manaValue(cost, 0)
}
