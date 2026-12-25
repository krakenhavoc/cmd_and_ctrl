package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// land_lapsing.go is Config.LapsingLandFirst (#8327, bot138): a land the
// bot may play from exile or its graveyard under a grant that lapses goes
// before a land in its hand.
//
// Impulse draws exile lands as well as spells: Stella Lee's and Elemental
// Eruption's exiles, Light Up the Stage, Valakut Exploration. A land
// played from there is a card the bot gains; the hand land stays for a
// later drop. Both were priced at about LandValue, so the hand land's
// tie-breaks (and the move order) chose, and the exiled land lapsed
// with the turn. In bot138's games that lost a card four times: seed
// 13800004 round 7 played Island from the hand over the exiled Island,
// seed 13800000 round 8 played Silverbluff Bridge over the exiled
// Scorched Geyser, both on the turn the grant ended.
//
// #7989's land_library_top.go is the sibling for the land on top of the
// library, and this keeps its rules: the lapsing land is priced just
// over the best hand land when the gap is a tie-break (libraryTopGap),
// and with one drop left a hand land still goes first when it buys a
// play the lapsing land does not (it enters untapped and unlocks a cast
// or raises the turn's spend, and the lapsing land doesn't). A grant
// with no end (Crucible of Worlds, a graveyard land under Ramunap
// Excavator) does not lapse and keeps its place.

// landGrantLapses reports whether c is a land the bot may play from exile
// or a graveyard under a grant that ends: this turn or its next one.
func (st *state) landGrantLapses(c *protocol.CardView, zone string) bool {
	if c == nil || c.ExilePlay == nil || c.ExilePlay.Player != st.me || c.ExilePlay.Until == "" {
		return false
	}
	return zone == "exile" || zone == "graveyard"
}

// lapsingLandValue is what LapsingLandFirst adds to v, the price of land
// drop m whose card is c.
func (p *Policy) lapsingLandValue(st *state, m legal.Move, c *protocol.CardView, v float64) float64 {
	if !p.cfg.LapsingLandFirst || st.seat == nil || !st.landGrantLapses(c, decode[castParams](m.Params).FromZone) {
		return 0
	}
	dropsLeft := st.seat.LandDropsPerTurn - st.seat.LandsPlayedThisTurn
	buys := p.landEntersUntapped(st, c) && p.landBuysPlay(st, c)
	best, found := 0.0, false
	for _, o := range st.landChoices {
		if o.Kind != legal.KindLand || o.Source == m.Source {
			continue
		}
		alt := st.castSource(decode[castParams](o.Params).InstanceID)
		if alt == nil || !st.inHand(alt.InstanceID) {
			continue
		}
		if dropsLeft < 2 && !buys && p.landEntersUntapped(st, alt) && p.landBuysPlay(st, alt) {
			return 0
		}
		hv, _ := p.landDropValue(st, o)
		if !found || hv > best {
			best, found = hv, true
		}
	}
	if !found || best-v > libraryTopGap {
		return 0
	}
	return max(0, best-v) + libraryTopFirst
}
