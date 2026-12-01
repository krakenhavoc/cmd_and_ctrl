package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// redistribute_life.go answers "redistribute any number of players' life
// totals" (Reverse the Sands, #5537).
//
// The engine sends its recommendation as the prompt's choose_suggested,
// in the answer's own shape: the caster takes the highest life total at
// the table and its holder takes the caster's
// (game.redistributeLifeSuggestionLocked). The bot answers with it, as it
// answers a proliferate with the engine's suggestion, rather than keeping
// a second copy of the policy here. Every other answer scores 0, so when
// the suggestion is to change nothing the enumerator's first move, the
// identity, is the one taken.

// choiceRedistributeLife is the wire kind (game.PendingChoiceRedistributeLife).
const choiceRedistributeLife = "redistribute_life"

// redistributeLifeValue scores one offered answer: 1 for the engine's
// suggestion, 0 for anything else.
func redistributeLifeValue(ch *protocol.PendingChoiceView, from []string) float64 {
	if ch == nil || len(ch.ChooseSuggested) == 0 || !slices.Equal(ch.ChooseSuggested, from) {
		return 0
	}
	return 1
}
