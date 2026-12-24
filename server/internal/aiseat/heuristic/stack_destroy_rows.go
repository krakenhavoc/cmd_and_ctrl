package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// stack_destroy_rows.go is #7831's Config.StackDestroyRows: two destroys
// already on the stack that PriceStackDoom (stack_doom.go) did not read.
//
// stackHarmTo reads a spell that declares it removes, a trigger whose
// own row declares it, and an activation's declared damage or exile
// entry. Two kinds of destroy declare themselves another way:
//
//   - a loyalty ability whose row declares destroys_target (#6715): Ugin,
//     the Ineffable's −3, "Destroy target permanent that's one or more
//     colors";
//   - an enters trigger whose source declares enters_removes_creature
//     (#7040) or enters_destroys (#7716), with no purpose on the row:
//     Lamentation's "When this creature enters, destroy target creature
//     an opponent controls".
//
// Their pick was priced as a live permanent, and stack_hold.go released
// held removal at it because an opponent's item targets it. In bot60's
// audit the bot cast Pongify at Atsushi while seat 1's Lamentation
// trigger was destroying it (seed 600062, T5: a card spent, and a 3/3 Ape
// for Atsushi's controller), and Terminate and Pongify at the picks of
// an Ugin −3 (seed 600044, T7 and T10; at T10 Ugin was already in the
// graveyard). With the switch on, such a pick
// counts as removed, like a declared removal spell's: priced at nothing
// by the removal that would follow it. An indestructible pick is not
// counted, since the item may only destroy it.

// itemDestroys reports whether stack item it, controlled by a seat other
// than c's controller, is one of the destroys above and targets c
// (Config.StackDestroyRows).
func (st *state) itemDestroys(it *protocol.StackItemView, c *protocol.CardView) bool {
	if !st.stackDestroyRows || c == nil || hasKeyword(c, "indestructible") {
		return false
	}
	targeted := false
	for _, ref := range it.Targets {
		if ref.ID == c.InstanceID {
			targeted = true
		}
	}
	if !targeted {
		return false
	}
	switch it.Kind {
	case "activated":
		return len(it.Targets) == 1 && st.activationDestroys(it)
	case "triggered":
		src := st.bf[it.SourceCardID]
		if src == nil || src.Purpose == nil || src.Controller == c.Controller || !st.entersItem(it, src) {
			return false
		}
		if src.Purpose.EntersRemovesCreature > 0 && isCreature(c) {
			return true
		}
		for _, t := range strings.Split(src.Purpose.EntersDestroys, ",") {
			if t = strings.TrimSpace(t); t != "" && isType(c, t) {
				return true
			}
		}
	}
	return false
}

// activationDestroys reports whether activated stack item it comes from a
// row that declares destroys_target. The row is read from the source's
// activated abilities, or from its ability rows when those are gone: a
// planeswalker whose −3 took its last loyalty is in the graveyard while
// the ability is on the stack (CR 704.5i, CR 113.7a), and its graveyard
// view lists no activations (seed 600044, T10: Ugin's −3 at Valgavoth).
func (st *state) activationDestroys(it *protocol.StackItemView) bool {
	if _, row := st.stackItemRow(it); row != nil {
		return row.Purpose != nil && row.Purpose.DestroysTarget
	}
	src := st.bf[it.SourceCardID]
	if src == nil {
		src = st.graveyard[it.SourceCardID]
	}
	if src == nil || it.Label == "" {
		return false
	}
	for i := range src.AbilityRows {
		r := &src.AbilityRows[i]
		if r.Kind == "activated" && r.Label == it.Label {
			return r.Purpose != nil && r.Purpose.DestroysTarget
		}
	}
	return false
}

// entersItem reports whether triggered stack item it is src's enters
// trigger: the item's label ends with the label of a row of src's that
// is marked enters ("Lamentation — destroy target creature an opponent
// controls. You gain 3 life" for the row "Destroy target creature an
// opponent controls. You gain 3 life").
func (st *state) entersItem(it *protocol.StackItemView, src *protocol.CardView) bool {
	label := strings.ToLower(it.Label)
	for i := range src.AbilityRows {
		r := &src.AbilityRows[i]
		if r.Kind == "triggered" && r.Enters && r.Label != "" && strings.HasSuffix(label, strings.ToLower(r.Label)) {
			return true
		}
	}
	return false
}
