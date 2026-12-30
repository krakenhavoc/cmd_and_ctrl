package heuristic

import (
	"fmt"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// land_type_pick.go is Config.LandTypePickCountsOwn (#7442, #3615
// data49): March from Velis Vel's "Choose a nonbasic land type. Each land
// you control of that type becomes a copy of target creature you
// control" is answered by the type the most of the bot's own lands have.
// The prompt is an option pick whose options are the land types, and no
// reader priced it, so every answer scored 0 and the first, Cave, won:
// with Urza's Mine, Urza's Tower and a Forest carrying an everything
// counter, March animated the Forest alone where Urza's makes three
// (seed 7490507 B, turn 11).
//
// Only a prompt that says "nonbasic land type" is read, because only an
// own-lands count answers it. Illusionary Presence's "choose a land type"
// (landwalk) wants the defending player's lands, not the bot's. Off (the
// baseline and the arena's `heuristic-landtypefirst`), the first type
// offered is taken, as before.

// nonbasicLandTypes are CR 205.3i's land types other than the five basic
// ones, lower case, with a straight apostrophe.
var nonbasicLandTypes = map[string]bool{
	"cave": true, "desert": true, "gate": true, "lair": true, "locus": true,
	"mine": true, "planet": true, "power-plant": true, "sphere": true,
	"tower": true, "town": true, "urza's": true,
}

// landTypeWord is a land type as nonbasicLandTypes spells it.
func landTypeWord(s string) string {
	return strings.ToLower(strings.ReplaceAll(strings.TrimSpace(s), "\u2019", "'"))
}

// hasSubtype reports whether type line tl names subtype t (as
// landTypeWord spells it) after its dash. Subtypes are split on spaces
// only, so "Power-Plant" stays one word.
func hasSubtype(tl, t string) bool {
	_, sub, ok := strings.Cut(tl, "\u2014")
	if !ok {
		_, sub, ok = strings.Cut(tl, " - ")
	}
	if !ok {
		return false
	}
	for _, w := range strings.Fields(sub) {
		if landTypeWord(w) == t {
			return true
		}
	}
	return false
}

// ownLandTypePickValue prices option i of a "choose a nonbasic land type"
// pick as the number of the bot's lands of that type. ok is false when
// the switch is off, the prompt is not such a pick, or an option is not a
// nonbasic land type.
func (st *state) ownLandTypePickValue(cfg Config, ch *protocol.PendingChoiceView, index *int) (float64, string, bool) {
	if !cfg.LandTypePickCountsOwn || ch == nil || index == nil || *index < 0 || *index >= len(ch.PickOptions) {
		return 0, "", false
	}
	if !strings.Contains(strings.ToLower(ch.Reason), "nonbasic land type") {
		return 0, "", false
	}
	for _, o := range ch.PickOptions {
		if !nonbasicLandTypes[landTypeWord(o.Label)] {
			return 0, "", false
		}
	}
	t := landTypeWord(ch.PickOptions[*index].Label)
	n := 0
	for _, c := range st.bfCards() {
		if c.Controller == st.me && isLand(c) && hasSubtype(c.TypeLine, t) {
			n++
		}
	}
	// #9174 (land_copies.go): copies of a legend go to the legend rule.
	if v, why, ok := st.landCopyPickValue(cfg, ch, n); ok {
		return v, why, true
	}
	return float64(n), fmt.Sprintf("land type: %d of our lands", n), true
}
