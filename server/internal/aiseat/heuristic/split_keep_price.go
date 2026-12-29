package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// split_keep_price.go is Config.KeepPricesSplitHalves (#8822): the keep
// price of a split card in hand reads the half the hand casts soonest.
//
// #8811 (mulligan_split.go) taught the opening hand's castability tests
// to read a split card by its halves, but the price under them still
// read the joined cost (CR 709.4b). handKeepValue priced Polluted
// Cistern // Dim Oubliette as a seven-mana spell five mana short beside
// two Swamps, though its {1}{B} door is castable now; Commit // Memory
// as a ten-drop with three blue pips. That price feeds the London
// mulligan's bottom pick and the cleanup discard.
//
// With the switch on, the per-mana price and the distance discount both
// read the half that is fewest mana short (the cheaper half on a tie),
// from among the halves handCastCosts lists: either half of an ordinary
// split card or a Room, the front half only of an aftermath card.

// splitKeepCard is c as the keep price reads it: with
// Config.KeepPricesSplitHalves, a split card's half that is fewest mana
// short with `sources` and the hand's lands (leaving out `without`),
// the cheaper half on a tie. It is a copy with only ManaCost changed, so
// manaShort's InstanceID test still skips the card itself. c itself
// otherwise.
func (st *state) splitKeepCard(cfg Config, c *protocol.CardView, sources int, without string) *protocol.CardView {
	costs := handCastCosts(c, cfg.KeepPricesSplitHalves)
	if len(costs) < 2 {
		if len(costs) == 1 && costs[0] != c.ManaCost {
			// An aftermath card: only its front half is cast from hand.
			cc := *c
			cc.ManaCost = costs[0]
			return &cc
		}
		return c
	}
	var best *protocol.CardView
	bestShort := 0
	for _, mc := range costs {
		cc := *c
		cc.ManaCost = mc
		s := st.manaShort(cfg, &cc, sources, without)
		if best == nil || s < bestShort || (s == bestShort && manaValue(mc, 0) < manaValue(best.ManaCost, 0)) {
			best, bestShort = &cc, s
		}
	}
	return best
}

// keptShortHalves is keptShort read the same way: the least any half
// is short.
func keptShortHalves(cfg Config, st *state, c *protocol.CardView, lands []*protocol.CardView, sources int) int {
	costs := handCastCosts(c, cfg.KeepPricesSplitHalves)
	if len(costs) == 1 && costs[0] == c.ManaCost {
		return keptShort(st, c, lands, sources)
	}
	short := -1
	for _, mc := range costs {
		cc := *c
		cc.ManaCost = mc
		if s := keptShort(st, &cc, lands, sources); short < 0 || s < short {
			short = s
		}
	}
	return short
}
