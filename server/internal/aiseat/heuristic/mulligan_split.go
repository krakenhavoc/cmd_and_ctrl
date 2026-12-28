package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// mulligan_split.go is Config.KeepReadsSplitHalves (#8811): the opening
// hand's castability tests read a split card by its halves.
//
// Off the stack a split card's cost joins both halves' (CR 709.4b), and
// #7879 (split_half.go) reads a cast of the front half as that half. The
// mulligan read the joined cost, so Polluted Cistern // Dim Oubliette, a
// {1}{B} door, was a seven-drop with two black pips: two Swamps and the
// Cistern were shipped on the free mulligan as "nothing castable by 2
// mana". Commit // Memory read as a ten-drop with three blue pips, so a
// hand with one blue land counted it as uncastable at any land count
// (bot234's audit, seed 240002 table 6).
//
// With the switch on, a split card counts when any half it can be cast
// as from hand is castable: either half of an ordinary split card or a
// Room (CR 709.3), the front half only of an aftermath card, whose
// second half is cast from the graveyard (CR 702.127a). A fused cast
// (CR 702.102a) needs both halves' mana, so it never casts sooner than
// the cheaper half.

// handCastCosts is the costs card c can be cast for from hand, as the
// opening hand's castability tests read them: a split card's halves with
// halves set, else the card's own cost.
func handCastCosts(c *protocol.CardView, halves bool) []string {
	if !halves || c.Layout != layoutSplit || c.ActiveFace != 0 || len(c.Faces) < 2 {
		return []string{c.ManaCost}
	}
	out := make([]string, 0, len(c.Faces))
	for i := range c.Faces {
		f := &c.Faces[i]
		if f.ManaCost == "" || (i > 0 && aftermathHalf(f)) {
			continue
		}
		out = append(out, f.ManaCost)
	}
	if len(out) == 0 {
		return []string{c.ManaCost}
	}
	return out
}

// aftermathHalf reports whether a split card's face is an aftermath half
// (CR 702.127a): castable only from the graveyard. Its rules text leads
// with the keyword.
func aftermathHalf(f *protocol.CardFaceView) bool {
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(f.OracleText)), "aftermath")
}
