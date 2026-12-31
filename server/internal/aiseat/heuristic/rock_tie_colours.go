package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// rock_tie_colours.go is Config.RockTieColours (#8048, bot82). ADR 0126
// §2 prices every rock with an open deficit the same: ManaSource plus
// RampPerMana for each mana of the deficit. Everflowing Chalice kicked
// once, Mind Stone and Talisman of Creativity are all +0.80 on turn 2,
// so when two of them are on offer the first in move order is cast. At
// seed 8202001 otc-quick-draw (Stella Lee) cast the Chalice for {C} over
// a Talisman making the {U} or {R} its whole hand asks for, and at seed
// 8201003 Ulalek's deck did the same beside Talisman of Curiosity.
//
// With the switch on, a cast priced as a mana source gets a tie-break by
// the colours its mana rows make, scored as landColorFit (#2677) scores
// a land: each colour the hand or commander asks for is worth
// 1/(1 + the bot's sources of it). It is scaled by rockTieColourScale,
// far below RampPerMana, so it orders rocks of the same price and
// nothing else: a colourless rock scores zero, a Talisman for colours the
// lands already make scores a little, and one that makes a missing colour
// scores the most.

// rockTieColourScale is the tie-break's weight for one wanted colour the
// bot has no source of. Five such colours are 0.05, a sixteenth of
// RampPerMana's default.
const rockTieColourScale = 0.01

// rockTieColourFit is the tie-break for casting card c as a mana source.
func (st *state) rockTieColourFit(cfg Config, c *protocol.CardView) float64 {
	if !cfg.RockTieColours || c == nil || isLand(c) {
		return 0
	}
	made := producedColors(c)
	if len(made) == 0 {
		return 0
	}
	need, have := st.handColorNeed(), st.colorSources()
	var fit float64
	for _, k := range byColour(made) {
		if need[k] > 0 {
			fit += 1 / float64(1+have[k])
		}
	}
	return rockTieColourScale * fit
}
