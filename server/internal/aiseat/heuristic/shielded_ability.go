package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// shielded_ability.go carries #10388's own-shield read to the bot's
// activated shields on the stack (data200, #10433).
//
// ownShieldSaves read only the bot's shield spells, so a creature under
// Mother of Runes' protection was still "dying anyway". In Oathbreaker
// seed 20042007 (turn 6) the bot answered Chandra's −3 at its Cathar
// Commando with Mother of Runes, then sacrificed that Commando to its own
// row at a Mind Stone (+0.95). Both the −3 and Mother's ability were then
// countered for no legal target.
//
// An activated item counts as a shield when it is the bot's, targets the
// creature, sits above every threat to it (ownShieldSaves walks only the
// items above t.top) and its row declares an answer shieldAnswers takes.
// A grant of protection from a colour, which the bot picks as the item
// resolves, stops only threats of that colour. So it counts only when
// every threat's source shares one colour; a colourless or two-colour
// set of threats is still a loss.

// ownAbilityShields reports whether the bot's activated item it saves
// creature c from threats t.
func (st *state) ownAbilityShields(it *protocol.StackItemView, c *protocol.CardView, t threats) bool {
	if it.Kind != "activated" || !slices.ContainsFunc(it.Targets, func(r protocol.TargetRefView) bool { return r.ID == c.InstanceID }) {
		return false
	}
	pv := stackRowPurpose(st.bf[it.SourceCardID], it.Kind, it.Label)
	if !shieldAnswers(pv, t) {
		return false
	}
	if grantsProtection(pv) {
		return st.threatsShareAColour(t)
	}
	return true
}

// grantsProtection reports whether a row's declared pump grants
// protection, whose quality is chosen as it resolves.
func grantsProtection(pv *protocol.PurposeView) bool {
	if pv == nil || pv.Targets == nil {
		return false
	}
	for _, e := range *pv.Targets {
		if e.Pump != nil && (slices.Contains(e.Pump.Keywords, "protection") || slices.Contains(e.Pump.OneOf, "protection")) {
			return true
		}
	}
	return false
}

// threatsShareAColour reports whether every threat's source is visible,
// coloured, and has a colour in common with the others.
func (st *state) threatsShareAColour(t threats) bool {
	var common []string
	for n, i := range t.items {
		it := &st.view.StackItems[i]
		src := st.stack[it.SourceCardID]
		if src == nil {
			src = st.bf[it.SourceCardID]
		}
		if src == nil || len(src.Colors) == 0 {
			return false
		}
		if n == 0 {
			common = slices.Clone(src.Colors)
			continue
		}
		common = slices.DeleteFunc(common, func(c string) bool { return !slices.Contains(src.Colors, c) })
	}
	return len(common) > 0
}

// cacheDying records d as creature c's dyingAnyway for this decision.
func (st *state) cacheDying(c *protocol.CardView, d float64) {
	if st.dying == nil {
		st.dying = map[string]float64{}
	}
	st.dying[c.InstanceID] = d
}

// protectedFromEveryThreat reports whether c's own protection covers the
// source of every threat to it, once a protection grant has resolved:
// each is a targeted item c is now an illegal target for, countered on
// resolution (CR 702.16b, CR 608.2b). A sweep targets nothing, so it
// still counts. In seed 20042007 the bot sacrificed its pro-red Cathar
// Commando under Chandra's −3 right after Mother of Runes resolved.
func (st *state) protectedFromEveryThreat(c *protocol.CardView, t threats) bool {
	if t.sweep || len(c.Protection) == 0 || len(t.items) == 0 {
		return false
	}
	for _, i := range t.items {
		it := &st.view.StackItems[i]
		src := st.stack[it.SourceCardID]
		if src == nil {
			src = st.bf[it.SourceCardID]
		}
		if !protectedFrom(c, src) {
			return false
		}
	}
	return true
}
