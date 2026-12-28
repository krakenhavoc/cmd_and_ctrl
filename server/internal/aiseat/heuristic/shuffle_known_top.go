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
// for Ponder's "may shuffle" (#7410).
//
// A shuffle's charge is capped at a card in hand (Weights.Hand). The top
// is the next draw, not a card lost: whatever it is, a card takes its
// place, and a fetch the bot needs for mana now should not wait behind
// drawValue's price of a seven-drop (Benthic Anomaly at 9). An exile's is
// not capped: Forge's row gains nothing but a look at another card, and
// holding it costs nothing, since the bot draws the top card at its next
// draw step.
//
// A top worse than the library's average is no credit. drawValue misprices
// some cards low (Black Market Connections, an enchantment with no
// declared purpose, reads as a poor draw), and a credit then took Forge's
// exile ahead of casting Eternal Witness in the strength suite's
// judged-282389fa-2543-s1. A move that shuffles or exiles a poor top is
// priced as before.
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
// Config.ExileTopReadsKnownTop (#9816) prices Mystic Forge's "{T}, Pay 1
// life: Exile the top card of your library." the same way. It was a flat
// +0.73 whatever the card, so in look19's m3c seed 1190002 the bot paid 1
// life at 13 to exile Eternal Witness, the draw Forge showed it. An
// activation of the bot's own whose row exiles the top card of its
// library, with no "play", "cast" or "hand" in its text, replaces the top
// with a random card, as a shuffle does.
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

// exilesOwnTop reports whether m is an activation of the bot's own that
// exiles the top card of its library and gives no way to play it.
func (st *state) exilesOwnTop(m legal.Move) bool {
	if m.Kind != legal.KindActivate {
		return false
	}
	ap := decode[activateParams](m.Params)
	src := st.bf[ap.SourceCardID]
	row := rowAt(src, ap.AbilityIndex)
	if src == nil || row == nil || src.Controller != st.me {
		return false
	}
	label := strings.ToLower(row.Label)
	if !strings.Contains(label, "exile the top card of your library") {
		return false
	}
	for _, w := range []string{"play", "cast", "hand"} {
		if strings.Contains(label, w) {
			return false
		}
	}
	return true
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

// shuffledTopCost is what m costs by shuffling away or exiling the top
// card the bot knows: the card's worth as its next draw less a random
// card's, never below 0, and a shuffle's at most a card in hand. verb says
// which. ok is false when m does neither, the bot does not know its top,
// or the switch for it is off.
func (p *Policy) shuffledTopCost(st *state, m legal.Move) (cost float64, top *protocol.CardView, verb string, ok bool) {
	if !p.cfg.ShuffleReadsKnownTop && !p.cfg.ExileTopReadsKnownTop {
		return 0, nil, "", false
	}
	top = st.ownKnownTop()
	if top == nil {
		return 0, nil, "", false
	}
	switch {
	case p.cfg.ShuffleReadsKnownTop && st.shufflesOwnLibrary(m):
		verb = "shuffles away"
	case p.cfg.ExileTopReadsKnownTop && st.exilesOwnTop(m):
		verb = "exiles"
	default:
		return 0, nil, "", false
	}
	fresh := *top
	fresh.Tapped, fresh.SummoningSick, fresh.Restrictions = false, false, nil
	cost = st.topWorth(p.cfg, st.me, &fresh) - p.libraryMean(st, st.me)
	cost = max(cost, 0)
	if verb == "shuffles away" {
		cost = min(cost, st.w.Hand)
	}
	return cost, top, verb, true
}

// chargeShuffledTop takes shuffledTopCost off v.
func (p *Policy) chargeShuffledTop(st *state, m legal.Move, v float64, reason string) (float64, string) {
	cost, top, verb, ok := p.shuffledTopCost(st, m)
	if !ok || cost == 0 {
		return v, reason
	}
	return v - cost, reason + " (" + verb + " " + top.Name + " on top)"
}
