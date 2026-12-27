package game

import "github.com/google/uuid"

// dead_card_exile_footprint.go — "whenever a creature an opponent controls
// dies, exile it" (Patron of the Vein, #8657).

// FootprintExileDeadCard: the card whose death triggered the item
// (Trigger.Event.CardID on an EventLTB) is exiled from its graveyard if it
// is in one. FootprintExileDiscardedCard's shape on a death, with no link to
// the source: the card is read, and written while it is in a graveyard, so
// two items that exile the same card tie on it, and its owner's graveyard is
// touched beyond a draw, so a reader of graveyards ties too. A token has
// ceased to exist (CR 704.5d) and is not written. An exiled graveyard card
// was already public, so the step reveals nothing.
const FootprintExileDeadCard FootprintKind = "exile_dead_card"

// addExileDeadCardLocked adds a FootprintExileDeadCard step.
//
// Caller must hold g.mu.
func (g *Game) addExileDeadCardLocked(a *triggerAccess, t *StackItem) bool {
	if t.Trigger == nil || t.Trigger.Event.Kind != EventLTB || t.Trigger.Event.CardID == uuid.Nil {
		return false
	}
	dead := t.Trigger.Event.CardID
	a.reads[dead] = true
	a.ownReads = true
	if c, ok := g.LookupCardForEffect(dead); ok {
		if z := g.findCardZoneLocked(dead); z != nil && z.Kind == ZoneGraveyard {
			a.writes[dead] = true
			a.cards[c.Owner] = true
			a.beyondDraw[c.Owner] = true
		}
	}
	a.emit(EventZoneMove)
	return true
}
