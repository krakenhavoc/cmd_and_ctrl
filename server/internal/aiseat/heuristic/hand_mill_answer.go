package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// hand_mill_answer.go is Config.AnswerHandMill (#10318): removing an
// opponent's hand-counted mill is priced by how soon it decks the bot.
//
// Folio of Fancies ("{2}{U}, {T}: Each opponent mills cards equal to the
// number of cards in their hand") takes the bot's hand from its library
// on every one of its controller's turns. Removal aimed at it was priced
// as any artifact's. In data187's seed 18710001 simic-ramp, at library 55
// and hand 9 in round 7, cast Krosan Grip at Rhystic Study (+3.72) over
// the Folio (+2.60). It milled 19 and then the last 7, and simic-ramp was
// out to an empty draw at 23 life in round 10.
//
// The mill takes the bot's hand each round (at most its maximum hand
// size, which cleanup discards to before that opponent's turn), and the
// bot's draw step takes one more. So the mill decks the bot in about
// library / (hand + 1) of its activations. Within symmetricAnswerUrgent
// of them, taking it off is worth what saving the bot's seat is
// (LethalBonus), as #6793's Descent answer prices it, falling off as 1/k
// past them. It is a floor on the permanent's price, so a Folio that is
// worth more for something else keeps that. Off (BaselineConfig and
// `heuristic-without:AnswerHandMill`) it is priced as before.

// handMillThreat is the floor on removing permanent c when it is a live
// opponent's hand-counted mill; zero otherwise.
func (st *state) handMillThreat(cfg Config, c *protocol.CardView) float64 {
	if !cfg.AnswerHandMill || c == nil || st.view == nil || st.seat == nil || !st.isOpponent(c.Controller) {
		return 0
	}
	if e := st.evals[c.Controller]; e == nil || e.Eliminated {
		return 0
	}
	if !handMillRow(c) {
		return 0
	}
	h := st.seat.Hand.Count
	if m := st.seat.MaxHandSize; m >= 0 && h > m {
		h = m
	}
	if h <= 0 {
		return 0
	}
	k := activationsToDeck(st.seat.Library.Count, h)
	return cfg.LethalBonus * min(1, float64(symmetricAnswerUrgent)/float64(k))
}

// activationsToDeck is how many of a hand-counted mill's activations
// empty a library of lib when each round takes a hand of h and the draw
// step one more: at least one.
func activationsToDeck(lib, h int) int {
	per := h + 1
	return max((lib+per-1)/per, 1)
}

// handMillRow reports whether permanent c has an activated ability that
// mills each opponent by the cards in their hand.
func handMillRow(c *protocol.CardView) bool {
	for _, r := range c.AbilityRows {
		if r.Kind == "activated" && r.Purpose != nil && r.Purpose.EachOpponentMillsCounted == "cards_in_their_hand" {
			return true
		}
	}
	return false
}
