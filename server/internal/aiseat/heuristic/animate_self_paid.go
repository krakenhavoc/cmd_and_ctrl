package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// animate_self_paid.go is #7632's Config.AnimateNeedsUntapped: a mana source
// that makes itself a creature until end of turn is not activated when it
// would be a tapped creature.
//
// Such a row carried the flat ActivateBase whatever paid for it. In
// judged-8055d270-2764-s3 the bot had two Swamps and Cactus Preserve untapped
// and paid the Preserve's {3} with all three: a 5/5 that is tapped can
// neither attack nor block, and the mana that would have cast Mind Stone was
// gone. The same holds for a manland or a Keyrune that is already tapped.
//
// With the switch on, the row is priced below passing when its source is
// tapped, or when the bot's other mana cannot pay its cost, so that the
// source's own mana has to. It also keeps no mana from an idle rock
// (rockLeavesInstants), which counts the activations on offer.
//
// Only a row that declares `animate`, names no target, ends with the turn and
// puts no counter (Crawling Barrens' stay) is read this way.

// tappedAnimateDeclined prices an animation that leaves a tapped creature:
// below passing in every window.
const tappedAnimateDeclined = -1.0

// animatesTapped reports whether m makes its own source, a mana source of the
// bot's, a creature that is or has to be tapped.
func (p *Policy) animatesTapped(st *state, m legal.Move) bool {
	if !p.cfg.AnimateNeedsUntapped || m.Kind != legal.KindActivate {
		return false
	}
	ap := decode[activateParams](m.Params)
	src := st.bf[ap.SourceCardID]
	row := rowAt(src, ap.AbilityIndex)
	if src == nil || src.Controller != st.me || isCreature(src) || len(ap.Targets) > 0 || !animatesItselfThisTurn(row) {
		return false
	}
	if src.Tapped {
		return true
	}
	if repeatableMana(src) <= 0 {
		return false
	}
	cost := row.ManaCost
	if row.ChargedManaCost != nil {
		cost = *row.ChargedManaCost
	}
	mm := p.manaModel(st)
	if _, ok := payMana(st.manaAvailable(mm), parseManaCost(cost, ap.XValue), nil); !ok {
		// The move is on offer, so the model misreads a source.
		return false
	}
	mm.skip = map[string]bool{src.InstanceID: true}
	_, ok := payMana(st.manaAvailable(mm), parseManaCost(cost, ap.XValue), nil)
	return !ok
}

// animatesItselfThisTurn reports whether row makes its own source a creature
// until end of turn and does nothing that lasts longer. A card in play sends
// no rules text, so the clause is read off the row's label.
func animatesItselfThisTurn(row *protocol.ActivatedAbilityView) bool {
	if row == nil || row.CrewCost > 0 || row.Purpose == nil || !row.Purpose.Declares("animate") {
		return false
	}
	l := strings.ToLower(row.Label)
	return strings.Contains(l, "until end of turn") && strings.Contains(l, " becomes a") &&
		!strings.Contains(l, "target") && !strings.Contains(l, "counter")
}
