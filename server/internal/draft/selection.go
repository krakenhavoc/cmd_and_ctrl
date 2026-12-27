package draft

import (
	"slices"

	"github.com/google/uuid"
)

// selection.go: the card a person has chosen but not confirmed (#8792,
// ADR 0222 §5 as amended 2026-12-27). When the pick is made for them,
// because the timer ran out or they are away, it is the card they get,
// and the Picker chooses only what they had not.

// seatSelection is a seat's selection. It belongs to one pick: round and
// pick say which, so one left over from an earlier pack never counts.
type seatSelection struct {
	round, pick int
	cards       []string
}

// Select replaces what a seat has chosen for the pick it is making, in
// the order chosen. No cards clears it. round and pick are the ones the
// person was looking at: a selection that arrives after that pick was
// made is dropped, as is one that names a card the pack does not hold.
// It reports whether the selection was kept.
//
// A selection is the seat's own business: it moves no `seq`, and only
// the seat's own view carries it.
func (d *Draft) Select(seatID uuid.UUID, round, pick int, cards []string) bool {
	_, s := d.seat(seatID)
	if s == nil || s.Bot || d.state != StatePicking || s.picked || round != d.round || pick != d.pick {
		return false
	}
	seen := map[string]bool{}
	for _, id := range cards {
		if seen[id] || !slices.ContainsFunc(s.pack, func(c Card) bool { return c.ID == id }) {
			return false
		}
		seen[id] = true
	}
	s.selection = seatSelection{round: round, pick: pick, cards: slices.Clone(cards)}
	return true
}

// selected is what the seat has chosen for the pick it is making now.
func (d *Draft) selected(s *Seat) []string {
	if s.picked || s.selection.round != d.round || s.selection.pick != d.pick {
		return nil
	}
	return s.selection.cards
}

// selectedFor is the part of the selection a pick made for the seat
// takes: at most `want` cards. More can be chosen only by way of a
// face-up card (Cogwork Librarian), which a pick made for a person does
// not use; the ones chosen last stay, as on the page.
func (d *Draft) selectedFor(s *Seat, want int) []string {
	sel := d.selected(s)
	return sel[max(0, len(sel)-want):]
}
