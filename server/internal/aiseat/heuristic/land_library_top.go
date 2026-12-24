package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// land_library_top.go is Config.LibraryTopLandFirst (#7989): a land the
// bot may play from the top of its library goes before a land in its
// hand.
//
// Under Oracle of Mul Daya or Courser of Kruphix the land on top is a card
// the bot gains by playing it: the hand land stays for a later drop, and
// the next card is revealed, a second land for Oracle's extra drop. Both
// were priced at about LandValue, so the hand land's tie-breaks chose. In
// bot75's games (jund-landfall) that cost a card three times in five
// windows. Seed 7507301 turn 4 played Blood Crypt tapped over the Swamp on
// top with no mana to spend. Turn 5 played Swamp from the hand and then
// the Forest on top, not the Forest first. Seed 7507401 turn 7 played
// Woodland Cemetery over Courser's Sulfurous Springs.
//
// With the switch, a land offered from the library is priced just over
// the best land in hand when the gap is a tie-break (libraryTopGap), and
// every other land on offer is in the hand. A land from another zone
// (Valakut Exploration's exile, which lapses) keeps its place. With one
// drop left, a hand land still goes first when it buys a play the top
// land does not: it enters untapped and unlocks a cast, the bot's or the
// commander's, or raises the turn's spend, and the top land doesn't. With
// two drops or more left both lands are played this turn, so the top one
// always goes first.

const (
	// libraryTopGap is the largest lead of a hand land over the top one
	// that the rule overrides. It covers the land tie-breaks (an unlock or
	// an idle tapland, +0.25 each, a tapland over a shockland, the colour
	// fit, a fastland and a spare ability), not a payout: a subtype a
	// landfall row pays for, or a land cashed for a card.
	libraryTopGap = 0.80
	// libraryTopFirst is how far above the best hand land the top land
	// goes.
	libraryTopFirst = 0.05
)

// libraryTopLandValue is what LibraryTopLandFirst adds to v, the price of
// land drop m whose card is c.
func (p *Policy) libraryTopLandValue(st *state, m legal.Move, c *protocol.CardView, v float64) float64 {
	if !p.cfg.LibraryTopLandFirst || c == nil || st.seat == nil {
		return 0
	}
	if decode[castParams](m.Params).FromZone != "library" {
		return 0
	}
	dropsLeft := st.seat.LandDropsPerTurn - st.seat.LandsPlayedThisTurn
	topBuys := p.landEntersUntapped(st, c) && p.landBuysPlay(st, c)
	best, found := 0.0, false
	for _, o := range st.landChoices {
		if o.Kind != legal.KindLand || o.Source == m.Source {
			continue
		}
		op := decode[castParams](o.Params)
		alt := st.castSource(op.InstanceID)
		if alt == nil || op.FromZone == "library" {
			continue
		}
		if !st.inHand(alt.InstanceID) {
			// A land from a zone it may lapse from goes first.
			return 0
		}
		if dropsLeft < 2 && !topBuys && p.landEntersUntapped(st, alt) && p.landBuysPlay(st, alt) {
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
