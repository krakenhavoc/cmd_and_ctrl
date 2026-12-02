package effects

import (
	"fmt"
	"reflect"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// optional_graveyard_exile.go — "As an additional cost to cast this
// spell, you may exile a creature card from your graveyard" (#6092,
// Redemptor Dreadnought's Fallen Warrior).
//
// The cost is an optional cost (ADR 0073) keyed OptionalGraveyardExileKey
// whose one component is a fixed-count graveyard exile linked to the
// spell (ExileCost.LinkToSource). The cast path already pays it: the
// cards ride cast_spell's exile_ids, game.planExileCards reads the clause
// off the announced optional cost, and the payer stamps each card
// "exiled with" the spell object, which the permanent it becomes
// inherits (relinkCostExilesLocked, CR 607.2q), as it does for Gorex,
// the Tombshell's mandatory exile. The view ships the offer's
// exile_cost_n / exile_cost_label / exile_cost_options (the squad
// exile's fields, #6084), so the client's picker is the one it already
// opens for a ticked offer that exiles graveyard cards.

// OptionalGraveyardExileKey is the optional-cost key of "you may exile
// <cards> from your graveyard" as an additional cost to cast. An on-disk
// identity (it rides the announcement and the permanent's provenance):
// never renamed, never reused.
const OptionalGraveyardExileKey = "exile-from-graveyard"

// OptionalExileFromGraveyardLinked is "As an additional cost to cast this
// spell, you may exile <label> from your graveyard" where a later ability
// reads the card "exiled with" the permanent (Redemptor Dreadnought,
// #6092): an optional cost that exiles `n` cards from the caster's
// graveyard that `match` accepts (nil is any card), each linked to the
// spell and then to the permanent it becomes (CR 607.2q). Taking the
// offer names exactly `n` cards on cast_spell's exile_ids; declining it
// exiles nothing.
func OptionalExileFromGraveyardLinked(n int, label string, match func(game.Card) bool) game.AdditionalCost {
	ec := ExileCardsFromGraveyard(n, label, match)
	ec.LinkToSource = true
	return game.AdditionalCost{
		Optional:   true,
		Key:        OptionalGraveyardExileKey,
		ExileCards: ec,
		Label:      "Exile " + label + " from your graveyard",
	}
}

// checkOptionalGraveyardExile is Register's guard for an optional cost
// keyed OptionalGraveyardExileKey (#6092). It refuses:
//
//   - a clause that is not a fixed count of cards from the graveyard
//     linked to the spell (OptionalExileFromGraveyardLinked's shape): an
//     X count, any number, collect evidence or processing is another
//     cost's;
//   - anything beside the exile (mana, a discard, a repeat, targets);
//   - a second graveyard exile anywhere in the cast's plan, which would
//     share the one exile_ids list.
func checkOptionalGraveyardExile(spec Spec) {
	seen := 0
	for _, oc := range spec.OptionalCosts {
		if oc.Key != OptionalGraveyardExileKey {
			continue
		}
		seen++
		where := fmt.Sprintf("%q optional cost %q", spec.Name, oc.Label)
		ec := oc.ExileCards
		if ec == nil {
			panic("effects.Register: " + where + " is keyed as a graveyard exile but exiles nothing — build it with OptionalExileFromGraveyardLinked")
		}
		shape := *ec
		shape.N, shape.Label, shape.From, shape.Match, shape.LinkToSource = 0, "", "", nil, false
		if ec.N < 1 || ec.Zone() != game.ZoneGraveyard || !ec.LinkToSource || !reflect.DeepEqual(shape, game.ExileCost{}) {
			panic("effects.Register: " + where + " exiles other than a fixed number of linked cards from the graveyard — build it with OptionalExileFromGraveyardLinked")
		}
		rest := oc
		rest.ExileCards, rest.Key, rest.Label, rest.Optional = nil, "", "", false
		if !rest.Empty() || oc.Repeat > 1 || oc.MinX != 0 || rest.Targets != nil || rest.AsThoughFlash || !rest.Waterbend.Empty() {
			panic("effects.Register: " + where + " names something besides its graveyard exile")
		}
		checkCastExileCardsClause(spec.Name, "optional cost", ec)
	}
	if seen == 0 {
		return
	}
	exiles := 0
	for _, oc := range spec.OptionalCosts {
		if oc.ExileCards != nil {
			exiles++
		}
	}
	if ac := spec.AdditionalCost; ac != nil {
		for _, b := range append([]game.AdditionalCost{*ac}, ac.Either...) {
			if b.ExileCards != nil {
				exiles++
			}
		}
	}
	if exiles > 1 {
		panic(fmt.Sprintf("effects.Register: %q pairs an optional graveyard exile with another graveyard exile — they share exile_ids", spec.Name))
	}
}
