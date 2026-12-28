package heuristic

import "math"

// drawn_cards_library.go is Config.DrawnCardsReadLibrary (#8803, ADR 0247
// §2, a consumer of the own-library model of #8362): a card the bot draws
// is priced by what its own library still holds.
//
// A drawn card was worth Weights.Hand, whatever the library held. That
// flat price is an average over a precon's library, drawnLandShare (0.36)
// of it lands. Late in a game the bot's library can be far from that: a
// deck that has drawn few of its lands still holds half of its library in
// lands, and one that has played twenty holds a quarter. A player who
// built the deck knows which, and knows that each land drawn past the
// mana they want is a dead draw (landWantedValue's late land, 0.3 ×
// ManaSource).
//
// With the switch, the cards drawn are worth Weights.Hand times
//
//	((1 − ℓ) + ℓ·a) / ((1 − ℓ₀) + ℓ₀·a)
//
// where ℓ is the share of the next draws the model expects to be lands
// (the known cards where they lie, then the rest of the library), ℓ₀ is
// drawnLandShare and a is landWantedValue at the bot's mana sources over
// Weights.Hand. At ℓ = ℓ₀ the price is the flat one. While a land is
// still wanted (a > 1) a land-rich library makes a draw worth a little
// more; once it is a late land (a = 0.25) a library of 50% lands prices a
// draw at about 0.86 of a card, and one of 20% at about 1.16. Without the
// model (no list told, or DrawsReadOwnLibrary off) the factor is 1.
//
// Only the bot's own list and its own visible cards are read; nothing of
// another seat reaches the share (ADR 0247 §1–3).
//
// It is off in DefaultConfig: over 480 head-to-head games it changed no
// result beyond noise, and no strength-suite position
// (docs/bot-measurements/8803-drawn-cards-read-the-library.md).

// drawnCardShare is the factor on Weights.Hand for the n cards the bot is
// about to draw from its own library.
func (p *Policy) drawnCardShare(st *state, n float64) float64 {
	if !p.cfg.DrawnCardsReadLibrary || st == nil || st.ownLib == nil || n <= 0 || st.w.Hand <= 0 {
		return 1
	}
	k := max(int(math.Ceil(n)), 1)
	var lands float64
	if st.ownLib.known != nil {
		lands = st.ownLib.landsInNext(k)
	} else {
		lands = st.ownLib.landShare() * float64(k)
	}
	share := min(max(lands/float64(k), 0), 1)
	a := st.landWantedValue(p.cfg, st.manaSources()) / st.w.Hand
	base := 1 - drawnLandShare + drawnLandShare*a
	if base <= 0 {
		return 1
	}
	return ((1 - share) + share*a) / base
}
