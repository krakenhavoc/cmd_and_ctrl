package heuristic

import (
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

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
	// shrink is the toughness the pending items' lasting -1/-1 counters
	// take from c (lasting_shrinks.go, data180).
	shrink int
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
	items := st.view.StackItems
	var pending []protocol.StackItemView
	if st.pendingBatch && abilities {
		// #7025 (spread_triggers.go): an announced batch-mate's picks
		// are on their way onto the stack.
		pending = st.view.PendingTriggers
	}
	for i := range len(items) + len(pending) {
		var it *protocol.StackItemView
		if i < len(items) {
			it = &items[i]
		} else {
			it = &pending[i-len(items)]
		}
		if removals && abilities && st.selfSacrificed(it, c) {
			// #7963 (self_sacrifice_doom.go): its own upkeep trigger
			// sacrifices it (Eldrazi Monument with no creature).
			h.removed, found = true, true
			continue
		}
		if (it.Controller == c.Controller && !st.ownItemDooms(c)) || (except != "" && it.SourceCardID == except) {
			continue
		}
		if st.doomReadsCounters && i < len(items) && st.targetCountered(i) {
			// bot241 (doom_targeted_counter.go): a spell a counter
			// above it takes off the stack does nothing to c.
			continue
		}
		if removals && abilities && st.itemDestroys(it, c) {
			// #7831 (stack_destroy_rows.go): a loyalty or enters destroy.
			h.removed, found = true, true
			continue
		}
		if removals && abilities && st.itemExilesEach(it, c) {
			// #9182 (doomed_twice.go): an enters exile of each opponent's
			// permanent. #9971: not while a ward above it may counter it.
			if !st.eachExileWaitsForWard || i >= len(items) || !st.doomWaits(i) {
				h.removed, found = true, true
			}
			continue
		}
		if removals && abilities && st.itemReflexiveDestroys(it, c) {
			// stack_reflexive_destroy.go: a sacrifice payoff's "when you
			// do, destroy target creature" (Grist's −2).
			h.removed, found = true, true
			continue
		}
		if !slices.ContainsFunc(it.Targets, func(ref protocol.TargetRefView) bool { return ref.ID == c.InstanceID }) {
			// Before the item's own row is looked up: on a wide board
			// most of the stack points at something else (#8623).
			continue
		}
		if removals && abilities && st.activationRemoves(it, c) {
			// #9574 (activated_removal_doom.go): Soul Snare's exile.
			h.removed, found = true, true
			continue
		}
		if removals && abilities && st.bouncesToken(it, c) {
			// #9690 (pending_answers.go): a token returned to hand.
			h.removed, found = true, true
			continue
		}
		var card *protocol.CardView
		var row *protocol.ActivatedAbilityView
		var trig *protocol.PurposeView
		switch {
		case it.Kind == "spell":
			card = st.stack[it.SourceCardID]
		case it.Kind == "activated" && abilities:
			// own_stack.go: an activation's declared pick (#6750).
			card, row = st.stackItemRow(it)
		case it.Kind == "triggered" && abilities:
			// #6771: a trigger's declared pick (an opponent's Oblivion
			// Ring exiling an Acidic Slime).
			card, trig = st.stackItemTrigger(it)
		}
		if card == nil {
			continue
		}
		for _, ref := range it.Targets {
			if ref.ID != c.InstanceID {
				continue
			}
			var e *protocol.TargetPurposeView
			switch {
			case trig != nil:
				e = entryAt(trig, ref.Slot)
				if removals && plainPick(e) && purposeRemoves(trig) {
					// #6771: a trigger that declares it removes (an
					// opponent's Oblivion Ring), by exile, so
					// indestructible does not save the pick.
					if trig.RemovesByExile || !hasKeyword(c, "indestructible") {
						h.removed, found = true, true
					}
					continue
				}
				if e == nil {
					continue
				}
			case row != nil:
				e = rowTargetEntry(row, ref.Slot)
			default:
				cp := castParams{AlternativeCost: it.AltCost, Modes: it.Modes}
				e = castEntryFor(card, cp, targetRef{Slot: ref.Slot, Mode: ref.Mode})
			}
			if row != nil && e == nil {
				continue
			}
			// data70: a removal that declares it exiles takes an
			// indestructible pick too (Anguished Unmaking at Thassa),
			// as #6771's triggered removal already reads.
			if removals && plainPick(e) && declaresRemoval(card) && (st.stackExileKnown && card.Purpose.RemovesByExile || !hasKeyword(c, "indestructible")) {
				h.removed, found = true, true
				continue
			}
			if e == nil {
				continue
			}
			switch {
			case e.Exiles:
				h.exiled, found = true, true
			case lastingShrink(e) != nil:
				// Summed but not found: only lastingShrinkValue reads it,
				// so the other readers' answers stay as they were.
				h.shrink -= lastingShrink(e).Toughness
			case e.Damage > 0 && !e.DamageIsX:
				// #9175, #10289 (doubled_pick.go): with the item's controller's
				// own amplifiers on its one damage event.
				h.damage += st.pickDamageFrom(it.Controller, card, c, e.Damage)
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

// purposeRemoves reports whether a purpose declares AnswerRemove.
func purposeRemoves(p *protocol.PurposeView) bool {
	if p == nil || p.Answers == nil {
		return false
	}
	for _, a := range *p.Answers {
		if a == "remove" {
			return true
		}
	}
	return false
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

// stackItemTrigger is the source and the declared purpose of a triggered
// stack item (#6771): the source's triggered row whose label the item's
// label ends with ("Oblivion Ring — exile another target nonland
// permanent" for the row "Exile another target nonland permanent"), or
// its only triggered row that declares targets or removal. Nil when the
// source has left the battlefield or declares neither.
func (st *state) stackItemTrigger(it *protocol.StackItemView) (*protocol.CardView, *protocol.PurposeView) {
	src := st.bf[it.SourceCardID]
	if src == nil {
		return nil, nil
	}
	label := strings.ToLower(it.Label)
	var only *protocol.PurposeView
	n := 0
	for i := range src.AbilityRows {
		r := &src.AbilityRows[i]
		if r.Kind != "triggered" || r.Purpose == nil || ((r.Purpose.Targets == nil || len(*r.Purpose.Targets) == 0) && !purposeRemoves(r.Purpose)) {
			continue
		}
		if r.Label != "" && strings.HasSuffix(label, strings.ToLower(r.Label)) {
			return src, r.Purpose
		}
		only = r.Purpose
		n++
	}
	if n == 1 {
		return src, only
	}
	return nil, nil
}
