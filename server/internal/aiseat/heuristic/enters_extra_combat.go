package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// enters_extra_combat.go is Config.PriceExtraCombatCasts for a permanent
// (#8300): a permanent whose enters trigger adds a combat phase is priced
// by the attacks that combat adds, as a spell that adds one is
// (extra_combat_cast.go).
//
// All-Out Assault's "When this enchantment enters, if it's your main
// phase, there is an additional combat phase after this phase followed by
// an additional main phase. When you next attack this turn, untap each
// creature you control" is a triggered row, not the card's own purpose,
// so resolvedValueFor priced the enchantment as its anthem alone: the
// added combat was worth nothing whether it was cast before combat, where
// the team attacks in the added combat, untaps as it attacks, and attacks
// again in the turn's own, or after it, where what stayed home attacks
// once more. That is the "vigilant" shape Resurgence declares, and the row
// declares it.
//
// The value is the row's added combats through extraCombatValue, so the
// main-phase gate, the attacker shapes and LethalBonus are the spell's.
// Not on a card being spent: a pitched enchantment adds no combat. A row
// that triggers on another event too (own_entry) is not read: its combat
// may come from that event instead. Off, the permanent keeps its body
// price, as before. It reuses the spells' switch: the price is the same
// one, read off the enters row instead of the card.

// entersExtraCombatValue is what c's enters rows' added combats are worth
// if c is cast now.
func (p *Policy) entersExtraCombatValue(st *state, c *protocol.CardView, spent bool) float64 {
	if !p.cfg.PriceExtraCombatCasts || spent || c == nil {
		return 0
	}
	total := 0.0
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind != "triggered" || !r.Enters || r.Purpose == nil ||
			r.Purpose.ExtraCombat <= 0 || r.Purpose.ExtraCombatAttackers == "" {
			continue
		}
		ps := purposeSet{extraCombat: r.Purpose.ExtraCombat, extraCombatAttackers: r.Purpose.ExtraCombatAttackers}
		if v, ok := p.extraCombatValue(st, ps); ok && v > 0 {
			total += v
		}
	}
	return total
}
