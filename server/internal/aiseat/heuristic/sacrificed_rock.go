package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// sacrificed_rock.go is #7149's Config.SacrificedRockUntaps: a mana rock
// a row sacrifices for its own effect costs the rock it will be next
// turn, not the rock it is this turn.
//
// selfSacrificeCost charges the source's board value, and the board
// value of a tapped permanent is discounted for being tapped (0.55 for a
// tapped Commander's Sphere, 1.00 untapped). That discount is for this
// turn only: a sacrificed rock is gone for every turn after it. So
// Commander's Sphere's "Sacrifice this artifact: Draw a card" (1.20)
// netted +0.65 once the Sphere had been tapped for mana, and the bot
// cashed in its only green source on turn 4 with Kodama's Reach and
// Putrefy in hand, and its seventh mana with Broodmate Tyrant waiting.
//
// With the switch on, a tapped mana rock (repeatableMana, not a land or
// a creature) that untaps as usual is charged its untapped value. A
// spare rock (spare_mana.go) still costs SpareManaSourceCost, so a
// Sphere the bot no longer needs is still cashed in.

// sacrificedRockValue is what giving up src to its own row costs before
// spareManaCost: its untapped value when it is a tapped mana rock under
// Config.SacrificedRockUntaps, else its board value as before.
func (p *Policy) sacrificedRockValue(st *state, src *protocol.CardView) float64 {
	if p.cfg.SacrificedRockUntaps && src != nil && src.Tapped && !WontUntap(src) &&
		!isLand(src) && !isCreature(src) && repeatableMana(src) > 0 {
		whole := *src
		whole.Tapped = false
		return st.permanentValue(&whole)
	}
	return st.permanentValue(src)
}
