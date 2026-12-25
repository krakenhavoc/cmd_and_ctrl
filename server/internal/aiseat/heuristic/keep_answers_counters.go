package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// keep_answers_counters.go is Config.KeepAnswersSkipsCounters (#7717): a
// counterspell in hand doesn't make the bot's removal cheaper to spend.
//
// keep_answers.go shares KeepAnswerThreat among the instant answers in
// hand, the ones that remove a permanent: with a second one, the first is
// easier to spare. A counterspell declares "remove" as well, for the spell
// it takes off the stack, so it was counted. It can't take a permanent that
// has already landed, and it is no reason to exile one that isn't worth it.
// In judged-ef3c7b62-447-s2 the bot held three removal instants, Fierce
// Guardianship and Force of Negation. The bar was 4.0 / 5 = 0.80, exactly
// the price of an Everflowing Chalice, so with Howling Mine priced lower
// (shared_draw_engines.go) Anguished Unmaking went at the Chalice.
//
// With the switch on, a card whose only targets are spells on the stack is
// left out of the count, and the bar in that window is 4.0 / 3 = 1.33. An
// instant that can do either (a charm) still counts.

// countersOnly reports whether hand card c can only answer the stack: its
// one target clause picks a spell or an ability there. A card with a second
// clause may answer a permanent with it, so it counts.
func countersOnly(c *protocol.CardView) bool {
	return len(c.Clauses) <= 1 && strings.HasPrefix(c.TargetMode, "stack")
}
