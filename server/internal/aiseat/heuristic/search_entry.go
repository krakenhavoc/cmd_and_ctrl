package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// search_entry.go: a land search weighs how the land enters (#6634,
// Config.SearchUntappedLands).
//
// landColorFit prices a searched land by the colours it makes, so a
// fetch with Infernal Grasp in hand and only a Mountain untapped took
// Raffine's Tower (three colours, enters tapped) over Underground Sea
// (two, enters untapped), and the Grasp could not be held up
// (judged-7d148c25-702-s1). Two prices now ride on top:
//
//   - a land that enters tapped by its own text (land_entry "tapped": a
//     tri-land, a gain land) costs the gap between Weights.ManaSource and
//     Weights.TappedManaSource, the price putGain already charges a land
//     put onto the battlefield tapped;
//   - a land that enters untapped (land_entry "untapped", or a basic)
//     and makes a card in hand castable that is not castable now earns
//     landUnlockBonus, the bonus the land drop already gives such a land
//     over a tapped one (land_order.go).
//
// A land whose entry the view does not state (a shock land's "unless
// you pay 2 life") gets neither. The view does not say where a search
// puts the card, so a search that puts every land onto the battlefield
// tapped (Evolving Wilds) is priced the same way; there the order among
// lands that meet the hand equally is all it changes.

// landUnlockBonus is land_order.go's bonus for an untapped land that
// makes a spell in hand castable.
const landUnlockBonus = 0.25

// searchEntryValue is what the way a searched card enters adds to its
// search price. Zero for a nonland and with the knob off.
func (p *Policy) searchEntryValue(st *state, c *protocol.CardView) float64 {
	if !p.cfg.SearchUntappedLands || c == nil || !isLand(c) {
		return 0
	}
	if c.Purpose != nil && c.Purpose.LandEntry == "tapped" {
		return -(st.w.ManaSource - st.w.TappedManaSource)
	}
	if p.landEntersUntapped(st, c) && p.landUnlocksSpell(st, c) {
		return landUnlockBonus
	}
	return 0
}
