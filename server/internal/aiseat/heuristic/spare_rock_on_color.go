package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// spare_rock_on_color.go is #8225's Config.SpareRockWantsOnColor.
//
// A mana rock given up to a cost is spare (spare_mana.go) when the bot's
// other sources still cover spareManaBar: the dearest card in hand or the
// command zone and, with SpareRockHandNeed, the two dearest together.
// That want read only mana value, so a card the bot can't cast for its
// colours held the rock as firmly as one it could. On the m3c precon
// table (seed 12100403, seat 3, turns 4 to 7) the bot held Loran of the
// Third Path ({2}{W}) and Ondu Spiritdancer ({4}{W}) with no white
// source among eight, and Deadly Dispute sacrificing Mind Stone or
// Dimir Signet was priced -0.30 in every window: the rock was wanted for
// 3 + 5 mana, though no amount of colourless mana casts either card. It
// passed with eight mana open for three turns, from 31 life to 5.
//
// With the switch on, a card whose coloured pips the bot's sources and
// the lands in its hand can't pay (colorGap, color_short.go: one pip a
// source, the rock itself among the sources) is left out of that want.
// A rock that makes the missing colour still pays the pip, so the card
// counts and the rock stays wanted. The card still counts for every other
// reader of the hand's mana (ramp's deficit, the turn plan): only the
// spare test is changed.

// Config.LeftoverSpareRockCasts is the window half. A cast that
// sacrifices a permanent never took LeftoverThreshold (ADR 0126 §5:
// costsOnlyManaAndTaps), so at instant speed Deadly Dispute met
// InstantThreshold, 1.50, and two cards and a Treasure for a spare rock
// price 1.20. The spare rock is charged in the price already
// (sacrificeCost: SpareManaSourceCost), as LeftoverDiscardCasts reasons
// for a discard charged card by card (#6756), so with the switch on a cast
// whose only cost besides mana is sacrificing spare mana rocks is a
// leftover move. A sacrifice of anything else, a Treasure included (not
// a rock: its mana is one-shot), still is not.

// leftoverSpareRockCast reports whether cast m's only cost besides mana
// is sacrificing mana rocks that are all spare.
func (p *Policy) leftoverSpareRockCast(st *state, m legal.Move) bool {
	if !p.cfg.LeftoverSpareRockCasts || m.Kind != legal.KindCast || paramsSet(m.Params, nonManaCastKeysBesidesSacrifice) {
		return false
	}
	ids := decode[castParams](m.Params).SacrificeIDs
	if len(ids) == 0 {
		return false
	}
	for _, id := range ids {
		if !p.spareManaSource(st, st.bf[id], ids) {
			return false
		}
	}
	return true
}

// spareWantSkips is the card filter spareManaBar's want reads with
// Config.SpareRockWantsOnColor on, or nil with it off.
func (p *Policy) spareWantSkips(st *state) func(*protocol.CardView) bool {
	if !p.cfg.SpareRockWantsOnColor {
		return nil
	}
	return func(c *protocol.CardView) bool {
		// bot379 (spare_rock_dead_reanimation.go): nor a reanimation
		// spell with no creature card in any graveyard.
		return st.colorGap(c, "") > 0 || st.reanimatesNothing(c)
	}
}
