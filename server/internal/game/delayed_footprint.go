package game

import (
	"reflect"
	"sort"

	"github.com/google/uuid"
)

// delayed_footprint.go — the footprint of a delayed trigger's body
// (#8038, ADR 0018's amendment of 2026-12-24 for it). A delayed trigger
// (CR 603.7) has no catalog row: its stack item is keyed by its body,
// as an engine keyword trigger's is (keyedBodyFootprints), and carries
// the cards it was created about as its card targets. Without a
// footprint every batch it joins asked for an order: a Kiki-Jiki token's
// "sacrifice it at the beginning of the next end step" beside God-
// Pharaoh's Statue's drain, an unearthed creature's exile beside a
// draw.
//
// A body declares what it does beside its registration, the way
// Removes declares what it takes off the battlefield:
//
//	SacrificeListedCardsBody = game.SimpleDelayedBody("sacrifice/listed-cards", fn).
//		Removes(game.RemovedBySacrifice).Footprint(game.FootprintStep{Kind: game.FootprintSacrificeTargets})
//
// The declaration is read only for an item that is exactly what the
// delayed trigger makes (delayedTriggerAccessLocked), and every body that
// declares one has a case in the catalog's conformance test
// (cards/effects/tests/ex/footprint_conformance_delayed_test.go), which
// resolves the real body and fails on anything it changes or emits
// outside the declaration.

// delayedBodyFootprints is the declaration per body key, filled at init
// beside effectBodies under the same lock and never reached from a Game.
var delayedBodyFootprints = map[string][]FootprintStep{}

// Footprint declares what the body does, for the trigger-order check, and
// returns r so it can follow the registration.
func (r BodyRef) Footprint(steps ...FootprintStep) BodyRef {
	if r.key == "" {
		panic("game: Footprint on a body that is not registered")
	}
	if len(steps) == 0 {
		panic("game: Footprint with no steps on " + r.key)
	}
	effectRegistryMu.Lock()
	defer effectRegistryMu.Unlock()
	delayedBodyFootprints[r.key] = append([]FootprintStep(nil), steps...)
	return r
}

// delayedBodyObjectKeyed holds the bodies whose declaration is read off
// the one object the trigger names in Params.Object rather than off a
// card list (#8214): Sneak Attack's "sacrifice the creature at the
// beginning of the next end step", which reads that object only while it
// is still the same object (CR 400.7). Filled at init beside
// delayedBodyFootprints and never reached from a Game.
var delayedBodyObjectKeyed = map[string]bool{}

// FootprintOfObject is Footprint for a body that acts on the object its
// trigger names in Params.Object and reads no other param. The check
// reads that object as the steps' one listed card, and refuses an item
// whose Params carry anything else.
func (r BodyRef) FootprintOfObject(steps ...FootprintStep) BodyRef {
	r = r.Footprint(steps...)
	effectRegistryMu.Lock()
	defer effectRegistryMu.Unlock()
	delayedBodyObjectKeyed[r.key] = true
	return r
}

// delayedBodyIgnoresEvent holds the bodies that read nothing of the event
// that fired their trigger (#10216): Animate Dead's and Necromancy's "when
// this Aura leaves the battlefield, that creature's controller sacrifices
// it", whose item carries the Aura's exit as its trigger and payload. Filled
// at init beside delayedBodyFootprints and never reached from a Game.
var delayedBodyIgnoresEvent = map[string]bool{}

// IgnoresItsEvent marks a body with a declared footprint that reads neither
// its item's Trigger nor its Payload, so an event-fired instance is read by
// the declaration as an instance fired at a step is.
func (r BodyRef) IgnoresItsEvent() BodyRef {
	if _, ok := delayedBodyFootprintOf(r.key); !ok {
		panic("game: IgnoresItsEvent on a body with no footprint: " + r.key)
	}
	effectRegistryMu.Lock()
	defer effectRegistryMu.Unlock()
	delayedBodyIgnoresEvent[r.key] = true
	return r
}

// delayedBodyIgnoresItsEvent reports IgnoresItsEvent, through its alias.
func delayedBodyIgnoresItsEvent(key string) bool {
	effectRegistryMu.RLock()
	defer effectRegistryMu.RUnlock()
	return delayedBodyIgnoresEvent[resolveEffectAlias(key)]
}

// delayedBodyIsObjectKeyed reports whether a body's declaration is read
// off Params.Object, through its alias.
func delayedBodyIsObjectKeyed(key string) bool {
	effectRegistryMu.RLock()
	defer effectRegistryMu.RUnlock()
	return delayedBodyObjectKeyed[resolveEffectAlias(key)]
}

// DelayedBodyIsObjectKeyed is delayedBodyIsObjectKeyed, for tests.
func DelayedBodyIsObjectKeyed(key string) bool {
	return delayedBodyIsObjectKeyed(key)
}

// delayedBodyControllerKeyed holds the bodies whose declaration acts on
// the player their trigger names in Params.Player, read only while that
// player is the item's controller (the monarch's end-step draw, #8461).
// Filled at init beside delayedBodyFootprints and never reached from a
// Game.
var delayedBodyControllerKeyed = map[string]bool{}

// FootprintOfController is Footprint for a body that acts on the player
// its trigger names in Params.Player and reads no other param. The steps
// are the item's controller's, so the check reads the item only while
// Params is exactly that player.
func (r BodyRef) FootprintOfController(steps ...FootprintStep) BodyRef {
	r = r.Footprint(steps...)
	effectRegistryMu.Lock()
	defer effectRegistryMu.Unlock()
	delayedBodyControllerKeyed[r.key] = true
	return r
}

// delayedBodyIsControllerKeyed reports whether a body's declaration is
// read off Params.Player, through its alias.
func delayedBodyIsControllerKeyed(key string) bool {
	effectRegistryMu.RLock()
	defer effectRegistryMu.RUnlock()
	return delayedBodyControllerKeyed[resolveEffectAlias(key)]
}

// DelayedBodyIsControllerKeyed is delayedBodyIsControllerKeyed, for tests.
func DelayedBodyIsControllerKeyed(key string) bool {
	return delayedBodyIsControllerKeyed(key)
}

// DelayedBodyIsEpochKeyed reports whether a body checks its listed cards
// against the epoch in Params.Amount (blitz, dash; #9098), for tests.
func DelayedBodyIsEpochKeyed(key string) bool {
	return delayedRemovalOf(key).epochIsAmount
}

// delayedBodyFootprintOf is the declaration for a body key, through its
// alias.
func delayedBodyFootprintOf(key string) ([]FootprintStep, bool) {
	if key == "" {
		return nil, false
	}
	effectRegistryMu.RLock()
	defer effectRegistryMu.RUnlock()
	steps, ok := delayedBodyFootprints[resolveEffectAlias(key)]
	return steps, ok
}

// DelayedBodyFootprint is the declared footprint of a delayed trigger's
// body, for tests.
func DelayedBodyFootprint(key string) ([]FootprintStep, bool) {
	return delayedBodyFootprintOf(key)
}

// DelayedFootprintBodies lists the bodies that declare a footprint, for
// the conformance test.
func DelayedFootprintBodies() []string {
	effectRegistryMu.RLock()
	defer effectRegistryMu.RUnlock()
	out := make([]string, 0, len(delayedBodyFootprints))
	for k := range delayedBodyFootprints {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// delayedItemPlainFields are the StackItem fields DelayedTrigger.stackItem
// sets: the engine's stamps, the controller, the label, the body and the
// listed cards as card targets. An item with anything else (a Params the
// body reads, a payload, X, modes, a source turned over) is not one the
// declaration describes.
var delayedItemPlainFields = map[string]bool{
	"ID": true, "Kind": true, "Controller": true, "Owner": true,
	"SourceCardID": true, "SourceObject": true, "Label": true,
	"Effect": true, "Body": true, "Targets": true, "Seq": true, "Ordered": true,
	// #10158: it says the Targets are the trigger's listed cards, which is
	// how the footprint below reads them already.
	"TargetsAreObjects": true,
}

// delayedStepsReadTheirExit reports steps one of which reads the
// triggering exit's creature (AmountFromDepartedSubjectPower).
func delayedStepsReadTheirExit(steps []FootprintStep) bool {
	for _, s := range steps {
		if s.AmountFromDepartedSubjectPower {
			return true
		}
	}
	return false
}

// delayedPayloadIsTheExit reports an event-fired delayed item whose
// trigger is an exit and whose payload is nothing but the card it names.
func delayedPayloadIsTheExit(t *StackItem) bool {
	if t.Trigger == nil || t.Trigger.Event.Kind != EventLTB || t.Trigger.Event.CardID == uuid.Nil {
		return false
	}
	switch len(t.Payload) {
	case 0:
		return true
	case 1:
		return t.Payload[0].Kind == TargetCard && t.Payload[0].ID == t.Trigger.Event.CardID
	}
	return false
}

// delayedTriggerAccessLocked describes a delayed trigger's item by its
// body's declaration, with the cards it lists as the steps' targets.
func (g *Game) delayedTriggerAccessLocked(t *StackItem, steps []FootprintStep) (triggerAccess, bool) {
	var object uuid.UUID
	paramsChecked := false
	if delayedBodyIsObjectKeyed(t.Body) {
		// The object the body acts on, and nothing else in Params.
		o := t.Params.Object
		if o.ID == uuid.Nil || !reflect.DeepEqual(t.Params, EffectParams{Object: o}) {
			return triggerAccess{}, false
		}
		object = o.ID
	} else if delayedRemovalOf(t.Body).epochIsAmount {
		// Blitz's sacrifice and dash's return (#9098): Params.Amount is the
		// ObjectEpoch of the listed card, and Params carries nothing else.
		// The body acts only while the card is still that object, so the
		// steps describe at most what it does.
		if !reflect.DeepEqual(t.Params, EffectParams{Amount: t.Params.Amount}) {
			return triggerAccess{}, false
		}
		paramsChecked = true
	} else if delayedBodyIsControllerKeyed(t.Body) {
		// The player the body acts on is the controller, and Params
		// carries nothing else (#8461).
		if !reflect.DeepEqual(t.Params, EffectParams{Player: t.Controller}) {
			return triggerAccess{}, false
		}
		paramsChecked = true
	} else if delayedParamsArePinsOnly(t) || delayedParamsAreTurnFloorOnly(t) {
		paramsChecked = true
	} else if !reflect.ValueOf(t.Params).IsZero() {
		return triggerAccess{}, false
	}
	v := reflect.ValueOf(t).Elem()
	ty := v.Type()
	for i := 0; i < v.NumField(); i++ {
		name := ty.Field(i).Name
		if name == "Params" && (object != uuid.Nil || paramsChecked) {
			continue // checked above
		}
		if (name == "Trigger" || name == "Payload") && delayedBodyIgnoresItsEvent(t.Body) {
			continue // #10216: the body reads neither.
		}
		if (name == "Trigger" || name == "Payload") && delayedStepsReadTheirExit(steps) && delayedPayloadIsTheExit(t) {
			// An event-fired body that counts off the creature its exit
			// names (Infested Thrinax, #10216): the step reads it, and
			// the payload is that creature (dispatchEventDelayedTriggerLocked).
			continue
		}
		if !delayedItemPlainFields[name] && !v.Field(i).IsZero() {
			return triggerAccess{}, false
		}
	}
	a := newTriggerAccess(t.Controller)
	var cards []uuid.UUID
	for _, ref := range t.Targets {
		if ref.Kind != TargetCard {
			return triggerAccess{}, false
		}
		if g.pinnedCardGoneLocked(t, ref.ID) {
			continue
		}
		// The body reads each listed card as it resolves.
		a.reads[ref.ID] = true
		cards = append(cards, ref.ID)
	}
	if object != uuid.Nil {
		// Read whether or not it is still that object: if it has left and
		// come back, the body does nothing to it, and the steps describe
		// more than it does.
		a.reads[object] = true
		cards = append(cards, object)
	}
	a.exileOnly = len(steps) > 0
	for _, s := range steps {
		if !g.addFootprintStepLocked(&a, t, s, cards) {
			return triggerAccess{}, false
		}
		a.exileOnly = a.exileOnly && (s.Kind == FootprintExileTargets || s.Kind == FootprintWarpExile)
	}
	g.markRulesLocked(&a)
	a.steps = append(steps[:len(steps):len(steps)], a.folded...)
	return a, true
}

// delayedItemsListDifferentCards reports whether every item is a delayed
// trigger whose body declares a footprint, and two of them differ in the
// cards they list or the params they carry (#8215). Such items share a
// source and a label without being copies of one trigger, so the sub-PR 8
// skip (identicalItems) does not speak for them.
func delayedItemsListDifferentCards(items []*StackItem) bool {
	for _, t := range items {
		if _, ok := delayedBodyFootprintOf(t.Body); !ok {
			return false
		}
	}
	for _, t := range items[1:] {
		if t.Body != items[0].Body || !reflect.DeepEqual(t.Targets, items[0].Targets) || !reflect.DeepEqual(t.Params, items[0].Params) {
			return true
		}
	}
	return false
}
