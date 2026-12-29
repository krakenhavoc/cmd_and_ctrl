package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// land_trade.go is Config.LandTradeShare (#9926, judged126): a land of
// the bot's own traded for one opponent's land at a table of several.
//
// Strip Mine's row ("{T}, Sacrifice this land: Destroy target land")
// declares nothing, so it was priced as ActivateBase (+0.30), plus the
// opposing land as a removal target (its mana source value times its
// controller's threat weight, about +1.00 to +1.18), less the bot's own
// land (selfSacrificeCost, −1.00). Heads-up that is a fair trade. At a
// four-player table it is not: the swap sets back one opponent and
// leaves the bot a land behind the other two. At seed 12600101, turn 3,
// the `mono-black-aristocrats` seat went to one land to destroy a Temple
// of Malady (+0.48 against pass) with three-drops in hand.
//
// With the switch on, a row that sacrifices the bot's own land and whose
// every target is an opposing land that only makes mana is charged the
// share of the target's price that misses the other live opponents:
// (k−1)/k of it, k the live opponents. Heads-up (k = 1) nothing changes.
// A land that does something besides its one mana (plainManaLand: an
// activated row that isn't a fetch, a static row, a declared trigger
// still to come, more than one mana a tap, a creature) keeps its whole
// price: that is a land worth answering.
//
// On in DefaultConfig; off in BaselineConfig and
// `heuristic-without:LandTradeShare`.

// landTradeShare is what the switch takes off targetV for a land-for-land
// activation of src's row at targets, or zero.
func (p *Policy) landTradeShare(st *state, src *protocol.CardView, row *protocol.ActivatedAbilityView, targets []targetRef, targetV float64) float64 {
	if !p.cfg.LandTradeShare || targetV <= 0 || src == nil || row == nil || !row.SacrificeSelf ||
		!isLand(src) || src.Controller != st.me || len(targets) == 0 {
		return 0
	}
	k := st.liveOpponents()
	if k < 2 {
		return 0
	}
	for _, t := range targets {
		c := st.bf[t.ID]
		if t.Kind != "card" || c == nil || !st.isOpponent(c.Controller) || !plainManaLand(c) {
			return 0
		}
	}
	return targetV * float64(k-1) / float64(k)
}

// plainManaLand reports whether c is a noncreature land whose only use on
// the battlefield is one mana a turn. A row that makes it something else
// disqualifies it: an activated row other than a fetch (Kessig Wolf Run,
// a manland), a static row, or a trigger still to come that declares
// what it does (a purpose). A spent enters trigger (a Temple's scry), a
// trigger that declares nothing (City of Brass's damage to its own
// controller) and a fetch row (Terramorphic Expanse, which only trades
// itself for another land) leave it a mana land: in judged126's
// head to head the switch still traded Strip Mine for a City of Brass
// and a Terramorphic Expanse at four-player tables.
func plainManaLand(c *protocol.CardView) bool {
	if !isLand(c) || isCreature(c) || repeatableMana(c) > 1 {
		return false
	}
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		switch {
		case r.Kind == "triggered" && (r.Spent || r.Purpose == nil):
		case r.Kind == "activated" && r.SacrificeSelf && r.Purpose != nil && r.Purpose.Lands > 0:
		default:
			return false
		}
	}
	return true
}
