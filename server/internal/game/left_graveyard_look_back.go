package game

import "github.com/google/uuid"

// left_graveyard_look_back.go — "When this card leaves your graveyard, …"
// granted perpetually (S82 GAP10, #6479: Oglor, Devoted Assistant's "it
// perpetually gains 'When this card leaves your graveyard, create a tapped
// 2/2 black Zombie creature token.'").
//
// CR 603.10a: abilities that trigger when a card leaves a graveyard look
// back in time. The ability functions while the card is in the graveyard
// (CR 113.6), but by the time the move is announced the card is wherever
// it went: the battlefield, a hand, a library, exile, or the stack (a cast,
// whose EventCast carries OldZone, CR 601.2a). The declared-zone walk
// (trigger_zones.go) reads the graveyard after the move and finds nothing.
//
// So the card itself is asked, where it went, on the two events that take
// a card out of a graveyard (EventZoneMove and EventCast with OldZone the
// graveyard). Only a row that says LeavesGraveyardLookBack is asked, and
// only on the card's perpetual grants: a perpetual effect follows the card
// into every zone (perpetual.go), so the grant is still there to read. The
// row also declares the graveyard, which keeps every other walk from firing
// it (the battlefield walk skips a row that declares another zone; the
// graveyard walk no longer holds the card). The card is the source as it
// was in the graveyard: CR 108.4, its owner is its controller there.
//
// Nothing here is a field of Game or a stored func: the row is catalog
// data and the walk is one check per event, so the closure census does not
// move and the snapshot is unchanged.

// harvestLeftGraveyardSelfLocked fires the LeavesGraveyardLookBack rows of
// the perpetual grants of the card that just left a graveyard.
//
// Caller must hold g.mu (write).
func (g *Game) harvestLeftGraveyardSelfLocked(pass *harvestPass) {
	ev := pass.ev
	if (ev.Kind != EventZoneMove && ev.Kind != EventCast) || ev.CardID == uuid.Nil ||
		ev.OldZone != ZoneGraveyard || ev.NewZone == ZoneGraveyard || CatalogTriggers == nil {
		return
	}
	z, pos := g.locateCardLocked(ev.CardID)
	if z == nil || pos < 0 || pos >= len(z.Cards) {
		return
	}
	if len(z.Cards[pos].Perpetual) == 0 {
		return
	}
	source := z.Cards[pos]
	source.Controller = source.Owner
	lki := source.Effective()
	for _, gr := range perpetualGrantedAbilitiesOf(&source) {
		for _, t := range CatalogTriggers(gr.Key) {
			if !t.LeavesGraveyardLookBack || !triggerWatches(t.Watches, ev.Kind) {
				continue
			}
			if t.AppliesTo != nil && !t.AppliesTo(ev, &source, lki, g) {
				continue
			}
			g.harvestMatchLocked(pass, source, lki, t, triggerOfNonPermanent)
		}
	}
}
