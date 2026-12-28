package game

import (
	"reflect"
	"slices"

	"github.com/google/uuid"
)

// delayed_pins.go — a delayed trigger that says "exile it", "sacrifice
// those tokens" or "return the exiled card at the beginning of the next end
// step" is about particular OBJECTS. One that left the zone it was expected in and came back is a new
// object and isn't affected (CR 603.7c, 400.7), but DelayedTrigger.Cards
// holds instance IDs, and a card keeps its ID when it dies and returns.
//
// A body registered with PinsCards has each listed card's ObjectEpoch
// recorded in Params.Objects as its trigger is scheduled, and is handed only
// the cards that are still those objects. A listed card with no pin is acted
// on by ID, as before: one that wasn't in the expected zone yet when the
// trigger was scheduled, and every card of a restore point written before
// the pins.

// delayedPinZones is the declaration per body key: the zone the listed
// cards are expected in. Filled at init beside effectBodies, under the same
// lock, and never reached from a Game.
var delayedPinZones = map[string]ZoneKind{}

// PinsCards declares that the body acts on the cards its trigger lists only
// while each is still the object that was in `zone` as the trigger was
// scheduled, and returns r so it can follow the registration. The body must
// not use Params.Objects for anything else.
func (r BodyRef) PinsCards(zone ZoneKind) BodyRef {
	effectRegistryMu.Lock()
	defer effectRegistryMu.Unlock()
	fn, ok := effectBodies[r.key]
	if !ok {
		panic("game: PinsCards on a body that is not registered")
	}
	delayedPinZones[r.key] = zone
	effectBodies[r.key] = func(g *Game, item *StackItem, p EffectParams) error {
		return fn(g, g.withoutNewObjectsLocked(g.withSplitSiblingsLocked(item, p.Objects, zone), p.Objects), p)
	}
	return r
}

// delayedPinZoneOf is the declaration for a body key, through its alias; ""
// for a body that pins nothing.
func delayedPinZoneOf(key string) ZoneKind {
	effectRegistryMu.RLock()
	defer effectRegistryMu.RUnlock()
	return delayedPinZones[resolveEffectAlias(key)]
}

// pinDelayedCardsLocked is the pins for a trigger being scheduled: a ref for
// each listed card that is in the zone its body expects. Nil when the body
// declares none.
func (g *Game) pinDelayedCardsLocked(dt *DelayedTrigger) []ObjectRef {
	zone := delayedPinZoneOf(dt.Body.key)
	if zone == "" {
		return nil
	}
	var out []ObjectRef
	for _, id := range dt.Cards {
		if z := g.FindCardZoneForEffect(id); z == nil || z.Kind != zone {
			continue
		}
		if c, ok := g.LookupCardForEffect(id); ok {
			out = append(out, ObjectRef{ID: id, Epoch: c.ObjectEpoch})
		}
	}
	return out
}

// pinExiledNextLocked is the pin for a card a replacement is about to exile
// and return with `body` (Cosmic Intervention): the object it becomes there,
// one zone change on (CR 400.7). Nil when the body does not pin exiled cards.
func (g *Game) pinExiledNextLocked(body string, cardID uuid.UUID) []ObjectRef {
	c, ok := g.LookupCardForEffect(cardID)
	if !ok || delayedPinZoneOf(body) != ZoneExile {
		return nil
	}
	return []ObjectRef{{ID: cardID, Epoch: c.ObjectEpoch + 1}}
}

// withoutNewObjectsLocked is item without the card targets that are pinned
// and no longer the pinned object: item itself when there are none, else a
// copy, so the item on the stack is left as it was.
func (g *Game) withoutNewObjectsLocked(item *StackItem, pins []ObjectRef) *StackItem {
	stale := func(t TargetRef) bool {
		if t.Kind != TargetCard {
			return false
		}
		epoch, pinned := pinnedEpoch(pins, t.ID)
		if !pinned {
			return false
		}
		c, ok := g.LookupCardForEffect(t.ID)
		return ok && c.ObjectEpoch != epoch
	}
	if !slices.ContainsFunc(item.Targets, stale) {
		return item
	}
	out := *item
	out.Targets = slices.DeleteFunc(slices.Clone(item.Targets), stale)
	return &out
}

func pinnedEpoch(pins []ObjectRef, id uuid.UUID) (int, bool) {
	for _, o := range pins {
		if o.ID == id {
			return o.Epoch, true
		}
	}
	return 0, false
}

// delayedParamsArePinsOnly reports whether an item's params are its body's
// pins and nothing else, which the trigger-order check reads as no params:
// a pinned body does what it declares to the listed cards, or less.
func delayedParamsArePinsOnly(t *StackItem) bool {
	return delayedPinZoneOf(t.Body) != "" && reflect.DeepEqual(t.Params, EffectParams{Objects: t.Params.Objects})
}
