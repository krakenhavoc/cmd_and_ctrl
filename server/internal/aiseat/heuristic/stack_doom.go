package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// stack_doom.go is what the stack already does to a permanent before
// the bot adds removal of its own (Config.PriceStackDoom).
//
// A removal spell is priced by the permanent it takes, which is right
// on an empty stack and wrong on top of somebody else's Lightning Bolt
// at the same creature: the first Bolt already takes it, and the second
// takes nothing but a card from the hand that cast it. In a four-seat
// game that is the common case, not the corner: one seat casts removal
// at the biggest threat and every other seat holding removal is offered
// the same target, priced the same way, while it is still on the stack.
// The baseline arena for #3615 saw it in two of three logged games.
//
// A pending item counts against a target when a seat other than the
// target's controller controls it and its declared entry for that pick
// is damage or an exile, or (PriceStackRemoval) it is an instant or a
// sorcery that declares it removes and its pick declares nothing else. Damage is summed over every such item, so two
// Bolts already at a 4/4 doom it and a third is a waste, and one Bolt
// at it leaves a Shock that finishes it priced as the kill it now is.
// A countered spell or a fizzle would leave the permanent where it was,
// and nothing on the wire says one is coming, so this bets on the
// stack resolving, as the bot's other stack reads do.

// stackHarm is what the items on the stack would do to permanent c.
type stackHarm struct {
	// damage is the declared damage the pending items deal to c.
	damage int
	// exiled is true when an item exiles c.
	exiled bool
	// removed is true when an instant or a sorcery that declares it
	// removes (AnswerRemove) picks c with nothing else declared for the
	// pick (Config.PriceStackRemoval).
	removed bool
	// source is the first damaging item's source, for the kill test's
	// protection and deathtouch reads.
	source *protocol.CardView
}

// stackHarmTo sums the pending items that target c from a seat other
// than c's controller. ok is false when there are none. With removals
// (Config.PriceStackRemoval) a declared removal's plain pick counts too.
//
// With abilities (Config.AbilitiesOnStack) a pending activated ability's
// declared damage or exile pick counts too (own_stack.go).
func (st *state) stackHarmTo(c *protocol.CardView, removals, abilities bool) (stackHarm, bool) {
	return st.stackHarmToBesides(c, removals, abilities, "")
}

// stackHarmToBesides is stackHarmTo without the spell whose card is
// except (#6717: what the stack does to a target if one spell at it is
// countered). An empty except leaves none out.
func (st *state) stackHarmToBesides(c *protocol.CardView, removals, abilities bool, except string) (stackHarm, bool) {
	var h stackHarm
	found := false
	if c == nil {
		return h, false
	}
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.Controller == c.Controller || (except != "" && it.SourceCardID == except) {
			continue
		}
		var card *protocol.CardView
		var row *protocol.ActivatedAbilityView
		switch {
		case it.Kind == "spell":
			card = st.stack[it.SourceCardID]
		case it.Kind == "activated" && abilities:
			// own_stack.go: an activation's declared pick (#6750).
			card, row = st.stackItemRow(it)
		}
		if card == nil {
			continue
		}
		for _, ref := range it.Targets {
			if ref.ID != c.InstanceID {
				continue
			}
			var e *protocol.TargetPurposeView
			if row != nil {
				e = rowTargetEntry(row, ref.Slot)
			} else {
				cp := castParams{AlternativeCost: it.AltCost, Modes: it.Modes}
				e = castEntryFor(card, cp, targetRef{Slot: ref.Slot, Mode: ref.Mode})
			}
			if row != nil && e == nil {
				continue
			}
			if removals && plainPick(e) && declaresRemoval(card) && !hasKeyword(c, "indestructible") {
				h.removed, found = true, true
				continue
			}
			if e == nil {
				continue
			}
			switch {
			case e.Exiles:
				h.exiled, found = true, true
			case e.Damage > 0 && !e.DamageIsX:
				h.damage += e.Damage
				if h.source == nil {
					h.source = card
				}
				found = true
			}
		}
	}
	return h, found
}

// doomedOnStack reports whether the stack already removes permanent c:
// an exile, damage enough to kill it, or with removals a declared
// removal's pick.
func (st *state) doomedOnStack(c *protocol.CardView, removals, abilities bool) bool {
	h, ok := st.stackHarmTo(c, removals, abilities)
	if !ok {
		return false
	}
	if h.exiled || h.removed {
		return true
	}
	return isCreature(c) && damageKills(h.source, c, h.damage)
}

// declaresRemoval reports whether a spell card on the stack is an
// instant or a sorcery whose own purpose declares AnswerRemove: Doom
// Blade, Anguished Unmaking, Beast Within (#3615, PriceStackRemoval).
// The pass-5 logs had the bot cast Anguished Unmaking, Doom Blade and
// Beast Within at one Thunderfoot Baloth, each while the one before was
// still on the stack, because only a declared damage or exile entry was
// read as removal. A pick its entry declares something for (damage, a
// pump) is read by the entry instead, and an indestructible permanent
// is not counted removed, since the spell may only destroy it.
func declaresRemoval(c *protocol.CardView) bool {
	if c == nil || isPermanentSpell(c) || c.Purpose == nil || c.Purpose.Answers == nil {
		return false
	}
	for _, a := range *c.Purpose.Answers {
		if a == "remove" {
			return true
		}
	}
	return false
}
