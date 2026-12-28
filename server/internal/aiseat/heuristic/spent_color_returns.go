package heuristic

import (
	"cmp"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// spent_color_returns.go is Config.ReturnReadsSpentColor (#8937).
//
// Torrent of Souls ({4}{B/R}) returns "up to one target creature card from
// your graveyard to the battlefield if {B} was spent to cast this spell".
// Which colour pays the hybrid is settled at payment, after the bot has
// priced the cast, so a bare Reanimates would credit the return when red
// pays: stronger than printed. It declares the return with
// ReturnTerms.SpentColor "B", which a reader that knows no terms does not
// count.
//
// The heuristic counts it only where black can pay. Its own cards keep the
// declaration only while an untapped permanent it controls that makes the
// colour, or floating mana of it, can pay now; then the cast credits the
// pick as a plain return's, and the plans around a return (searches,
// discards, fuel, tutors) count it. Autotap already prefers a plan whose
// mana is the colours such a spell reads (Spec.WantsColors,
// autotap_wish.go), so with such a source the hybrid is paid with it.
// Without one the card reads as undeclared, as it did before #8937. An
// opponent's card keeps it while that opponent controls any permanent
// that makes the colour.
//
// Off, every such declaration is taken off the view: the card reads as
// one that declares no return, as before #8937.

// withSpentColorReturns is v with each return that needs a colour spent
// taken off the cards whose controller can't spend that colour, the bot's
// (seat me) now, and off every card when on is false.
func withSpentColorReturns(v protocol.GameView, me string, on bool) protocol.GameView {
	if !viewHasSpentColorReturn(&v) {
		return v
	}
	makes := map[string]map[string]bool{}
	add := func(seat, color string) {
		if makes[seat] == nil {
			makes[seat] = map[string]bool{}
		}
		makes[seat][color] = true
	}
	for i := range v.Battlefield.Cards {
		c := &v.Battlefield.Cards[i]
		if c.Controller == me && c.Tapped {
			continue
		}
		for k := range producedColors(c) {
			add(c.Controller, k)
		}
	}
	for i := range v.Seats {
		if s := &v.Seats[i]; s.ID == me {
			for _, run := range s.ManaPool {
				if run.Count > 0 && len(run.Restrictions) == 0 {
					add(me, run.Color)
				}
			}
		}
	}
	return withoutReturnTermsWhere(v, func(c *protocol.CardView, rt *protocol.ReturnTermsView) bool {
		if rt.SpentColor == "" {
			return false
		}
		return !on || !makes[cmp.Or(c.Controller, c.Owner)][rt.SpentColor]
	})
}

// viewHasSpentColorReturn reports whether any card in v declares a return
// that needs a colour spent, so a view with none is left as it is.
func viewHasSpentColorReturn(v *protocol.GameView) bool {
	has := func(cards []protocol.CardView) bool {
		for i := range cards {
			if rt := purposeReturnTerms(cards[i].Purpose); rt != nil && rt.SpentColor != "" {
				return true
			}
		}
		return false
	}
	if has(v.Battlefield.Cards) || has(v.Stack.Cards) || has(v.Exile.Cards) {
		return true
	}
	for i := range v.Seats {
		s := &v.Seats[i]
		if has(s.Hand.Cards) || has(s.Command.Cards) || has(s.Graveyard.Cards) || has(s.Library.Cards) {
			return true
		}
	}
	for i := range v.PendingChoices {
		if has(v.PendingChoices[i].Options) {
			return true
		}
	}
	return false
}
