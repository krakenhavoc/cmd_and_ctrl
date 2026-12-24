package aiseat

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TriggeredItemSweep is the sweep a triggered stack item declares, read
// from its source's rows (#7803, judged56). Nil when it declares none.
//
// The item names its row only by label ("Bane of Progress — destroy all
// artifacts and enchantments"), so the row is the source's triggered row
// whose label is the item's with the source's name dropped from the
// front, matched without case. A row that declares a sweep of its own (a
// saga chapter) is read first. Otherwise a source that declares its sweep
// on the card, as Bane of Progress and Whiptongue Hydra do for the cast,
// and has exactly one triggered row, which declares nothing, is read as
// that row's sweep: the card has no other ability the sweep could be.
func TriggeredItemSweep(src *protocol.CardView, it *protocol.StackItemView) *protocol.SweepView {
	if src == nil || it == nil || it.Kind != "triggered" {
		return nil
	}
	want := strings.TrimSpace(it.Label)
	for _, sep := range []string{" — ", ": ", " - "} {
		if src.Name != "" && strings.HasPrefix(want, src.Name+sep) {
			want = strings.TrimSpace(want[len(src.Name)+len(sep):])
			break
		}
	}
	if want == "" {
		return nil
	}
	triggered := 0
	var match *protocol.AbilityRowView
	for i := range src.AbilityRows {
		r := &src.AbilityRows[i]
		if r.Kind != "triggered" {
			continue
		}
		triggered++
		if strings.EqualFold(r.Label, want) {
			if r.Purpose != nil && r.Purpose.Sweep != nil {
				return r.Purpose.Sweep
			}
			match = r
		}
	}
	if match == nil || triggered != 1 || match.Purpose.Priced() {
		return nil
	}
	if src.Purpose != nil && src.Purpose.Sweep != nil {
		return src.Purpose.Sweep
	}
	return nil
}
