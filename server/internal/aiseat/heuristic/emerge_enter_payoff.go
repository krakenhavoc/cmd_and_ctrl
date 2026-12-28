package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// emerge_enter_payoff.go is Config.PriceEmergeEnterPayoffs (#9597,
// judged118): an emerge cast is worth the bot's own `fires:
// creature_emerges` rows its entry fires.
//
// Xeketh, Revenist Faithful's "whenever a creature you control enters, if
// it emerged, draw two cards, then discard a card" reached the wire with
// no purpose, so no emerge cast was credited with the loot, and at the
// Nauctis preview table 4 of 10 emerge casts sacrificed Xeketh itself:
// seed 11800203 turn 11, The Noble Serpent emerged off Xeketh (+4.48)
// with Koma and Salinae offered. Sacrificed, Xeketh is not on the
// battlefield as the creature enters, so it draws nothing.
//
// The row now declares `fires: creature_emerges` (its own frequency, so
// a creature_enters reader doesn't read it as a loot on every entry).
// castEnterPayoffs credits its draws and discards to a cast for an emerge
// cost (CR 702.119a), printed or granted, unless the creature the cost
// sacrifices is the row's own source. Off (the baseline and
// `heuristic-without:PriceEmergeEnterPayoffs`) the row is not read.

// emergeRowFires reports whether the creature_emerges row r of permanent
// src fires for the cast cp: it is an emerge cast, and src is not the
// creature it sacrifices.
func (p *Policy) emergeRowFires(src *protocol.CardView, r *protocol.AbilityRowView, cp castParams) bool {
	if !p.cfg.PriceEmergeEnterPayoffs || r.Purpose == nil || r.Purpose.Fires != "creature_emerges" {
		return false
	}
	if cp.AlternativeCost != "emerge" && cp.AlternativeCost != "granted-emerge" {
		return false
	}
	return !slices.Contains(cp.AltCostIDs, src.InstanceID)
}

// emergeRowValue is what one firing of the creature_emerges row r adds to
// the cast beside its draws, which castEnterPayoffs prices with the rest:
// the discards, less what the bot's discard payoffs make of them.
func (p *Policy) emergeRowValue(st *state, r *protocol.AbilityRowView, card *protocol.CardView) float64 {
	pp := *r.Purpose
	pp.Draws = 0
	v := st.firingValue(p.cfg, &pp)
	v -= p.cfg.DiscardWeight * float64(pp.Discards)
	return v + st.resolutionDiscardPayoff(p.cfg, pp.Discards, card)
}
