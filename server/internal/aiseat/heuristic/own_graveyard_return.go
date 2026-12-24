package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// own_graveyard_return.go is Config.OwnReturnReadsGraveyard (#7709): a
// spell that returns every card of a class from its controller's
// graveyard does nothing when that graveyard holds none.
//
// Redress Fate ("Return all artifact and enchantment cards from your
// graveyard to the battlefield", miracle {3}{W}) declared only a
// generic value, so the cast took the flat cast price whatever the
// graveyard held. In judged51's judged-e37f6b36-659-s3 (seed 7830506,
// round 4) the bot drew it with an empty graveyard, revealed it and cast
// it for its miracle cost: four mana in its draw step for nothing, and
// the deck's late mass return gone. The card now declares
// ReturnsOwnGraveyard (the class it returns). With the switch on and no
// card of that class in the bot's graveyard, the cast is priced at
// emptyReturnValue, below passing, and a miracle reveal of such a card
// is declined, as a "you may" whose yes does nothing is. With one card
// to return or more the spell is priced as before.

// emptyReturnValue is the price of casting a graveyard return with
// nothing in the graveyard to return: below passing, as a float of the
// mana spent on it is.
const emptyReturnValue = -0.5

// ownReturnEmpty reports whether c declares a return of its
// controller's graveyard and the bot's graveyard holds no card it would
// return (Config.OwnReturnReadsGraveyard).
func (st *state) ownReturnEmpty(cfg Config, c *protocol.CardView) bool {
	if !cfg.OwnReturnReadsGraveyard || c == nil || c.Unimplemented || c.Purpose == nil || c.Purpose.ReturnsOwnGraveyard == "" || st.seat == nil {
		return false
	}
	for i := range st.seat.Graveyard.Cards {
		if sweepMatches(&st.seat.Graveyard.Cards[i], c.Purpose.ReturnsOwnGraveyard) {
			return false
		}
	}
	return true
}

// miracleRevealReturnsNothing reports whether ch asks to reveal a card
// of the bot's hand for its miracle cost ("Reveal Redress Fate for its
// miracle cost {3}{W}?", game/miracle.go; the choice's source is the
// card) whose cast would return nothing from the bot's graveyard.
func (p *Policy) miracleRevealReturnsNothing(st *state, ch *protocol.PendingChoiceView) bool {
	if !p.cfg.OwnReturnReadsGraveyard || ch == nil || st.seat == nil || !strings.Contains(ch.Reason, " for its miracle cost ") {
		return false
	}
	for i := range st.seat.Hand.Cards {
		if c := &st.seat.Hand.Cards[i]; c.InstanceID == ch.Source {
			return st.ownReturnEmpty(p.cfg, c)
		}
	}
	return false
}
