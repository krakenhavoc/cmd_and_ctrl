package game

import (
	"reflect"

	"github.com/google/uuid"
)

// warp_exile_footprint_9122.go — the trigger-order check's reading of warp's
// end-step exile (#9122, ADR 0018's amendment for it, CR 702.185a).

// FootprintWarpExile: exile each card the item lists that is on the
// battlefield, let its owner cast it from exile on a later turn, and tell the
// watchers of a warped card's exile (EventWarpExiled: Frie, Displaced in Time).
// addWarpExileLocked says what it reads, writes and refuses.
const FootprintWarpExile FootprintKind = "warp_exile"

// delayedBodyTurnFloorKeyed holds the bodies whose trigger carries a turn
// floor in Params.Amount: the first turn a permission the body grants works
// (warp's "on a later turn"). Filled at init beside delayedBodyFootprints and
// never reached from a Game.
var delayedBodyTurnFloorKeyed = map[string]bool{}

// FootprintWithTurnFloor is Footprint for a body whose trigger carries a turn
// floor in Params.Amount and reads no other param. The floor is fixed as the
// trigger is created and only copied onto the permission, so it changes
// nothing another item could see. The check refuses an item whose Params carry
// anything else.
func (r BodyRef) FootprintWithTurnFloor(steps ...FootprintStep) BodyRef {
	r = r.Footprint(steps...)
	effectRegistryMu.Lock()
	defer effectRegistryMu.Unlock()
	delayedBodyTurnFloorKeyed[r.key] = true
	return r
}

// DelayedBodyHasTurnFloor reports whether a body's declaration allows a turn
// floor in Params.Amount, through its alias.
func DelayedBodyHasTurnFloor(key string) bool {
	effectRegistryMu.RLock()
	defer effectRegistryMu.RUnlock()
	return delayedBodyTurnFloorKeyed[resolveEffectAlias(key)]
}

// delayedParamsAreTurnFloorOnly reports whether an item's params are its
// body's turn floor and nothing else.
func delayedParamsAreTurnFloorOnly(t *StackItem) bool {
	return DelayedBodyHasTurnFloor(t.Body) &&
		reflect.DeepEqual(t.Params, EffectParams{Amount: t.Params.Amount})
}

// addWarpExileLocked adds a FootprintWarpExile step. Each listed card on the
// battlefield is written: the exile moves it, and the cast permission names
// only that card, as the object it is in exile, so nothing but the card
// carries it. The permission is its owner's, and an item that could take the
// owner out of the game ties on the card (touchesObjectsOfLocked). A static
// the exile takes away makes the item conflict with every other
// (markRulesLocked), and one that counts permanents can kill another creature
// as the card leaves (removalMayShrinkLocked).
//
// A listed card that isn't on the battlefield is only read: the body skips
// it, so nothing moves and no watcher sees anything. An item that could put
// it back first ties on that read, or, for a card in a hand or a library, on
// its owner's cards.
//
// It refuses:
//   - a commander, whose owner chooses after the exile whether it goes to the
//     command zone (CR 903.9a), a choice that can follow what the items before
//     it showed;
//   - a face-down permanent, which the exile turns up for everyone;
//   - a melded or merged permanent, which leaves as several cards;
//   - a card with an ability that triggers from outside the battlefield: in
//     exile it could see the items after this one and not those before.
//
// Caller must hold g.mu.
func (g *Game) addWarpExileLocked(a *triggerAccess, cards []uuid.UUID) bool {
	leaves := false
	for _, id := range cards {
		a.reads[id] = true
		c := findBattlefieldCard(g, id)
		if c == nil {
			if z := g.findCardZoneLocked(id); z != nil && (z.Kind == ZoneHand || z.Kind == ZoneLibrary) {
				a.cards[z.Owner] = true
				a.beyondDraw[z.Owner] = true
			}
			continue
		}
		if c.CommanderForEffect() || c.FaceDown || len(c.MeldedFrom) > 0 || len(c.MergedFrom) > 0 || triggerZones.declares(CatalogKey(*c)) {
			return false
		}
		a.writes[id] = true
		leaves = true
		if card, may := g.removalMayShrinkLocked(*c); may {
			a.shrinks, a.shrinkCard = true, card
		}
	}
	if leaves {
		a.emit(EventZoneMove, EventLTB, EventUnattach, EventWarpExiled)
	}
	return true
}
