package game

import (
	"reflect"
)

// mana_spend_rider_footprint.go — the footprint of a "when that mana is
// spent" trigger (#8157, ADR 0018's amendment of 2026-12-25 for it). A
// spend rider's trigger has no catalog row: its item is keyed under
// manaRiderDispatchBody by its registry key (Params.Name), so it is read
// the way a delayed trigger's body declaration is (delayed_footprint.go),
// from ManaSpendTrigger.Footprint. Path of Ancestry's "scry 1" beside
// Edgar Markov's eminence token asked on every Vampire cast until then.
//
// Every registered trigger that declares one has a case in the catalog's
// conformance test (cards/effects/tests/ex/footprint_conformance_rider_test.go),
// which resolves the real item and fails on anything it changes or emits
// outside the declaration.

// manaRiderItemPlainFields are the StackItem fields manaRiderItem sets:
// the engine's stamps, the controller, the label, the body, its key and
// the spell paid for. An item with anything else is not one the
// declaration describes.
var manaRiderItemPlainFields = map[string]bool{
	"ID": true, "Kind": true, "Controller": true, "Owner": true,
	"SourceCardID": true, "SourceObject": true, "Label": true,
	"Effect": true, "Body": true, "Params": true, "Payload": true, "Seq": true, "Ordered": true,
}

// manaRiderTriggerAccessLocked describes a spend rider's item by its
// registered trigger's footprint. The spell or ability the mana paid for
// (Payload[0]) counts as read: the effect is handed it.
//
// Caller must hold g.mu.
func (g *Game) manaRiderTriggerAccessLocked(t *StackItem) (triggerAccess, bool) {
	rider, ok := ManaSpendTriggerFor(t.Params.Name)
	if !ok || len(rider.Footprint) == 0 || rider.Targets != nil {
		return triggerAccess{}, false
	}
	if !reflect.DeepEqual(t.Params, EffectParams{Name: t.Params.Name}) {
		return triggerAccess{}, false
	}
	if len(t.Payload) != 1 || t.Payload[0].Kind != TargetCard {
		return triggerAccess{}, false
	}
	v := reflect.ValueOf(t).Elem()
	ty := v.Type()
	for i := 0; i < v.NumField(); i++ {
		if !manaRiderItemPlainFields[ty.Field(i).Name] && !v.Field(i).IsZero() {
			return triggerAccess{}, false
		}
	}
	a := newTriggerAccess(t.Controller)
	a.reads[t.Payload[0].ID] = true
	for _, s := range rider.Footprint {
		if !g.addFootprintStepLocked(&a, t, s, nil) {
			return triggerAccess{}, false
		}
	}
	g.markRulesLocked(&a)
	a.steps = append(rider.Footprint[:len(rider.Footprint):len(rider.Footprint)], a.folded...)
	return a, true
}
