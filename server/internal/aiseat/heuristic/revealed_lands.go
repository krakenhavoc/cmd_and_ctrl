package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// revealed_lands.go is #8056's Config.PriceRevealedLands: a "reveal the
// top N cards, put all land cards among them into your hand" spell, which
// the catalog declares as RevealsLandsToHand (Mulch 4).
//
// Mulch declared only `answers: value` and was priced at the flat proxy
// (+0.10). In judged-f819b04f-786-s3 the bot had four lands, a land drop
// left and no land in hand, and cast Kheru Spellsnatcher (+3.25) over
// Mulch, which finds a land about 9 times in 10 and leaves three mana for
// a 3-drop.
//
// With the switch on the reveal is priced as the cards it is expected to
// put into the hand: N × the share of lands left in the library, as that
// many cards drawn (drawsValue). With a land drop left and no land to play
// (searched_land_drop.go), the first of them is also the turn's drop,
// priced as a searched land's drop times the chance that the N cards hold
// at least one land. A search always finds its land; a reveal may not.
//
// The turn plan (Config.PlanSearchedLandMana) counts the land's mana the
// turn it is played, as it does a searched land's, when the chance is at
// least revealPlanChance. Mulch at {1}{G} on four lands leaves two mana,
// and the 3-drop after it is paid by the land it finds; if it finds none,
// the bot plans again with what it has.
//
// The library is hidden. The bot takes drawnLandShare of its deck to be
// lands, counts the deck as the library and its own cards it can see (in
// hand, on the battlefield, in the graveyard and in exile), and takes away
// the lands among those. Off (the baseline and the arena's
// `heuristic-without:PriceRevealedLands`) the reveal keeps its proxy price.

// revealPlanChance is the least chance of finding a land at which the turn
// plan counts a reveal's land as mana this turn.
const revealPlanChance = 0.8

// revealedLandsValue is the lands ps's reveal is expected to put into the
// hand, priced as cards drawn.
func (p *Policy) revealedLandsValue(st *state, ps purposeSet, self *protocol.CardView) float64 {
	if !p.cfg.PriceRevealedLands || ps.revealsLandsToHand <= 0 {
		return 0
	}
	lib, lands := st.libraryLandEstimate()
	if lib <= 0 {
		return 0
	}
	n := min(ps.revealsLandsToHand, lib)
	if st.ownLib != nil && st.ownLib.known != nil {
		return p.drawsValueAt(st, st.ownLib.landsInNext(n), self, 1)
	}
	return p.drawsValueAt(st, float64(n)*float64(lands)/float64(lib), self, 1)
}

// revealFindsLand is the chance that the top n cards of the bot's library
// hold at least one land (hypergeometric, on libraryLandEstimate).
func (st *state) revealFindsLand(n int) float64 {
	if n > 0 && st.ownLib != nil && st.ownLib.known != nil {
		return st.ownLib.nextHoldsLand(n)
	}
	lib, lands := st.libraryLandEstimate()
	if lib <= 0 || lands <= 0 || n <= 0 {
		return 0
	}
	n = min(n, lib)
	miss := 1.0
	for i := 0; i < n; i++ {
		miss *= float64(lib-lands-i) / float64(lib-i)
		if miss <= 0 {
			return 1
		}
	}
	return 1 - miss
}

// libraryLandEstimate is the bot's library size and the lands it takes to
// be in it: drawnLandShare of the deck, less the lands it can see.
func (st *state) libraryLandEstimate() (lib, lands int) {
	if st.seat == nil {
		return 0, 0
	}
	lib = st.seat.Library.Count
	if lib <= 0 {
		return 0, 0
	}
	// ADR 0247 §2: the bot's own decklist, where it has one.
	if st.ownLib != nil {
		return lib, st.ownLib.landCount()
	}
	seen, seenLands := 0, 0
	count := func(cards []protocol.CardView, mine bool) {
		for i := range cards {
			c := &cards[i]
			if c.IsToken || mine && c.Owner != st.me {
				continue
			}
			seen++
			if isLand(c) {
				seenLands++
			}
		}
	}
	count(st.seat.Hand.Cards, false)
	count(st.seat.Graveyard.Cards, false)
	if st.view != nil {
		count(st.view.Battlefield.Cards, true)
		count(st.view.Exile.Cards, true)
	}
	deckLands := int(drawnLandShare*float64(lib+seen) + 0.5)
	return lib, min(max(deckLands-seenLands, 0), lib)
}
