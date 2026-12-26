package heuristic

import (
	"math"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// discard_color_gap.go is Config.DiscardColorGapWeighs (#7242, #3615's
// judged-9f30b188-1068-s3): Miasmic Mummy's discard threw Leaping Ambush,
// a castable {G}, and kept Storm of Memories ({2}{R}{R}{R}) with one red
// source. manaShort took the larger of the generic gap (two mana) and the
// colour gap (two red sources) and called Storm two short, the same as a
// five-drop of the bot's colours: 5 × 0.6² = 1.80 against the Ambush's
// 1.00.
//
// The two gaps do not close at the same speed. Any land drop closes a
// generic gap; only a land of the colour closes a colour gap, and in a
// two- or three-colour deck that is about one land in two. So each
// coloured source the card is short counts as two land drops once it is
// two or more sources short, and the card's distance is the larger of
// that and its generic gap: Storm is four short (0.65), Goldspan Dragon
// ({3}{R}{R}, one red source short and two mana short) is still two.

// colorGapRate is how many land drops one missing coloured source counts
// as, once the card is colorGapFar or more coloured sources short. One
// source short is left as it was: a two-colour card with one of its
// colours missing is a land drop away more often than not, and the
// discard prices of the rest of the hand were tuned on that.
const (
	colorGapRate = 2
	colorGapFar  = 2
)

// colorGapKeep is the share of its keep value a hand card keeps for its
// colour gap: one, unless it is colorGapFar or more coloured sources
// short (color_short.go's one-pip-per-source count, so it needs
// ShortPaysPipsOnce too), when the gap is priced at colorGapRate land
// drops a source in place of the distance manaShort already charged.
// One with the switch off, and for a card not in the bot's hand: a
// library or graveyard pick (Entomb, Forbidden Alchemy) prices what the
// card does there, not how soon the hand casts it.
//
// It is applied to the card's own keep value in a discard
// (nonlandKeepValue), not inside spellKeepValue, whose difference with
// and without a land is what a land in hand is worth (landKeepValue):
// a land of the missing colour is priced as it was.
func (st *state) colorGapKeep(cfg Config, c *protocol.CardView) float64 {
	if !cfg.DiscardColorGapWeighs || !cfg.ShortPaysPipsOnce || c == nil || isLand(c) || !st.inHand(c.InstanceID) {
		return 1
	}
	gap := st.colorGap(c, "")
	if gap < colorGapFar {
		return 1
	}
	short := st.manaShort(cfg, c, st.manaSources(), "")
	if extra := colorGapRate*gap - short; extra > 0 {
		return math.Pow(cfg.DistanceDiscount, float64(extra))
	}
	return 1
}
