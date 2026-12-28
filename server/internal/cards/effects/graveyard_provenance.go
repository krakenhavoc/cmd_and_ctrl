package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// graveyard_provenance.go — questions about HOW a card reached a
// graveyard this turn, read off this turn's events.
//
// The turn tally (#586) counts; it does not remember which card went
// where by what route, and a card in a graveyard carries no record of
// how it got there. So these are scans of g.EventsThisTurn(), which is
// bounded at the real turn boundary (#1009) — never anchored on the
// upkeep. A card keeps its instance ID across zone changes, so its
// arrivals are the events that name it with NewZone == graveyard.

// discardedOrMilledThisTurn reports whether `cardID`'s most recent
// arrival in a graveyard this turn was a DISCARD or a move out of a
// LIBRARY — Ghost of Ramirez DePietro's "a card in a graveyard that
// was discarded or put there from a library this turn".
//
// Only the last arrival matters — a card discarded, reanimated and then
// destroyed this turn was put there by the destruction.
//
// False for a card with no graveyard arrival this turn, including one
// that was already in the graveyard when the turn began.
//
// Caller holds g.mu.
func DiscardedOrMilledThisTurn(g *game.Game, cardID uuid.UUID) bool {
	if DiscardedIntoGraveyardThisTurn(g, cardID) {
		return true
	}
	last, ok := lastZoneChangeThisTurn(g, cardID)
	return ok && last.NewZone == game.ZoneGraveyard && last.OldZone == game.ZoneLibrary
}

// DiscardedIntoGraveyardThisTurn reports whether `cardID` is in a graveyard
// because it was discarded this turn: "all cards in your graveyard that you
// discarded this turn" (Shadow of the Grave). Its latest zone change is the
// discard, or the move that ended a madness discard: a card its owner chose not
// to cast is still found by an effect that names the discarded card (CR 702.35c,
// 400.7k). A card that left the graveyard and came back some other way is a new
// object that was never discarded (CR 400.7).
//
// Caller holds g.mu.
func DiscardedIntoGraveyardThisTurn(g *game.Game, cardID uuid.UUID) bool {
	discarded, exiled, madness := false, false, false
	for _, ev := range g.EventsThisTurn() {
		if ev.Kind == game.EventTrigger && ev.Source == cardID && ev.Label == game.MadnessTriggerLabel {
			madness = exiled
			continue
		}
		if !changesZoneOf(ev, cardID) {
			continue
		}
		toGraveyard := ev.NewZone == game.ZoneGraveyard
		discarded = toGraveyard && (ev.Kind == game.EventDiscardCard || madness)
		exiled, madness = ev.Kind == game.EventDiscardCard && ev.NewZone == game.ZoneExile, false
	}
	return discarded
}

// ExiledFromGraveyardThisTurn reports whether `cardID` is in exile because it
// was put there from a graveyard this turn: its latest zone change this turn is
// that move. A card that has since left exile, or that was exiled again from
// somewhere else, is a new object (CR 400.7).
//
// Caller holds g.mu.
func ExiledFromGraveyardThisTurn(g *game.Game, cardID uuid.UUID) bool {
	last, ok := lastZoneChangeThisTurn(g, cardID)
	return ok && last.NewZone == game.ZoneExile && last.OldZone == game.ZoneGraveyard
}

// lastZoneChangeThisTurn is the event of `cardID`'s latest zone change this
// turn: how the object it is now got where it is.
func lastZoneChangeThisTurn(g *game.Game, cardID uuid.UUID) (game.Event, bool) {
	events := g.EventsThisTurn()
	for i := len(events) - 1; i >= 0; i-- {
		if changesZoneOf(events[i], cardID) {
			return events[i], true
		}
	}
	return game.Event{}, false
}

// descendedThisTurn is descend's "you descended this turn" (Brass's
// Tunnel-Grinder): a permanent card was put into `player`'s graveyard
// from anywhere this turn. A token is not a card (CR 108.2), so a token
// dying does not count. The card's types are read as it is now, which
// for a card that stayed in the graveyard is its printed front face;
// a card that has since left keeps its instance ID and its printed
// types, so it still counts.
//
// Caller holds g.mu.
func DescendedThisTurn(g *game.Game, player uuid.UUID) bool {
	for _, ev := range g.EventsThisTurn() {
		if ev.NewZone != game.ZoneGraveyard || ev.OldZone == game.ZoneGraveyard || ev.CardID == uuid.Nil {
			continue
		}
		c, ok := g.LookupCardForEffect(ev.CardID)
		if ok && c.Owner == player && IsPermanentCard(c) {
			return true
		}
	}
	return false
}
