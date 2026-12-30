package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// self_sacrifice_doom.go is #7963's Config.StackSelfSacrifice: a
// permanent whose own trigger on the stack sacrifices it, because its
// controller can't pay what the trigger asks.
//
// stackHarmTo reads the items another seat controls that target a
// permanent. An upkeep trigger of the permanent itself that ends "if you
// can't, sacrifice it" targets nothing and declares nothing on the wire:
// only its text says what it does. In judged63 (seed 6300001, turn 9)
// the bot cast Assassin's Trophy at an Eldrazi Monument in its
// controller's upkeep, with the Monument's "sacrifice a creature. If you
// can't, sacrifice this artifact" on the stack and no creature on that
// side: a card and two mana spent, and a basic land handed over, for a
// permanent that was leaving anyway.
//
// Two such triggers are read, neither by its text (#7519):
//
//   - a source that declares Purpose.UpkeepSacrificesSelfWithoutCreature
//     (Eldrazi Monument's "sacrifice a creature. If you can't, sacrifice
//     this artifact"), whose controller controls no creature but it;
//   - Fading's upkeep trigger, by its catalog label (never renamed), on a
//     source with no fade counter left.
//
// A pick so read counts as removed, like a declared removal's pick on
// the stack (stack_doom.go). Like the other stack reads, it bets on the
// trigger resolving; a creature made in response would keep the
// Monument, and nothing on the wire says one is coming.

// fadingUpkeepLabel is the label of fading's upkeep trigger
// (effects.fadingUpkeepLabel, a catalog name).
const fadingUpkeepLabel = "Fading — remove a fade counter from it; if you can't, sacrifice it"

// selfSacrificed reports whether stack item it is c's own trigger that
// sacrifices c because its controller can't pay (Config.StackSelfSacrifice).
func (st *state) selfSacrificed(it *protocol.StackItemView, c *protocol.CardView) bool {
	if !st.stackSelfSacrifice || c == nil || it.Kind != "triggered" ||
		it.SourceCardID != c.InstanceID || it.Controller != c.Controller {
		return false
	}
	if it.Label == fadingUpkeepLabel {
		return c.Counters["fade"] == 0
	}
	if c.Purpose == nil || !c.Purpose.UpkeepSacrificesSelfWithoutCreature {
		return false
	}
	for _, o := range st.bfCards() {
		if o.Controller == c.Controller && o.InstanceID != c.InstanceID && isCreature(o) {
			return false
		}
	}
	return true
}
