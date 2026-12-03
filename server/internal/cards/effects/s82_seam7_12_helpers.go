package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam7_12_helpers.go — S7-12 (#6479), the Un rule-bending one-offs: the
// card-side words for the engine pieces in game/un_one_offs.go. Named for
// the rule each bends, so a later card that bends it reuses them.

// CounterSpark is the spark counter, a counter on a player (Spark, Blood
// Poet). A player counter with no rule of its own: spark abilities spend
// and give it.
const CounterSpark = "spark"

// SparkCost is a spark ability's cost: "+N" gives you N spark counters,
// "−N" spends N of yours (game.PlayerCounterCost).
func SparkCost(n int) game.AbilityCost {
	return game.AbilityCost{PlayerCounter: &game.PlayerCounterCost{Counter: CounterSpark, N: n}}
}

// OnlyOneOfTheseAbilitiesPerTurn is "Activate only one <kind> ability per
// turn" (Spark's reminder text, the way CR 606.3 words loyalty): none of the
// labelled abilities of this object may be announced once any of them has
// been this turn. It reads the per-object announce tally
// (Game.ActivatedThisTurn), so a new object (CR 400.7) starts afresh and an
// activation countered or still on the stack counts.
//
// Each label must equal its ability's own Label exactly.
func OnlyOneOfTheseAbilitiesPerTurn(labels ...string) ActivationCondition {
	return func(g *game.Game, _, source uuid.UUID) bool {
		for _, l := range labels {
			if g.ActivatedThisTurn(source, l) > 0 {
				return false
			}
		}
		return true
	}
}
