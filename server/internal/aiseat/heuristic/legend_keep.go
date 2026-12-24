package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// legend_keep.go is data55's Config.PriceLegendKeep (#7594): the legend
// rule's "keep one" prompt (CR 704.5j, kind legend_rule). The bot keeps
// one of two or more legendary permanents of its own with the same name
// and the rest go to the graveyard. Before, no reader priced the answer,
// so the first listed stayed: an Azlask token over Azlask the card
// (7701005 T9, 7700400 T11), a tapped Omo over an untapped one with the
// same counters (7700906 T4).
//
// Keeping X loses every other candidate, each at sacrificeLoss: its
// board value whole, a card over a token, its own dies trigger credited,
// a commander's recast tax. The best keep loses the least. A small
// tiebreak for the kept permanent's state now (untapped, able to attack)
// separates two that are otherwise the same, since sacrificeLoss prices
// a permanent as if it were untapped.

// choiceLegendRule is the legend rule's keep-one prompt.
const choiceLegendRule = "legend_rule"

// legendKeepReady is the tiebreak for keeping a permanent that is
// untapped, and again for one that is not summoning sick.
const legendKeepReady = 0.05

// legendKeepValue scores keeping `keep` under the legend rule prompt ch.
// The second return is false when the prompt or the pick can't be read.
func (st *state) legendKeepValue(cfg Config, ch *protocol.PendingChoiceView, keep *targetRef) (float64, bool) {
	if ch == nil || ch.PickTarget == nil || keep == nil {
		return 0, false
	}
	kept := st.bf[keep.ID]
	if kept == nil {
		return 0, false
	}
	var v float64
	for _, id := range ch.PickTarget.Cards {
		if id == keep.ID {
			continue
		}
		v -= st.sacrificeLoss(cfg, st.bf[id])
	}
	if !kept.Tapped {
		v += legendKeepReady
	}
	if !kept.SummoningSick || hasKeyword(kept, "haste") {
		v += legendKeepReady
	}
	return v, true
}
