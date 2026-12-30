package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// known_top_draw.go is Config.OneDrawReadsKnownTop (#9263, ADR 0247
// amendment 6): an opponent's next draw, when its view shows it.
//
// Under "play with the top card of your library revealed" (Courser of
// Kruphix, Oracle of Mul Daya) every seat sees that library's top card
// where it sits (CR 401.5), and the view sends it as the one card of that
// library's zone, marked LibraryTop. It is the card that seat draws next.
// The one-draw estimates (oneDrawLethalChance, oneDrawPumpChance,
// oneDrawLoopChance) counted that draw as an unseen card at a base rate.
// With the switch on they read it:
//
//   - a top that finishes the swing, or is the missing loop half, counts
//     as a card the bot has seen in that hand (counterKnownShare);
//   - a top that does not leaves only the unseen hand to find the card,
//     so the draw is taken out of the base-rate count.
//
// Only the marked card is read. A library card without the mark, which
// no real view carries but a test or a doctored view may, is hidden
// information and never reaches the estimate (known_top_draw_internal_test.go).

// oneDrawKnownTop is the top card of opposing seat pv's library that its
// view marks LibraryTop, or nil: always nil with the switch off.
func (st *state) oneDrawKnownTop(pv *protocol.PlayerView) *protocol.CardView {
	if !st.knownTopDraw || pv == nil || pv.ID == st.me || pv.Library.Count <= 0 {
		return nil
	}
	cards := pv.Library.Cards
	if len(cards) == 0 {
		return nil
	}
	top := &cards[len(cards)-1]
	if !top.LibraryTop || !top.KnownByYou || top.Name == "" {
		return nil
	}
	return top
}
