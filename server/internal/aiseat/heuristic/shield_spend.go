package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// shield_spend.go is #8047's Config.ShieldSpendTieBreak: of the shield
// spells that save the same permanents, the one that spends least is
// cast.
//
// shieldCastValue prices a shield as what it saves, less the card. Two
// shields that save the same creature, or one card at two prices, tied,
// and the first in the move list won. Under Feed the Swarm at Adeline
// (seed 8300207, turn 5) Teferi's Protection for {2}{W} beat a free
// Flawless Maneuver, and a turn later the hard-cast Flawless Maneuver
// beat its free cast. The tie-break charges the mana a cast pays and
// each defensive answer (`survive`, `protect`, `prevent`) the card
// declares past the first: a broader shield is worth keeping for the
// threat only it answers.

// ShieldManaTieBreak is what each mana a shield's cast pays costs it.
const ShieldManaTieBreak = 0.02

// ShieldBreadthTieBreak is what each defensive answer a shield declares
// past its first costs its cast.
const ShieldBreadthTieBreak = 0.05

// shieldSpend is the tie-break charged to a shield's cast, 0 with the
// switch off.
func (p *Policy) shieldSpend(card *protocol.CardView, m legal.Move, cp castParams) float64 {
	if !p.cfg.ShieldSpendTieBreak || card == nil {
		return 0
	}
	v := 0.0
	if m.Cost != nil {
		v += ShieldManaTieBreak * float64(manaValue(m.Cost.Mana, cp.XValue))
	}
	n := 0
	for _, a := range []string{"survive", "protect", "prevent"} {
		if card.Purpose != nil && card.Purpose.Declares(a) {
			n++
		}
	}
	if n > 1 {
		v += ShieldBreadthTieBreak * float64(n-1)
	}
	return v
}
