package heuristic

import (
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// idle_return.go is #6655's Config.ChargeIdleReturns: a permanent whose
// enters trigger returns a card from the bot's graveyard is worth less
// cast while there is no such card.
//
// Eternal Witness's "return target card from your graveyard to your hand"
// was priced as a live row whatever the graveyard held, so with an empty
// one the bot cast the Witness for a 2/1 body over Three Visits
// (judged-c5e5ca43-668-s1), and the card it would have returned later was
// gone. The card declares what its trigger returns
// (Purpose.EntersReturnsToHand). With none of it in the bot's graveyard
// the trigger is removed from the stack (CR 603.3d), so the cast is worth
// less by the row's own value and by the card the trigger would return on
// a later turn, discounted one turn (handTurnDiscount).
//
// It is a charge, not a refusal: with nothing better to do with the mana
// a body worth playing is still cast. A commander is not charged. It
// belongs on the battlefield on curve, and can be cast again.

// idleReturnCost is what casting c now gives up when its enters trigger
// has nothing to return, 0 for every other card.
func (p *Policy) idleReturnCost(st *state, c *protocol.CardView) float64 {
	if r := p.idleReanimationCost(st, c); r > 0 {
		return r
	}
	if !p.cfg.ChargeIdleReturns || c == nil || c.Purpose == nil || c.Purpose.EntersReturnsToHand == "" ||
		c.Unimplemented || c.IsCommander || st.seat == nil {
		return 0
	}
	for i := range st.seat.Graveyard.Cards {
		if returnsKind(c.Purpose.EntersReturnsToHand, &st.seat.Graveyard.Cards[i]) {
			return 0
		}
	}
	row := st.w.RowTriggered
	if isCreature(c) {
		row *= st.w.SickCreature // as resolvedValueFor priced it
	}
	return row + handTurnDiscount*st.w.Hand
}

// returnsKind reports whether a graveyard card is one of the
// comma-separated types an EntersReturnsToHand clause names.
func returnsKind(kinds string, c *protocol.CardView) bool {
	return slices.ContainsFunc(strings.Split(kinds, ","), func(kind string) bool {
		switch kind {
		case "card":
			return true
		case "permanent":
			return !isType(c, "instant") && !isType(c, "sorcery")
		}
		return isType(c, kind)
	})
}

// #8547 (Config.ChargeIdleReanimations): Necromancy declares
// `enters_reanimates: creature` and `enters_reanimates_any_graveyard`,
// and its return was priced by the best creature card in every graveyard
// (enter_reanimate.go). With none in any of them the return was 0, the
// cast was the bare enchantment's +0.90, and that beat passing on seeds
// 19400002, 19400011 and 19400007, though the trigger has no target and
// is removed (CR 603.3d). A noncreature card whose value is its enters
// reanimation is then charged its body, which does nothing, and the card
// it would return on a later turn, discounted one turn, as an Eternal
// Witness with an empty graveyard is. A creature (Phyrexian Delver) keeps
// its body and is left to ChargeIdleReturns' kin.

// idleReanimationCost is what casting c now gives up when c is a
// noncreature card whose declared enters reanimation has no card to take
// in any graveyard it reads, 0 for every other card.
func (p *Policy) idleReanimationCost(st *state, c *protocol.CardView) float64 {
	if !p.cfg.ChargeIdleReanimations || c == nil || c.Purpose == nil || c.Purpose.EntersReanimates == "" ||
		c.Unimplemented || c.IsCommander || st.seat == nil || isCreature(c) || !isPermanentSpell(c) {
		return 0
	}
	yards := []*protocol.ZoneView{&st.seat.Graveyard}
	if c.Purpose.EntersReanimatesAnyGraveyard {
		yards = yards[:0]
		for i := range st.view.Seats {
			yards = append(yards, &st.view.Seats[i].Graveyard)
		}
	}
	for _, yard := range yards {
		for i := range yard.Cards {
			if g := &yard.Cards[i]; g.InstanceID != c.InstanceID && returnsKind(c.Purpose.EntersReanimates, g) {
				return 0
			}
		}
	}
	return st.w.permanentValue(c) + handTurnDiscount*st.w.Hand
}
