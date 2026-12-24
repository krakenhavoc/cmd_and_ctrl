package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// row_counter_pick.go is Config.RowCounterPicksBeneficial (#3615
// judged49): #7098's PriceUndeclaredCounterPicks reads a trigger's
// undeclared "+1/+1 counter on target creature" prompt as a Beneficial
// pick, but an activated row's pick is priced in the move itself
// (moves.go), where only a declared Beneficial clause split the picks
// that help an opponent away from the removal price. So Shambling
// Shell's "Sacrifice this creature: Put a +1/+1 counter on target
// creature", whose clause declares nothing, priced an opponent's 5/3
// Chief Warg's Company at +6.42 and the bot's own creatures below zero,
// and the bot sacrificed a fresh 3/1 to grow the opponent's creature
// (seed 7590203, round 6). Read from the row's label with the trigger's
// wording, such a row's pick is a Beneficial one: an opponent's
// creature is priced below nothing (beneficialPickValue), the bot's own
// keeps the price the row always gave it.

// rowUndeclaredCounter reports whether pick t of src's row index is an
// undeclared clause whose row only puts +1/+1 counters on the pick.
func rowUndeclaredCounter(src *protocol.CardView, index int, t targetRef) bool {
	if t.Mode != 0 || t.Slot != 0 || src == nil {
		return false
	}
	row := rowAt(src, index)
	if row == nil || len(row.Clauses) > 1 {
		return false
	}
	if clauseHarmful(row.LegalTargets, row.Clauses, 0) || clauseBeneficial(row.LegalTargets, row.Clauses, 0) {
		return false
	}
	text := strings.ToLower(row.Label)
	// The cost is before the colon; only the effect has to be a counter.
	if i := strings.Index(text, ": "); i >= 0 {
		text = text[i+2:]
	}
	loc := counterPickWording.FindStringIndex(text)
	if loc == nil {
		loc = counterPickEachWording.FindStringIndex(text)
	}
	if loc == nil || ownPickMovesOrHurts(text) {
		return false
	}
	rest := text[loc[1]:]
	for _, w := range otherPlayersPick {
		if strings.HasPrefix(rest, w) {
			return false
		}
	}
	return true
}
