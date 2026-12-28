package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// object_history.go: reading this turn's events about ONE object.
//
// Events name a card by its instance ID, and a card keeps that ID across zone
// changes although each one makes it a new object with no relation to the old
// (CR 400.7). A scan that asks only "does an event name this ID" therefore
// credits the object here now with what an earlier one did. The helpers below
// are the two ways out: MovedSince, for one event, and EventsOfPermanentThisTurn,
// for a permanent's whole history.
//
// Callers hold g.mu.

// changesZoneOf reports whether ev is the zone change of `cardID` itself. A
// draw, a mill, a discard and a cast announce the card's move in their own
// event; the enters and leaves events only follow a move already logged, and a
// discard whose card went to the battlefield is logged after that entry.
func changesZoneOf(ev game.Event, cardID uuid.UUID) bool {
	if cardID == uuid.Nil || ev.CardID != cardID || ev.NewZone == "" || ev.NewZone == ev.OldZone {
		return false
	}
	switch ev.Kind {
	case game.EventZoneMove, game.EventCast, game.EventDrawCard:
		return true
	case game.EventDiscardCard, game.EventMill:
		return ev.NewZone != game.ZoneBattlefield
	}
	return false
}

// MovedSince reports whether `cardID` has changed zones since the event with
// sequence number `seq`, so whatever has that ID now is not the object that
// event was about (CR 400.7).
func MovedSince(g *game.Game, cardID uuid.UUID, seq uint64) bool {
	for i := len(g.Events) - 1; i >= 0 && g.Events[i].Seq > seq; i-- {
		if changesZoneOf(g.Events[i], cardID) {
			return true
		}
	}
	return false
}

// PutThereThisTurnBefore reports whether the card `cast` names had been put
// this turn into the zone it was cast from, as the object that was cast: its
// zone change before the cast is that arrival.
func PutThereThisTurnBefore(g *game.Game, cast game.Event) bool {
	events := g.EventsThisTurn()
	for i := len(events) - 1; i >= 0; i-- {
		if events[i].Seq < cast.Seq && changesZoneOf(events[i], cast.CardID) {
			return events[i].NewZone == cast.OldZone
		}
	}
	return false
}

// EventsOfPermanentThisTurn is the part of this turn's events that falls in
// the life of the permanent `ref` names: from the previous time its card left
// the battlefield, if it did this turn, until this object left, or until now.
// A ref whose object is gone, whether or not its card is back, is read as the
// one before the card's latest departure or return.
func EventsOfPermanentThisTurn(g *game.Game, ref game.ObjectRef) []game.Event {
	events := g.EventsThisTurn()
	last := lastDeparture(events, ref.ID)
	if last < 0 {
		return events
	}
	if OnBattlefield(g, ref.ID) && g.ObjectEpochForEffect(ref.ID) == ref.Epoch {
		return events[last+1:]
	}
	return events[lastDeparture(events[:last], ref.ID)+1 : last+1]
}

// EventsOfPermanentAt is the part of this turn's events that falls in the life
// of the permanent `id` was as the event `at` happened: between the times its
// card left the battlefield just before and just after it (CR 400.7).
func EventsOfPermanentAt(g *game.Game, id uuid.UUID, at game.Event) []game.Event {
	events := g.EventsThisTurn()
	from, to := 0, len(events)
	for i, ev := range events {
		if ev.Kind != game.EventLTB || ev.CardID != id {
			continue
		}
		if ev.Seq > at.Seq {
			to = i + 1
			break
		}
		from = i + 1
	}
	return events[from:to]
}

// lastDeparture is the index of the latest event of `cardID` leaving the
// battlefield, or -1.
func lastDeparture(events []game.Event, cardID uuid.UUID) int {
	for i := len(events) - 1; i >= 0; i-- {
		if events[i].Kind == game.EventLTB && events[i].CardID == cardID {
			return i
		}
	}
	return -1
}

// ObjectRefOf names the object a card is now.
func ObjectRefOf(c *game.Card) game.ObjectRef {
	return game.ObjectRef{ID: c.InstanceID, Epoch: c.ObjectEpoch}
}

// DistinctPermanentsThisTurn counts the permanents this turn's events name:
// `named` picks the ID out of an event that counts. A card that left the
// battlefield and came back is another object each time (CR 400.7), and one
// named by several events is counted once.
func DistinctPermanentsThisTurn(g *game.Game, named func(game.Event) (uuid.UUID, bool)) int {
	type permanent struct {
		id   uuid.UUID
		left int // how often the card had left the battlefield this turn
	}
	left := map[uuid.UUID]int{}
	seen := map[permanent]bool{}
	for _, ev := range g.EventsThisTurn() {
		if ev.Kind == game.EventLTB {
			left[ev.CardID]++
			continue
		}
		if id, ok := named(ev); ok && id != uuid.Nil {
			seen[permanent{id, left[id]}] = true
		}
	}
	return len(seen)
}

// CreaturesAttackedWithThisTurn is how many creatures `controller` declared as
// attackers this turn, across every combat.
func CreaturesAttackedWithThisTurn(g *game.Game, controller uuid.UUID) int {
	return DistinctPermanentsThisTurn(g, func(ev game.Event) (uuid.UUID, bool) {
		return ev.CardID, AttackDeclaredByYou(ev, controller)
	})
}
