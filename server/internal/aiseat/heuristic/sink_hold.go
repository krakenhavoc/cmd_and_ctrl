package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// sink_hold.go is #6770's Config.SinkKeepsHeldMana: a mana sink does not
// spend the mana a card held for a later window needs.
//
// #4559's rule takes a repeatable mana sink when nothing else in the
// window clears its bar. A card held for a later window is not in that
// count: instant removal held for an opponent's turn (hold_removal.go), a
// draw held for the end step before the bot's turn (eot_draws.go), a
// flash creature held for the same (flash_hold.go). Each passes this
// window on purpose, so the sink took their mana. On #3615's precon
// tables (seed 50406, round 12) dsc-endless-punishment held Suspended
// Sentence through main phase 2 to keep its four mana open, then spent
// the same mana on Theater of Horrors' "{3}{R}: 1 damage to target
// opponent" in the next opponent's beginning of combat, and again in
// upkeep; in 8 windows over 2 seat-games the removal was never cast.
//
// So with the switch on, the sink waits when the mana left after paying
// it no longer casts a held card. In the end step before the bot's turn
// it does not wait: every land untaps next, and the held card is either
// cast there (hold_removal.go and eot_draws.go release it) or kept for
// the next round with fresh mana.

// sinkSpendsHeld reports whether paying sink move moves[sink] leaves too
// little mana to cast any of the held casts (indices into moves, -1 for
// none) that the same mana pays now.
func (p *Policy) sinkSpendsHeld(st *state, moves []legal.Move, sink int, held ...int) bool {
	if !p.cfg.SinkKeepsHeldMana || st.beforeMyUntap || sink < 0 {
		return false
	}
	sc, ok := p.sinkCost(st, moves[sink])
	if !ok {
		return false
	}
	base := st.manaAvailable(p.manaModel(st))
	left, ok := payMana(append([]manaUnit(nil), base...), sc, nil)
	if !ok {
		return false
	}
	for _, h := range held {
		if h < 0 || moves[h].Kind != legal.KindCast {
			continue
		}
		cp := decode[castParams](moves[h].Params)
		card := castFaceOf(st.castSource(cp.InstanceID), cp.Face)
		if card == nil {
			continue
		}
		hc, ok := st.planCastCost(moves[h], card, cp)
		if !ok || !canPay(base, hc) {
			// Not castable with this mana anyway: the sink takes nothing
			// from it.
			continue
		}
		if !canPay(left, hc) {
			return true
		}
	}
	return false
}

// sinkCost is the mana an activation move costs: its stamped cost, or
// its row's with the announced X.
func (p *Policy) sinkCost(st *state, m legal.Move) (manaCost, bool) {
	if m.Cost != nil && m.Cost.Mana != "" {
		return parseManaCost(m.Cost.Mana, 0), true
	}
	if m.Kind != legal.KindActivate {
		return manaCost{}, false
	}
	ap := decode[activateParams](m.Params)
	src := st.bf[ap.SourceCardID]
	if src == nil {
		return manaCost{}, false
	}
	row := activatedRow(src, ap.AbilityIndex)
	if row == nil || row.ManaCost == "" {
		return manaCost{}, false
	}
	return parseManaCost(row.ManaCost, ap.XValue), true
}
