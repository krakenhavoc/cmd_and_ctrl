package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// decking_mill.go is #7655's Config.PriceDeckingMills and
// Config.DeckingMillBeforeMain: a mill that takes an opponent's last card
// is a kill.
//
// Folio of Fancies' "Each opponent mills cards equal to the number of cards
// in their hand" took the flat activation price whoever it milled. In
// judged-51f47ea7-3285-s1 an opponent held 21 cards with 18 left in their
// library: the mill empties it, and they lose at their next draw (CR 704.5b).
//
// The card or row declares how many cards each opponent mills
// (PurposeView.EachOpponentMills, or EachOpponentMillsCounted for a count),
// and each live opponent whose whole library that takes adds LethalBonus,
// what every other kill is worth. Any other amount adds nothing: the milled
// cards are random, so the opponent's next draw is as good as before
// (mill_plan.go), and the move keeps the price it had.
//
// ActivationsWaitForMain holds an activation with a mana cost in the bot's
// own upkeep and draw step, because the main phase has a use for the mana
// and the activation is still on offer there. A mill that decks an opponent
// is exempt under DeckingMillBeforeMain. The gate's rule is that a move
// before the main phase has to beat the best main-phase use of its mana
// (waitmain.go), and only another kill beats this one. Waiting gains
// nothing, while the opponents get two more rounds of priority to spend the
// hand a counted mill reads or to remove its source. An ordinary mill
// waits as before.
//
// Not read: a replacement of the mill (Bruvac, an opponent's Rest in
// Peace), a graveyard that shuffles back (Kozilek, Butcher of Truth), or an
// effect that stops the draw or the loss.

// eachOpponentMills is how many cards pv makes seat mill.
func (st *state) eachOpponentMills(pv *protocol.PurposeView, seat *protocol.PlayerView) int {
	switch pv.EachOpponentMillsCounted {
	case "cards_in_their_hand":
		return seat.Hand.Count
	case "cards_in_your_hand":
		if st.seat != nil {
			return st.seat.Hand.Count
		}
	}
	return pv.EachOpponentMills
}

// deckingMillValue is LethalBonus for each live opponent whose library pv
// empties, and the move's reason for it.
func (p *Policy) deckingMillValue(st *state, pv *protocol.PurposeView) (float64, string) {
	if !p.cfg.PriceDeckingMills || pv == nil || st.view == nil ||
		(pv.EachOpponentMills <= 0 && pv.EachOpponentMillsCounted == "") {
		return 0, ""
	}
	v, why := 0.0, ""
	for i := range st.view.Seats {
		s := &st.view.Seats[i]
		if e := st.evals[s.ID]; s.ID == st.me || e == nil || e.Eliminated {
			continue
		}
		// An empty library is lost at the next draw already.
		if s.Library.Count > 0 && st.eachOpponentMills(pv, s) >= s.Library.Count {
			v += p.cfg.LethalBonus
			why += " (mills " + s.Name + "'s whole library)"
		}
	}
	return v, why
}

// castDecks is deckingMillValue over what a cast declares.
func (p *Policy) castDecks(st *state, card *protocol.CardView, cp castParams) (float64, string) {
	v, why := 0.0, ""
	for _, pv := range castPurposeViews(card, cp) {
		dv, w := p.deckingMillValue(st, pv)
		v, why = v+dv, why+w
	}
	return v, why
}

// deckingMillNow reports whether m is an activation of the bot's own that
// decks an opponent, which does not wait for the main phase.
func (p *Policy) deckingMillNow(st *state, m legal.Move) bool {
	if !p.cfg.DeckingMillBeforeMain || m.Kind != legal.KindActivate {
		return false
	}
	ap := decode[activateParams](m.Params)
	src := st.bf[ap.SourceCardID]
	if src == nil || src.Controller != st.me {
		return false
	}
	v, _ := p.deckingMillValue(st, rowPurpose(src, ap.AbilityIndex))
	return v > 0
}
