package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// enters_removal_dooms.go is Config.EntersRemovalDooms (#9293, bot260, a
// sacrifice-outlet audit): #8054's DeclaredRemovalDooms for an opposing
// creature's enters trigger that destroys its target.
//
// #8054 reads a creature an opponent's declared removal spell targets as
// lost for certain. An enters trigger is not a spell, and Noxious
// Gearhulk's, Ravenous Chupacabra's and Meteor Golem's rows declare no
// purpose of their own: the card declares EntersRemovesCreature (#7040).
// So dyingAnyway read the trigger at RemovalConfidence, a sacrifice of
// its target still paid a fifth of the creature, and for a big one that
// was more than a free outlet's scry or counter. At seed 2600101 round 8
// the bot let Gearhulk's trigger destroy Sun Titan with Viscera Seer and
// Spawning Pit on offer (−1.58, −1.28), and the opponent gained 6 life;
// the round's 24 games had five such windows, all Gearhulk's.
//
// The trigger is read as removal when its source declares
// EntersRemovesCreature and the item's label says it destroys. An exile
// (Amphin Mutineer's, which also gives the creature's controller a 4/4)
// keeps RemovalConfidence: #6850 prices exiles by the death they take.

// entersRemovalAt reports whether an opponent's enters trigger on the
// stack that destroys targets permanent id.
func (st *state) entersRemovalAt(id string) bool {
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.Kind != "triggered" || !st.opposingThreat(it) || !entersDestroyTrigger(st.bf[it.SourceCardID], it) {
			continue
		}
		for _, ref := range it.Targets {
			if ref.ID == id {
				return true
			}
		}
	}
	return false
}

// entersDestroyTrigger reports whether item it, from source src, is an
// enters trigger that destroys: src declares EntersRemovesCreature and
// the item's label destroys and exiles nothing.
func entersDestroyTrigger(src *protocol.CardView, it *protocol.StackItemView) bool {
	if src == nil || src.Purpose == nil || src.Purpose.EntersRemovesCreature == 0 {
		return false
	}
	label := strings.ToLower(it.Label)
	return strings.Contains(label, "destroy") && !strings.Contains(label, "exile")
}
