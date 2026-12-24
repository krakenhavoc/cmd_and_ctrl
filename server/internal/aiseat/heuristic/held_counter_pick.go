package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// held_counter_pick.go is #7536's Config.BeneficialSkipsHeldCounters: a
// beneficial pick that adds a counter whose effect does not stack goes to
// a permanent that does not have it yet.
//
// Omo, Queen of Vesuva puts "an everything counter on each of up to one
// target land and up to one target creature" whenever it enters or
// attacks. One everything counter already makes a land every land type
// and a creature every creature type, so a second adds nothing. The
// beneficial pick (beneficial_pick.go) tied every land of the bot's own,
// the first offered won, and that was the land already marked: in
// data54's games 34 of 52 land picks went to a land that had one, an
// Island reaching six counters (7585500, turn 11) beside unmarked lands.
// A keyword counter (ADR 0101) is the same: a flying counter on a
// creature that already flies grants nothing, as redundantKeywordCounter
// reads for a row on its own source.
//
// So a pick of the bot's own permanent that already holds what the
// counter grants ranks below its other permanents, as a pick fed
// beneficialRepeatLimit times does, and still above any opponent's.

// heldCounterPick reports whether a beneficial pick of c, by a clause
// whose source text is `text`, would add a counter c gains nothing from.
func heldCounterPick(text string, c *protocol.CardView) bool {
	if c == nil {
		return false
	}
	if strings.Contains(text, "everything counter") && c.Counters["everything"] > 0 {
		return true
	}
	for _, kw := range keywordCounters {
		if (strings.Contains(text, "a "+kw+" counter") || strings.Contains(text, "an "+kw+" counter")) && hasKeyword(c, kw) {
			return true
		}
	}
	return false
}
