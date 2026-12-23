package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// cast_land_types.go is Config.CastNeedsLandTypes (#7442, #3615 data49): a
// spell that does nothing unless its caster controls a land of some type is
// not cast without one.
//
// March from Velis Vel turns each land its caster controls of a chosen
// nonbasic land type into a copy of a creature. In data49's seed 7490216 the
// bot cast it on turn 4 with two Islands and a Forest: every type it could
// name animated nothing. The type is chosen as the spell resolves, so the
// cast is legal, and the view carries no oracle text for a card in hand. The
// card declares the types instead (`needs_land_types`), as Corrupt declares
// "Swamp".

// castLacksLandType reports whether card declares land types it needs and
// the bot controls no land with one of them. The types are read off each
// land's type line after its dash, whole words, so a nonbasic land with only
// basic types (Breeding Pool) is no Gate and "Power-Plant" is one word.
func (p *Policy) castLacksLandType(st *state, card *protocol.CardView) bool {
	if !p.cfg.CastNeedsLandTypes || card == nil || card.Purpose == nil || card.Purpose.NeedsLandTypes == "" {
		return false
	}
	types := strings.Fields(strings.ToLower(card.Purpose.NeedsLandTypes))
	return st.countMine(func(c *protocol.CardView) bool {
		if !isLand(c) {
			return false
		}
		for _, t := range types {
			if hasSubtypeWord(c, t) {
				return true
			}
		}
		return false
	}) == 0
}
