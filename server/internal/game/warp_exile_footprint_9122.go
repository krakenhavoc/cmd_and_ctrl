package game

import (
	"reflect"
	"slices"

	"github.com/google/uuid"
)

// warp_exile_footprint_9122.go — the trigger-order check's reading of warp's
// end-step exile (#9122, ADR 0018's amendment for it, CR 702.185a).

// FootprintWarpExile: exile each card the item lists that is on the
// battlefield, let its owner cast it from exile on a later turn, and tell the
// watchers of a warped card's exile (EventWarpExiled: Frie, Displaced in Time).
// addWarpExileLocked says what it reads, writes and refuses.
const FootprintWarpExile FootprintKind = "warp_exile"

// delayedBodyTurnFloorKeyed holds the bodies whose trigger may carry a turn
// floor in Params.Amount: a turn before which a permission the body grants
// doesn't work. Warp's trigger carried one until the exile itself set it, and
// a restore point can still hold such a trigger. Filled at init beside delayedBodyFootprints and
// never reached from a Game.
var delayedBodyTurnFloorKeyed = map[string]bool{}

// FootprintWithTurnFloor is Footprint for a body whose trigger may carry a turn
// floor in Params.Amount and reads no other param but its pins (PinsCards). The
// floor is fixed as the trigger is created and only moves the permission's first
// turn, so it changes nothing another item could see. The check refuses an item
// whose Params carry anything else.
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
// body's turn floor, with the body's pins if it has any, and nothing else. A
// warp trigger has its pins alone, or, from an older restore point, the floor
// with or without them.
func delayedParamsAreTurnFloorOnly(t *StackItem) bool {
	want := EffectParams{Amount: t.Params.Amount}
	if delayedPinZoneOf(t.Body) != "" {
		want.Objects = t.Params.Objects
	}
	return DelayedBodyHasTurnFloor(t.Body) && reflect.DeepEqual(t.Params, want)
}

// pinnedCardGoneLocked reports whether id is pinned by a delayed trigger's
// params and is a new object since (CR 400.7). The body skips it, and an epoch
// only climbs, so no other item can change that. A permanent that left as
// several cards is not reported: the body follows them
// (withSplitSiblingsLocked).
//
// Caller must hold g.mu.
func (g *Game) pinnedCardGoneLocked(t *StackItem, id uuid.UUID) bool {
	if delayedPinZoneOf(t.Body) == "" {
		return false
	}
	epoch, pinned := pinnedEpoch(t.Params.Objects, id)
	c, ok := g.LookupCardForEffect(id)
	return pinned && ok && c.ObjectEpoch != epoch && len(c.SplitSiblings) == 0 && c.MeldSplitFrom.ID == uuid.Nil
}

// addExiledPermanentLocked adds the exile of one permanent, for both exile
// steps: it is written, and a static that counts permanents can kill another
// creature as it leaves (triggerAccess.shrinks). It refuses a commander, or a
// melded or merged permanent with one in it: the owner chooses after the exile
// whether it goes to the command zone (CR 903.9a), and that choice can follow
// what the items before it showed.
//
// Caller must hold g.mu.
func (g *Game) addExiledPermanentLocked(a *triggerAccess, c *Card) bool {
	isCommander := func(p Card) bool { return p.CommanderForEffect() }
	if c.CommanderForEffect() || slices.ContainsFunc(c.MeldedFrom, isCommander) || slices.ContainsFunc(c.MergedFrom, isCommander) {
		return false
	}
	a.writes[c.InstanceID] = true
	if card, may := g.exileMayShrinkLocked(*c); may {
		a.shrinks, a.shrinkCard = true, card
	}
	return true
}

// addExileTargetsLocked adds a FootprintExileTargets step. A chosen target may
// be a card outside the battlefield (Armored Scrapgorger exiles one from a
// graveyard), so any listed card is written; a commander there gets the same
// question as one on the battlefield (CR 903.9a). A delayed trigger's body
// skips a card that has left, so nothing is asked of that card's owner.
//
// Caller must hold g.mu.
func (g *Game) addExileTargetsLocked(a *triggerAccess, t *StackItem, cards []uuid.UUID) bool {
	for _, id := range cards {
		if c := findBattlefieldCard(g, id); c != nil {
			if !g.addExiledPermanentLocked(a, c) {
				return false
			}
			continue
		}
		if c, ok := g.LookupCardForEffect(id); ok && t.Body == "" && c.CommanderForEffect() {
			return false
		}
		a.writes[id] = true
	}
	// An exile: no permanent dies (LeaveWatch.DiesOnly, #10346), unless a
	// static that counts permanents can kill another creature as it leaves.
	a.leaverExiled = !a.shrinks
	a.emit(EventZoneMove, EventLTB, EventUnattach)
	a.leaverExiled = false
	return true
}

// exileMayShrinkLocked is removalMayShrinkLocked for an exile, reading past
// the declared anthems (StaticAbility.Anthem) while no creature on the
// battlefield needs them all to live: a "creatures you control get +1/+1"
// counts nothing, and one with an "as long as" can take or give no more than
// its printed toughness.
//
// Caller must hold g.mu.
func (g *Game) exileMayShrinkLocked(c Card) (card string, may bool) {
	st := g.countingStaticsLocked(func(s *StaticAbility) bool { return s.GrowsWithGraveyards || s.GraveyardCDA })
	return st.ptOpenCard, st.ptTaxOpen || st.ptOpen && c.IsCreature()
}

// exileNeverRaisesLocked reports whether no static on the board could give a
// creature more toughness as permanents are exiled: each one that isn't
// attached or an anthem nobody needs declares that it only grows with
// permanents or graveyards.
//
// Caller must hold g.mu.
func (g *Game) exileNeverRaisesLocked() bool {
	return !g.countingStaticsLocked(func(s *StaticAbility) bool {
		return s.GrowsWithPermanents || s.GrowsWithGraveyards || s.GraveyardCDA
	}).ptOpen
}

// countingStaticsLocked is the layer statics without those skip names, and
// without the declared anthems while no creature could die from all of them
// changing.
//
// Caller must hold g.mu.
func (g *Game) countingStaticsLocked(skip func(*StaticAbility) bool) layerStatics {
	anthem := func(s *StaticAbility) bool { return s.Anthem != nil && s.Layer == Layer7PT && !s.RemovesAbilities }
	toughness := 0
	g.layerStaticsSkippingLocked(func(s *StaticAbility, _ *Card) bool {
		if anthem(s) {
			toughness += max(s.Anthem.Toughness, -s.Anthem.Toughness)
		}
		return false
	})
	needed := g.creatureNeedsAnthemsLocked(toughness)
	return g.layerStaticsSkippingLocked(func(s *StaticAbility, _ *Card) bool {
		return skip(s) || !needed && anthem(s)
	})
}

// addWarpExileLocked adds a FootprintWarpExile step. Each listed card on the
// battlefield is written: the exile moves it, and the cast permission names
// only that card, as the object it is in exile, so nothing but the card
// carries it. The permission is its owner's, and an item that could take the
// owner out of the game ties on the card (touchesObjectsOfLocked). A static
// the exile takes away makes the item conflict with every other
// (markRulesLocked), and one that counts permanents can kill another creature
// as the card leaves (addExiledPermanentLocked).
//
// A listed card that isn't on the battlefield is only read: the body skips
// it, so nothing moves and no watcher sees anything. An item that could put
// it back first ties on that read, or, for a card in a hand or a library, on
// its owner's cards. One the trigger pinned and that is a new object since
// never gets here (delayedTriggerAccessLocked).
//
// It refuses:
//   - a commander (addExiledPermanentLocked);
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
		if c.FaceDown || len(c.MeldedFrom) > 0 || len(c.MergedFrom) > 0 || triggerZones.declares(CatalogKey(*c)) || !g.addExiledPermanentLocked(a, c) {
			return false
		}
		leaves = true
	}
	if leaves {
		a.emit(EventZoneMove, EventLTB, EventUnattach, EventWarpExiled)
	}
	return true
}
