package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// become_copy_row.go is Config.PriceBecomeCopyRows (#8087, bot87's copy
// and clone audit): an activated row of the bot's own whose source
// becomes a copy of its pick until end of turn (Mirage Mirror's "{2}:
// This artifact becomes a copy of target artifact, creature, enchantment,
// or land until end of turn", Mirror of the Forebears, Mizzium
// Transreliquat's {3}, Impossible Man) is priced by the body the source
// becomes for that turn, not as removal of the pick.
//
// Such a row declares no purpose, so its pick was priced as any
// undeclared pick: an opponent's permanent as answered (Mirage Mirror at
// an opposing Dragonlord Dromoka, +23.70 on seed 8700007 turn 8) and the
// bot's own at the flat ActivateBase + OwnPermanentTarget. Nothing
// happens to the pick (CR 707.2: the source takes its copiable values),
// and the copy lasts the turn (CR 611.2), so it is worth its body in the
// one combat left: the bot's own attack, or a block in an opponent's
// attack at it.
//
// With the switch:
//   - A pick of a legendary permanent the bot controls, or of one whose
//     name a legend the bot controls has, is declined: the copy shares
//     the name and the legend rule (CR 704.5j) keeps one of the two
//     (Mirror of the Forebears became Riku, Jaxis and Rionya). An
//     "except his name is …" row keeps its own name and is spared.
//   - A second activation while the source's own copy row is on the
//     stack is declined: the later copy wins (CR 613.7), so the first
//     one's mana is gone (seed 8700007 turn 7, Ur-Dragon then Dromoka).
//   - A creature pick is worth ActivateBase plus a tiebreak on the copy's
//     body (copyPickTie) over what the source is now, while a combat it
//     can join is ahead: before the bot's attackers in its own turn, or
//     an opponent's declared attack at the bot with the source untapped.
//     In the bot's upkeep or draw, and in an opponent's turn before the
//     attack is declared, it waits (seed 8700003 turn 6 copied in an
//     opponent's upkeep at +16.21). With no such combat left, or a
//     copy no better than the source, it is declined.
//   - A noncreature pick (an artifact, enchantment or land for a turn)
//     is declined: nothing in the view says what one turn of it is worth.
//
// Off (BaselineConfig and the arena's
// `heuristic-without:PriceBecomeCopyRows`) the row keeps today's price.

// becomeCopyRowLabel reports whether an activated row makes its own
// source a copy of its pick until end of turn.
func becomeCopyRowLabel(label string) bool {
	l := strings.ToLower(label)
	return becomeCopyText(l) && strings.Contains(l, "until end of turn") &&
		(strings.Contains(l, "copy of target") || strings.Contains(l, "copy of another target"))
}

// becomeCopyKeepsName reports a row whose copy keeps its source's name
// (Impossible Man's "except his name is Impossible Man").
func becomeCopyKeepsName(label string) bool {
	l := strings.ToLower(label)
	return strings.Contains(l, "except his name is") || strings.Contains(l, "except its name is") ||
		strings.Contains(l, "except her name is")
}

// becomeCopyRowValue prices an activation of the bot's own duration
// copy row. ok is false when the move is not one or the switch is off.
func (p *Policy) becomeCopyRowValue(st *state, cp activateParams) (float64, string, bool) {
	if !p.cfg.PriceBecomeCopyRows || len(cp.Targets) != 1 || cp.Targets[0].Kind != "card" {
		return 0, "", false
	}
	src := st.bf[cp.SourceCardID]
	if src == nil || src.Controller != st.me {
		return 0, "", false
	}
	row := rowAt(src, cp.AbilityIndex)
	if row == nil || !becomeCopyRowLabel(row.Label) {
		return 0, "", false
	}
	pick := st.bf[cp.Targets[0].ID]
	if pick == nil {
		return 0, "", false
	}
	if !becomeCopyKeepsName(row.Label) && st.copyMeetsHeldLegend(src, pick) {
		return emptyActivation, "becomes a copy: the legend rule would keep one of the two", true
	}
	if st.ownCopyRowOnStack(src) {
		return emptyActivation, "becomes a copy: its own copy is still on the stack, and the later one wins", true
	}
	if !isCreature(pick) {
		return emptyActivation, "becomes a copy of a noncreature for one turn", true
	}
	body := copyBody(pick)
	if body.Toughness <= 0 {
		return emptyActivation, "becomes a copy: it would be a 0/0", true
	}
	gain := st.w.permanentValue(&body)
	if isCreature(src) {
		gain -= st.w.permanentValue(src)
	}
	if gain <= 0 {
		return emptyActivation, "becomes a copy no better than itself", true
	}
	switch {
	case st.myTurn && (st.step == "upkeep" || st.step == "draw" || st.step == "untap"):
		return valueInResponse, "becomes a copy: waits for the main phase", true
	case st.myTurn && attackAhead(st.step) && !src.Tapped:
		return p.cfg.ActivateBase + copyPickTie(p.cfg, gain), "becomes a copy of " + pick.Name + " to attack this turn", true
	case !st.myTurn && beforeAttackers(st.step):
		return valueInResponse, "becomes a copy: waits for the attack", true
	case !st.myTurn && st.step == "declare_attackers" && !src.Tapped && st.attackedNow():
		return p.cfg.ActivateBase + copyPickTie(p.cfg, gain), "becomes a copy of " + pick.Name + " to block", true
	}
	return emptyActivation, "becomes a copy: no combat left for it this turn", true
}

// copyMeetsHeldLegend reports whether src becoming a copy of pick would
// put two legendary permanents with one name under the bot's control.
func (st *state) copyMeetsHeldLegend(src, pick *protocol.CardView) bool {
	if !isLegendaryLine(pick.TypeLine) {
		return false
	}
	if pick.Controller == st.me {
		return true
	}
	for _, c := range st.bfCards() {
		id := c.InstanceID
		if id != src.InstanceID && c != nil && c.Controller == st.me && c.Name == pick.Name && isLegendaryLine(c.TypeLine) {
			return true
		}
	}
	return false
}

// ownCopyRowOnStack reports an activation of src's own "becomes a copy"
// row waiting on the stack.
func (st *state) ownCopyRowOnStack(src *protocol.CardView) bool {
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.SourceCardID != src.InstanceID || it.Kind == "spell" {
			continue
		}
		if becomeCopyText(strings.ToLower(it.AbilityText + " " + it.Label)) {
			return true
		}
	}
	return false
}
