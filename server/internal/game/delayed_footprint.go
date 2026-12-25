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
}

// delayedTriggerAccessLocked describes a delayed trigger's item by its
// body's declaration, with the cards it lists as the steps' targets.
func (g *Game) delayedTriggerAccessLocked(t *StackItem, steps []FootprintStep) (triggerAccess, bool) {
	if !reflect.ValueOf(t.Params).IsZero() {
		return triggerAccess{}, false
	}
	v := reflect.ValueOf(t).Elem()
	ty := v.Type()
	for i := 0; i < v.NumField(); i++ {
		if !delayedItemPlainFields[ty.Field(i).Name] && !v.Field(i).IsZero() {
			return triggerAccess{}, false
		}
	}
	a := newTriggerAccess(t.Controller)
	var cards []uuid.UUID
	for _, ref := range t.Targets {
		if ref.Kind != TargetCard {
			return triggerAccess{}, false
		}
		// The body reads each listed card as it resolves.
		a.reads[ref.ID] = true
		cards = append(cards, ref.ID)
	}
	for _, s := range steps {
		if !g.addFootprintStepLocked(&a, t, s, cards) {
			return triggerAccess{}, false
		}
	}
	g.markRulesLocked(&a)
	a.steps = steps
	return a, true
}
