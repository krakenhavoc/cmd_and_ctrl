package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// shuffle_known_top.go is Config.ShuffleReadsKnownTop (#9776, ADR 0247
// §2, the #8362 look-ahead series): a move that searches the bot's own
// library and shuffles it gives up the top card the bot knows.
//
// Oracle of Mul Daya and Courser of Kruphix show the bot its top card, and
// so do a scry or an explore that kept a card there. Every shuffle was
// priced as if the top were unknown. In look19's curated seed 1190002,
// turn 5, Oracle showed Avenger of Zendikar, and the bot cast Sakura-Tribe
// Elder and sacrificed it at once (+0.90 against a pass at 0). The
// shuffle sent Avenger away, and Tatyova's landfall drew Hour of Promise
// in its place. In seed 1190005 Solemn Simulacrum's search shuffled away
// Overrun for a twelfth land.
//
// With the switch, such a move is charged what the known top is worth as
// the next draw (topWorth, drawValue) less what a random card of the
// library is (libraryMean): the comparison ordered_top_shuffle.go makes
// for Ponder's "may shuffle" (#7410). A top worse than the library's
// average is a credit, so a dead land at 27 lands is shuffled away.
//
// A move shuffles the library when it is:
//
//   - an activation of the bot's own whose row searches "your library"
//     and then shuffles (a fetch, Evolving Wilds, Sakura-Tribe Elder, a
//     planeswalker's search);
//   - a cast of a spell whose purpose declares searches_library
//     (Cultivate, Harrow);
//   - the accept of the bot's own optional search ("Solemn Simulacrum —
//     search for a basic land?"), whose decline no longer shuffles
//     (#4134).
//
// Only the seat's own view is read: the top card is shown to it, and a
// random card is priced from the cards seen out of its library.

// ownKnownTop is the top card of the bot's library when its view shows
// it, or nil. Nothing is read while the bot handles its library (a
// search, a scry, a look), when the cards on show are about to move.
func (st *state) ownKnownTop() *protocol.CardView {
	if st.view == nil || st.seat == nil {
		return nil
	}
	cards := st.seat.Library.Cards
	if len(cards) == 0 || len(cards) != st.seat.Library.Count {
		return nil
	}
	for i := range st.view.PendingChoices {
		if ch := &st.view.PendingChoices[i]; ch.Chooser == st.me && libraryHandled[ch.Kind] {
			return nil
		}
	}
	// The last card of a library is its top.
	c := &cards[len(cards)-1]
	if !c.KnownByYou || c.Name == "" || c.Owner != st.me {
		return nil
	}
	return c
}

// shufflesOwnLibrary reports whether m searches the bot's own library and
// shuffles it.
func (st *state) shufflesOwnLibrary(m legal.Move) bool {
	switch m.Kind {
	case legal.KindActivate:
		ap := decode[activateParams](m.Params)
		src := st.bf[ap.SourceCardID]
		row := rowAt(src, ap.AbilityIndex)
		if src == nil || row == nil || src.Controller != st.me {
			return false
		}
		label := strings.ToLower(row.Label)
		return strings.Contains(label, "search your library") && strings.Contains(label, "shuffle")
	case legal.KindCast:
		card := st.castCard(decode[castParams](m.Params))
		return card != nil && card.Purpose != nil && card.Purpose.SearchesLibrary
	case legal.KindChoice:
		cp := decode[choiceParams](m.Params)
		ch := st.choices[cp.ChoiceID]
		if ch == nil || ch.Kind != choiceConfirm || ch.Chooser != st.me || cp.Apply == nil || !*cp.Apply {
			return false
		}
		if src := st.bf[ch.Source]; src == nil || src.Controller != st.me {
			return false
		}
		reason := strings.ToLower(ch.Reason)
		return strings.HasSuffix(reason, "?") && strings.Contains(reason, " — search for ")
	}
	return false
}

// shuffledTopCost is what m costs by shuffling away the top card the bot
// knows: the card's worth as its next draw less a random card's, negative
// for a top worse than the library's average. ok is false when m does not
// shuffle the bot's library, the bot does not know its top, or the switch
// is off.
func (p *Policy) shuffledTopCost(st *state, m legal.Move) (cost float64, top *protocol.CardView, ok bool) {
	if !p.cfg.ShuffleReadsKnownTop {
		return 0, nil, false
	}
	top = st.ownKnownTop()
	if top == nil || !st.shufflesOwnLibrary(m) {
		return 0, nil, false
	}
	fresh := *top
	fresh.Tapped, fresh.SummoningSick, fresh.Restrictions = false, false, nil
	return st.topWorth(p.cfg, st.me, &fresh) - p.libraryMean(st, st.me), top, true
}

// chargeShuffledTop takes shuffledTopCost off v.
func (p *Policy) chargeShuffledTop(st *state, m legal.Move, v float64, reason string) (float64, string) {
	cost, top, ok := p.shuffledTopCost(st, m)
	if !ok || cost == 0 {
		return v, reason
	}
	if cost > 0 {
		return v - cost, reason + " (shuffles away " + top.Name + " on top)"
	}
	return v - cost, reason + " (shuffles away " + top.Name + ", a poor draw, from the top)"
}
