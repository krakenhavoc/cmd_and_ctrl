package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// prompt_kept_hand.go is Config.PromptPricesKeptHand (#9689): a discard
// prompt (a loot, a rummage) prices a land it discards beside other lands
// against the hand it keeps, as #8314's CleanupPricesKeptHand does for
// the cleanup discard.
//
// valueKeptInHand scores an answer by the keep value of each card it
// keeps, and handKeepValue reads the whole hand: a land sees every other
// land in hand as a future drop (surplus_land.go's landsCoverCap), and a
// spell counts them all toward castable (manaShort). So the cards the
// answer discards still counted for the cards it keeps. In bot275's seed
// 27510014, turn 5, Fable of the Mirror-Breaker's "discard up to two,
// then draw that many" came with six mana sources, the turn's land drop
// unused, and Mountain and Evolving Wilds the only lands in hand. Each
// land, beside the other, reached RampWantCap and kept no
// DiscardLandFloor, so keeping either was worth almost nothing against
// one more draw, and the bot discarded both lands and missed its drop.
//
// A plain "discard N cards" prompt (discard_from_hand) prices the other
// side of the same answer: each card it names, by what keeping it is
// worth, read against the whole hand. The Mountain it discards saw the
// Evolving Wilds it also discards as the next drop.
//
// With the switch on, an answer that names two or more lands prices each
// land it names with the other named lands taken out of the hand
// (withHandOut), as keptHandCost prices the cleanup's against the kept
// hand: a discard_from_hand answer charges that price for the land, and a
// choose_cards answer (valueKeptInHand, which sums what it keeps) owes
// the difference on top (namedLandsExtra). An answer naming one land or
// none is priced as before. Pricing the kept cards against the kept hand
// instead, as a first version did, rewarded discarding a land: the lands
// left behind rose to their floor, and two judged connive windows
// (judged45's Brightstone Ritual, judged33's Swiftwater Cliffs) threw a
// land away over the dead card. What the named cards themselves pay or
// cost (their discard payoffs, a discarded answer) is read as before.

// promptHandOut is the set of cards taken out of the hand while c, a land
// a discard prompt's answer names, is priced: the other lands the answer
// names, with the switch on. Nothing for a nonland c, or with the switch
// off. Only lands: a land is what reads the other lands in hand as future
// drops.
func (st *state) promptHandOut(cfg Config, c *protocol.CardView, named []string) map[string]bool {
	if !cfg.PromptPricesKeptHand || c == nil || !isLand(c) || len(named) == 0 {
		return nil
	}
	out := make(map[string]bool, len(named))
	for _, id := range named {
		if h := st.mine[id]; h != nil && isLand(h) && id != c.InstanceID {
			out[id] = true
		}
	}
	return out
}

// namedKeepFromDiscard is keepFromDiscard for c, one of the cards a
// discard answer names: for a land, without the other lands named, with
// the switch on; against the whole hand otherwise.
func (st *state) namedKeepFromDiscard(cfg Config, c *protocol.CardView, named []string) float64 {
	var v float64
	st.withHandOut(st.promptHandOut(cfg, c, named), func() { v = st.keepFromDiscard(cfg, c) })
	return v
}

// namedLandsExtra is what an answer naming two or more lands owes on top
// of valueKeptInHand's price: for each land it names, its keep value
// without the other lands named less its keep value against the whole
// hand. Zero for an answer naming one land or none, and with the switch
// off.
func (st *state) namedLandsExtra(cfg Config, named []string) float64 {
	var v float64
	for _, id := range named {
		c := st.mine[id]
		if c == nil || !isLand(c) {
			continue
		}
		if out := st.promptHandOut(cfg, c, named); len(out) > 0 {
			v += st.namedKeepFromDiscard(cfg, c, named) - st.keepFromDiscard(cfg, c)
		}
	}
	return v
}
