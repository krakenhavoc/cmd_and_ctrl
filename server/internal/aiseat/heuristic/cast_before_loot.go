package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// cast_before_loot.go — #6788: an activation that discards on resolution
// (Lord Windgrace's +2, "Discard a card, then draw a card") is not made
// while the cards it would have to discard include one the bot can cast
// in this same window.
//
// On wide table E (seed 9025, first seating, turn 7) the bot held one
// card, Mossborn Hydra, with the mana to cast it, and used Windgrace's +2
// first: the loot was priced at a card drawn less DiscardWeight (a flat
// 0.60), which beat the Hydra's cast, and the discard took the Hydra. The
// blind judge cast the Hydra first; the +2 is still there afterwards
// with an empty hand.
//
// With Config.CastBeforeLoot such a row is charged, beside the flat
// DiscardWeight, what each card it is forced to throw away is worth to
// keep (handKeepValue, the price the discard choice itself uses) when that
// card has a cast in the window's move list. The discards come out of the
// cards with no cast first, so a loot with a dead land in hand is priced
// as before. A card drawn before the discard ("draw a card, then discard
// a card") is not counted as fodder: the cast first is still the better
// order, since the row is there afterwards.

// castableDiscardCost is the extra price of a row that discards `discards`
// cards on resolution, in the cards it must take that the bot could cast
// now.
func (p *Policy) castableDiscardCost(st *state, discards int) float64 {
	if !p.cfg.CastBeforeLoot || discards <= 0 || st.seat == nil {
		return 0
	}
	castable := st.castableFromHand()
	// #9994 (loot_declined_cast.go): a cast the bot declines here is no
	// cast first.
	p.dropDeclinedCasts(st, castable)
	if len(castable) == 0 {
		return 0
	}
	var cards []*protocol.CardView
	others := 0
	for i := range st.seat.Hand.Cards {
		c := &st.seat.Hand.Cards[i]
		if castable[c.InstanceID] {
			cards = append(cards, c)
		} else {
			others++
		}
	}
	forced := discards - others
	if forced <= 0 || len(cards) == 0 {
		return 0
	}
	keep := func(c *protocol.CardView) float64 { return st.handKeepValue(p.cfg, c) }
	slices.SortFunc(cards, func(a, b *protocol.CardView) int {
		switch ka, kb := keep(a), keep(b); {
		case ka < kb:
			return -1
		case ka > kb:
			return 1
		}
		return 0
	})
	var v float64
	for _, c := range cards[:min(forced, len(cards))] {
		v += max(0, keep(c)-p.cfg.DiscardWeight)
	}
	return v
}

// castableFromHand is the hand cards the window offers to cast.
func (st *state) castableFromHand() map[string]bool {
	out := map[string]bool{}
	for _, m := range st.landChoices {
		if m.Kind != legal.KindCast {
			continue
		}
		cp := decode[castParams](m.Params)
		if cp.FromZone != "" && cp.FromZone != "hand" {
			continue
		}
		if cp.InstanceID != "" && st.mine[cp.InstanceID] != nil {
			out[cp.InstanceID] = true
		}
	}
	return out
}
