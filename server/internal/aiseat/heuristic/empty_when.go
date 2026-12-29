package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// empty_when.go is #7613's Config.RefuseEmptyWhen: an activation whose
// row declares the board on which it does nothing (PurposeView.EmptyWhen)
// is priced below the pass on that board. Such rows kept the flat
// ActivateBase, or a target price, and the bot paid for nothing:
//
//   - judged-f1de7fdc-1591-s2: Cactus Preserve, tapped, was animated in
//     the bot's own main phase. A tapped creature can't attack (CR 508.1a)
//     and the effect ends before the next player's combat.
//   - judged-5beb7d33-1551-s3: Lazav, the Multifarious was activated on
//     top of his own pending activation. The older one resolves last, so
//     its copy effect has the later timestamp and takes over (CR 613.7).
//   - judged-14a6038e-621-s0: Ozolith, the Shattered Spire put a +1/+1
//     counter on itself, a noncreature artifact.
//   - judged-c592e9ab-1878-s1: Geier Reach Sanitarium drew a card for an
//     empty hand and discarded it, while each opponent looted.

// emptyRow reports that row, an activated row of the bot's own src, does
// nothing now, and why.
func (st *state) emptyRow(cfg Config, src *protocol.CardView, row *protocol.ActivatedAbilityView, cp activateParams) (string, bool) {
	if !cfg.RefuseEmptyWhen || src == nil || row == nil || row.Purpose == nil || src.Controller != st.me {
		return "", false
	}
	switch row.Purpose.EmptyWhen {
	case "without_combat":
		return "activate: the creature it makes can't fight this turn", st.animatesForNothing(src, cp.XValue)
	case "under_own_copy":
		if cfg.RefuseSameCopy && st.copiesAlready(src, cp.Targets) {
			// #10145 (held_graveyard_target.go).
			return "activate: it is a copy of that card already", true
		}
		return "activate: an earlier copy on the stack takes over", st.rowOnStack(src, row)
	case "on_noncreature":
		return "activate: +1/+1 counters on a noncreature", st.onlyNoncreaturePicks(cp.Targets)
	case "without_hand":
		empty := st.seat != nil && st.seat.Hand.Count == 0 && !st.wantsSelfMill(row.Purpose.Draws) &&
			st.resolutionDiscardPayoff(cfg, row.Purpose.Discards, nil) <= 0
		return "activate: it discards the card it draws", empty
	}
	return "", false
}

// animatesForNothing reports that src, made a creature until end of turn,
// can neither attack nor block this turn, or is a creature already. An
// {X} row can still make a creature bigger. It is idle_crew.go's rule,
// plus the tapped or newly entered source that can't attack.
func (st *state) animatesForNothing(src *protocol.CardView, x int) bool {
	if isCreature(src) {
		return x == 0
	}
	if src.Tapped {
		return true
	}
	if !st.myTurn {
		return !stepAhead(st.view, "declare_blockers")
	}
	return !stepAhead(st.view, "declare_attackers") || (st.enteredThisTurn(src.InstanceID) && !hasKeyword(src, "haste"))
}

// rowOnStack reports whether the bot's own activation of row on src is
// still on the stack.
func (st *state) rowOnStack(src *protocol.CardView, row *protocol.ActivatedAbilityView) bool {
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.Controller == st.me && it.Kind == "activated" && it.SourceCardID == src.InstanceID && it.Label == row.Label {
			return true
		}
	}
	return false
}

// onlyNoncreaturePicks reports that every pick is a permanent that is no
// creature and has no way of its own to become one: a Vehicle, or a row
// that animates it.
func (st *state) onlyNoncreaturePicks(targets []targetRef) bool {
	for _, t := range targets {
		c := st.bf[t.ID]
		if c == nil || isCreature(c) || strings.Contains(c.TypeLine, "Vehicle") {
			return false
		}
		for i := range c.ActivatedAbilities {
			if rowAnswers(&c.ActivatedAbilities[i], "animate") {
				return false
			}
		}
	}
	return len(targets) > 0
}
