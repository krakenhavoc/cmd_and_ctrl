package legal

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// buried_counter.go is #7906 (the owner's decision of 2026-12-24): a
// counterspell whose every legal target sits under an opponent's item that
// threatens nothing waits until that item is on top, or until a threatening
// item lands above it. An opponent's spell cast into a table of "whenever
// you cast" triggers puts them above it (CR 603.3), and each resolves in
// turn; the spell can't resolve until every player has passed with it on
// top (CR 117.4, 608.1), so the counter is offered again then. Swan Song,
// which can't target an ability, stopped you under each of 44 triggers in
// one upkeep.
//
// It is #7173's buried reading (readStack) applied to the move instead of
// the threat: a move whose every target is such a buried item carries
// answers_now false. A move aimed at the item on top, or at any item with a
// threatening item above it, keeps its verdict, so a counter that can also
// target the top item keeps its stop. The rule is the server's; the hold
// toggle in the browser still stops at every stack (autopassDecision.ts
// rule 6), so a player who wants each window gets it.
//
// #7992 (the owner's decision of the same day, with Ian's caveat) adds the
// seat's own spell or activated ability on top of an opponent's item: the
// seat's item resolves first, and the opponent's can't resolve until every
// player has passed with it on top, so a move aimed only at the opponent's
// item waits for that window too. Every other move keeps its verdict: a
// move that answers the seat's own item, and any other spell or ability
// the seat could put on top of its own now (a follow-up: Lightning Bolt at
// a creature, a second pump), which still stops it.
//
// That widens the rule to any of the seat's own items above. Under its own
// trigger on top the readers already pass (#7859), so nothing changes
// there.

// readBuriedTargets records, for readStack, the opponents' items that wait:
// each has at least one item above it, and every item above it is an
// opponent's item that threatens nothing (harmless), as #7173 reads it, or
// one of the seat's own (#7992).
// An item with no Seq (a snapshot older than the field) neither buries
// nor is buried.
func (w *answerWindow) readBuriedTargets(seat uuid.UUID, entries []stackEntry, harmless map[uuid.UUID]bool) {
	for _, e := range entries {
		if e.controller == seat || e.item == nil || e.item.Seq == 0 {
			continue
		}
		above, waits := 0, true
		for _, o := range entries {
			if o.item == nil || o.item.Seq <= e.item.Seq {
				continue
			}
			above++
			// #7992: the seat's own items above it bury it too. Its own
			// spell or ability resolves first, and the opponent's item is
			// on top once it has.
			if o.controller != seat && !harmless[o.id] {
				waits = false
				break
			}
		}
		if above > 0 && waits {
			if w.buriedTargets == nil {
				w.buriedTargets = map[uuid.UUID]bool{}
			}
			w.buriedTargets[e.id] = true
		}
	}
}

// buriedTargetVerdict is v, or false for a move whose every target is an
// opponent's item that waits under harmless items (readBuriedTargets).
func (w *answerWindow) buriedTargetVerdict(targets []game.TargetRef, v *bool) *bool {
	if len(w.buriedTargets) == 0 || len(targets) == 0 || (v != nil && !*v) {
		return v
	}
	for _, r := range targets {
		if r.Kind != game.TargetCard || !w.buriedTargets[r.ID] {
			return v
		}
	}
	no := false
	return &no
}
