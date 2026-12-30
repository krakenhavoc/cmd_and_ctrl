package heuristic

import (
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// discard_uncastable.go is #7242's Config.DiscardSeesUncastable: what a
// card in hand is worth to keep reads two more reasons it can't be cast
// to any use, both already on the view.
//
//   - {C} can be paid only with colourless mana (CR 107.4c), and
//     manaShort counted it as generic mana. On two Islands and two
//     Swamps the bot kept Eldrazi Confluence ({2}{C}{C}) and discarded
//     its only land (judged-520d49c6-507-s1). A {C} pip is now a gap
//     like a colour's: the pips less the colourless mana the bot's
//     sources and the lands in its hand make.
//   - A spell that draws more cards than its library holds loses the
//     bot the game (CR 704.5b): Shamanic Revelation with 32 creatures
//     and 28 cards of library was kept over Counterspell
//     (judged-e772f1dc-2289-s3). It is a dead card, kept at nothing.
//     Only an instant or a sorcery is read: its draw is the spell, not a
//     trigger the bot may be able to decline.

// decksItsCaster reports that hand card c is an instant or a sorcery
// whose declared draw is more cards than the bot's library holds.
func (st *state) decksItsCaster(cfg Config, c *protocol.CardView) bool {
	if !cfg.DiscardSeesUncastable || c == nil || !(isType(c, "instant") || isType(c, "sorcery")) ||
		st.seat == nil || st.seat.Library.Kind != "library" || cantLoseTo(st.seat, "empty_draw") {
		return false
	}
	ps := cardPurpose(c)
	// A pile split's cards are revealed, not drawn, and X is the bot's to
	// choose.
	ps.pileSplit = 0
	return st.drawnCards(ps, 0, false) > float64(st.seat.Library.Count)
}

// colorlessShort is how many of c's {C} pips the bot's sources and the
// lands in its hand, leaving out `without` and c itself, can't pay.
func (st *state) colorlessShort(cfg Config, c *protocol.CardView, without string) int {
	if !cfg.DiscardSeesUncastable {
		return 0
	}
	need := strings.Count(c.ManaCost, "{C}")
	if need == 0 {
		return 0
	}
	for _, b := range st.bfCards() {
		if b.Controller == st.me {
			need -= colorlessMade(b)
		}
	}
	hand := st.seatHand()
	for i := range hand {
		h := &hand[i]
		if isLand(h) && h.InstanceID != c.InstanceID && h.InstanceID != without {
			need -= colorlessMade(h)
		}
	}
	return max(need, 0)
}

// colorlessMade is the most colourless mana one repeatable mana ability
// of c makes. An ability whose output the view leaves out (Urza's Tower)
// counts as one, unless the view names the colours it picks from and {C}
// is not among them: an unread source must not make a card look uncastable.
func colorlessMade(c *protocol.CardView) int {
	best := 0
	for i := range c.ManaAbilities {
		ab := &c.ManaAbilities[i]
		if !ab.TapCost || ab.SacrificeCost || ab.ExileSelf || ab.AddsNoMana {
			continue
		}
		n := strings.Count(ab.Produced, "{C}")
		if ab.Produced == "" && (len(ab.ColorOptions) == 0 || slices.ContainsFunc(ab.ColorOptions,
			func(opts []string) bool { return slices.Contains(opts, "C") })) {
			n = 1
		}
		best = max(best, n)
	}
	return best
}
