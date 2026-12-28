package legal

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// answer_window_own_counter.go is #7805 (ADR 0009's amendment of
// 2026-12-27): a second counter at a spell or ability the seat's own
// counter already targets answers nothing yet, so it does not hold smart
// auto-pass.
//
// #7992 (buried_counter.go) already passes it where nothing under the
// seat's counter threatens anything. This covers the rest: Negate held at
// an opponent's Despark, with their Murder on the seat's creature above it
// and the seat's own Counterspell at the Despark on top. The Murder isn't
// harmless, so #7992 keeps every counter's stop.
//
// It is safe because the seat always has priority again before the spell
// resolves, with nothing of anyone else's resolved in between. The seat's
// counter is above the spell, and everything above the counter is the
// seat's own, so the counter is the next thing but the seat's own items to
// leave the stack. Whatever becomes of it then (it counters the spell, its
// "unless" is paid, its condition is false, its target is illegal), every
// player gets priority before the next item resolves (CR 117.4), and with
// the seat's counter gone the backup has no verdict. An answer to the
// seat's counter (a counter, a redirect) goes on the stack above it, and
// the backup has no verdict under that either.
//
// So an item of any other player above the seat's counter keeps the
// backup's verdict, whether or not it targets the counter: it resolves
// first, and it may take the backup away (a discard, "players can't cast
// spells") or stop the counter without targeting it.

// The seat's counter may be a spell or an activated ability (Disruptive
// Student's "{T}: Counter target spell unless its controller pays {1}").
// An ability on the stack leaves it the same way, whatever becomes of its
// source, so the later window above is the same for both.

// ownCounterAims reports whether a spell or activated ability the seat
// controls counters the stack item id through a clause declared Counters,
// from above it, with no other player's item above that counter. An item
// with no Seq (a snapshot older than the field) is never read as countered.
func ownCounterAims(g *game.Game, seat, id uuid.UUID) bool {
	target := g.StackMeta[id]
	if target == nil || target.Seq == 0 {
		return false
	}
	entries := stackEntries(g)
	// top is the highest item another player controls.
	var top uint64
	for _, e := range entries {
		if e.controller == seat {
			continue
		}
		if e.item == nil || e.item.Seq == 0 {
			return false
		}
		top = max(top, e.item.Seq)
	}
	for _, e := range entries {
		if e.controller != seat || e.item == nil || e.item.Seq <= target.Seq || e.item.Seq <= top {
			continue
		}
		purposes := itemTargetPurposes(e)
		for _, r := range e.item.Targets {
			if r.Kind == game.TargetCard && r.ID == id && r.Mode == 0 && slotCounters(purposes, r.Slot) {
				return true
			}
		}
	}
	return false
}

// itemTargetPurposes is what a spell's card, or an activated ability's
// catalog row, declares its target clauses do. Nil for a trigger, and for
// an ability with no catalog row.
func itemTargetPurposes(e stackEntry) *game.TargetPurposes {
	if e.card != nil {
		return game.CardPurposeOfPtr(e.card).Targets
	}
	if e.item == nil || e.item.Kind != game.StackItemActivated {
		return nil
	}
	p, _ := e.item.AbilityPurpose(nil)
	return p.Targets
}
