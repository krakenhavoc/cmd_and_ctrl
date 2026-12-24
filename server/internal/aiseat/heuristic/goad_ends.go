package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// goad_ends.go is #7535: Agitator Ant, Alela and every other goad card
// still schedule the legacy "goad — the goad ends" delayed trigger for
// the goader's next upkeep. In this binary each goad it names has
// already ended as that turn began (game.StackItem.EndsOnlyExpiredGoads),
// so the trigger does nothing, and the creatures it lists ride as its
// Targets without being targets (CR 115.1). Smart auto-pass skips it
// (#7228); the bot read it as removal at its own creatures, so a Walking
// Ballista the Ant had grown fired every counter, the last one killing
// it, as "counters dying anyway".

// goadEndsLabel is the fixed tail of the trigger's label (effects'
// GoadAndScheduleClear; a card may put its own name before it).
const goadEndsLabel = "the goad ends"

// endsOnlyExpiredGoads reports whether stack item it is that trigger.
// The view does not carry the engine's marker, so it is read from the
// label of a triggered item with no printed ability text: a delayed
// trigger has none.
func endsOnlyExpiredGoads(it *protocol.StackItemView) bool {
	return it.Kind == "triggered" && it.AbilityText == "" && strings.HasSuffix(it.Label, goadEndsLabel)
}

// opposingThreat reports whether it is another player's item whose
// targets the bot reads as aimed at its permanents. With
// Config.GoadEndsNoThreat, "the goad ends" is not.
func (st *state) opposingThreat(it *protocol.StackItemView) bool {
	if it.Controller == st.me {
		return false
	}
	return !st.goadEndsNoThreat || !endsOnlyExpiredGoads(it)
}
