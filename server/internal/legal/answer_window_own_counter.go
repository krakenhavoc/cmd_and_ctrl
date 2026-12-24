package legal

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// answer_window_own_counter.go is #7805 (ADR 0009's amendment of
// 2026-12-24): a second counter at a spell or ability the seat's own
// counter already targets answers nothing yet, so it does not hold smart
// auto-pass.
//
// pass34's audit saw An Offer You Can't Refuse and Spell Pierce held at an
// opponent's Despark that the seat's own Dovin's Veto, above it, already
// counters, and Arcane Denial held at an Anguished Unmaking under the
// seat's own Rewind. Casting the second counter now changes nothing: if
// every player passes, the seat's counter resolves first. If an opponent
// answers it (a counter of the counter, a redirect), that item lands on
// top and the seat gets priority under it, a window that stops (CR 117.3c:
// a player who casts a spell gets priority again, and every player gets
// priority before the top item resolves, CR 117.4). If the counter is a
// "counter unless its controller pays" and they pay, the spell is still
// on the stack after it resolves, and the seat gets priority again before
// it resolves too.
//
// So in uncounterableVerdict a pick also counts as answered when the seat
// controls a spell on the stack that targets it through a clause declared
// to only counter it (TargetPurpose.Counters), and no opponent's item
// targets that spell. A cast whose every pick is answered this way, or
// can't be countered, by a clause that only counters, is false. An own
// counter an opponent's item already targets keeps the backup's verdict:
// that window is one where the backup matters.

// ownCounterAims reports whether a spell the seat controls on the stack
// counters the stack item id through a slot declared Counters, and no
// opponent's item targets that spell.
func (e *enumerator) ownCounterAims(id uuid.UUID) bool {
	g, seat := e.g, e.seat
	if g.Stack == nil {
		return false
	}
	for i := range g.Stack.Cards {
		c := &g.Stack.Cards[i]
		item := g.StackMeta[c.InstanceID]
		if item == nil || item.Kind != game.StackItemSpell || item.Controller != seat || c.InstanceID == id {
			continue
		}
		purposes := game.CardPurposeOfPtr(c).Targets
		aims := false
		for _, r := range item.Targets {
			if r.Kind == game.TargetCard && r.ID == id && r.Mode == 0 && slotCounters(purposes, r.Slot) {
				aims = true
				break
			}
		}
		if aims && !opponentTargets(g, seat, c.InstanceID) {
			return true
		}
	}
	return false
}

// opponentTargets reports whether an item on the stack that an opponent
// of seat controls targets the stack item id.
func opponentTargets(g *game.Game, seat, id uuid.UUID) bool {
	for _, item := range g.StackMeta {
		if item == nil || item.Controller == seat {
			continue
		}
		for _, r := range item.Targets {
			if r.Kind == game.TargetCard && r.ID == id {
				return true
			}
		}
	}
	return false
}
