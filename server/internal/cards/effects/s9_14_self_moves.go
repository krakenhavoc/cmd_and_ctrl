package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s9_14_self_moves.go — S9-14 (#6479): one triggered ability over many
// kinds of move of its own card (Syr Konrad's Squire: "Whenever this dies,
// or is put into a graveyard from anywhere other than the battlefield, or
// leaves your graveyard, or is put into exile, or is put into your library,
// or is returned to your hand from the battlefield or graveyard, or is
// phased out, …").
//
// Every route that moves a card emits exactly one event for the move, and
// the harvest finds the card where the move left it: the declared-zone walk
// (graveyard, exile, hand, library), the battlefield walk (a card returned
// from a graveyard to the battlefield), the cast-from-stack harvest (a card
// cast from a graveyard, an EventCast with OldZone graveyard), and the
// phased-out harvest (EventPhaseOut). So one row watching every one of those
// events from every one of those zones triggers once per move, never twice
// (CR 603.2c), and a move that matches several clauses ("leaves your
// graveyard" and "is put into exile") is still one event.
//
// None of the clauses is a leaves-the-battlefield ability except "dies",
// and "dies or is put into a graveyard from anywhere else" together is "is
// put into a graveyard from anywhere", the shape
// WhenThisIsPutIntoAGraveyardFromAnywhere already judges on the card where
// it landed.

// SelfMove is one printed clause of a self zone-move trigger.
type SelfMove int

const (
	// SelfMoveIntoGraveyard is "dies, or is put into a graveyard from
	// anywhere other than the battlefield".
	SelfMoveIntoGraveyard SelfMove = iota
	// SelfMoveLeavesGraveyard is "leaves your graveyard", every route
	// (a cast from it included).
	SelfMoveLeavesGraveyard
	// SelfMoveIntoExile is "is put into exile" from anywhere.
	SelfMoveIntoExile
	// SelfMoveIntoLibrary is "is put into your library" from anywhere.
	SelfMoveIntoLibrary
	// SelfMoveToHandFromBattlefieldOrGraveyard is "is returned to your
	// hand from the battlefield or graveyard".
	SelfMoveToHandFromBattlefieldOrGraveyard
	// SelfMovePhasedOut is "is phased out" (CR 702.26).
	SelfMovePhasedOut
)

// selfMoveEvents are the event kinds a self zone-move trigger watches.
var selfMoveEvents = []game.EventKind{
	game.EventZoneMove, game.EventMill, game.EventDiscardCard,
	game.EventCounterSpell, game.EventCast, game.EventPhaseOut,
}

// selfMoveZones is every zone the card can be in after one of the moves.
var selfMoveZones = []game.ZoneKind{
	game.ZoneBattlefield, game.ZoneGraveyard, game.ZoneExile, game.ZoneHand, game.ZoneLibrary,
}

// selfMoveFromTo reads the move an event reports for the source's own
// card: where it came from and where it is now. A countered spell's event
// carries no destination, so the card is looked up where it went.
func selfMoveFromTo(ev game.Event, source *game.Card, g *game.Game) (from, to game.ZoneKind, ok bool) {
	if source == nil || ev.CardID != source.InstanceID {
		return "", "", false
	}
	switch ev.Kind {
	case game.EventZoneMove, game.EventMill, game.EventDiscardCard, game.EventCast:
		if ev.OldZone == ev.NewZone {
			return "", "", false
		}
		return ev.OldZone, ev.NewZone, true
	case game.EventCounterSpell:
		if ev.Target != ev.CardID {
			return "", "", false // a countered ability names its own ID
		}
		z := g.FindCardZoneForEffect(ev.CardID)
		if z == nil {
			return "", "", false
		}
		return game.ZoneStack, z.Kind, true
	}
	return "", "", false
}

// SelfMoved reports whether `ev` is one of `moves` happening to the
// source's own card.
func SelfMoved(ev game.Event, source *game.Card, g *game.Game, moves ...SelfMove) bool {
	for _, m := range moves {
		if m == SelfMovePhasedOut {
			if ev.Kind == game.EventPhaseOut && source != nil && ev.CardID == source.InstanceID {
				return true
			}
			continue
		}
		from, to, ok := selfMoveFromTo(ev, source, g)
		if !ok {
			continue
		}
		switch m {
		case SelfMoveIntoGraveyard:
			if to == game.ZoneGraveyard {
				return true
			}
		case SelfMoveLeavesGraveyard:
			if from == game.ZoneGraveyard {
				return true
			}
		case SelfMoveIntoExile:
			if to == game.ZoneExile {
				return true
			}
		case SelfMoveIntoLibrary:
			if to == game.ZoneLibrary {
				return true
			}
		case SelfMoveToHandFromBattlefieldOrGraveyard:
			if to == game.ZoneHand && (from == game.ZoneBattlefield || from == game.ZoneGraveyard) {
				return true
			}
		}
	}
	return false
}

// WhenThisMoves is one printed trigger over several self moves: it
// watches from every zone the card can land in, from the stack for a cast
// out of a graveyard, and from the phased-out set.
func WhenThisMoves(label string, effect Effect, moves ...SelfMove) game.TriggeredAbility {
	t := OnAny(selfMoveEvents, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
		return SelfMoved(ev, source, g, moves...)
	}, label, effect)
	t.Zones = append([]game.ZoneKind(nil), selfMoveZones...)
	t.FromStack = true
	return t
}
