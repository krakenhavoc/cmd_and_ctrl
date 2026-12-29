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
// Config.GoadEndsNoThreat, "the goad ends" is not. With
// Config.GoadItemsNoThreat (#9789), nor is an item that only goads or
// suspects its target.
func (st *state) opposingThreat(it *protocol.StackItemView) bool {
	if it.Controller == st.me {
		return false
	}
	if st.goadItemsNoThreat && st.goadsOnlyItem(it) {
		return false
	}
	return !st.goadEndsNoThreat || !endsOnlyExpiredGoads(it)
}

// #9789 (judged121, seed 12110200 round 8): Nelly Borca's attack trigger,
// "suspect target creature, then goad all suspected creatures", targeted
// a tapped Sheoldred, Whispering One. dyingAnyway read every opposing item
// that targets a permanent as removal at RemovalConfidence, so Sheoldred
// was priced at a fifth of her value and sacrificed to Deadly Dispute in
// response. A goaded creature must attack each combat, and not the
// goading player if it can (CR 701.15b); a suspected one has menace and
// can't block (CR 701.60c). Neither takes the creature away. The row now
// declares it (TargetPurpose.Goads), and an item is no threat when every
// target it names is declared that way.

// goadsOnlyItem reports a stack item whose source row declares, for every
// target the item names, only a goad or a suspicion (TargetPurpose.Goads).
func (st *state) goadsOnlyItem(it *protocol.StackItemView) bool {
	if it == nil || len(it.Targets) == 0 || it.Kind == "spell" {
		return false
	}
	p := stackRowPurpose(st.bf[it.SourceCardID], it.Kind, it.Label)
	if p == nil {
		return false
	}
	for _, ref := range it.Targets {
		if e := entryAt(p, ref.Slot); e == nil || !e.Goads {
			return false
		}
	}
	return true
}
