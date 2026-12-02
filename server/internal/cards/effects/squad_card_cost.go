package effects

import (
	"fmt"
	"reflect"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// squad_card_cost.go — squad with a cost that is not only mana (#6084):
// Thrill-Kill Disciple's "Squad—{1}, Discard a card" and Ruthless Radrat's
// "Squad—Exile four cards from your graveyard".
//
// Squad's cost may be paid any number of times (CR 702.157a). A mana-only
// squad cost is SquadMana. These two are the same optional cost keyed
// SquadKey, with a card-shaped half the cast path already pays once per
// payment:
//
//   - a discard rides cast_spell's discard_ids, and
//     validateAdditionalCostLocked walks the list per payment, so a cost
//     paid three times takes three cards;
//   - a graveyard exile rides exile_ids, and game.planExileCards sums the
//     clause's count over the payments, as planTapOthers sums a
//     replicate's taps, so a cost paid twice exiles eight cards.
//
// The paid count is the indices on the paid record either way, so the
// squad trigger (Squad) reads it unchanged. checkSquadCardCost holds the
// shape Register accepts.

// SquadDiscard is "Squad—<mana>, Discard a card" (Thrill-Kill Disciple):
// each payment charges `mana` and discards `n` cards of the caster's
// choice. `max` is the engine's cap on one announcement, SquadMana's.
func SquadDiscard(mana string, n, max int) game.AdditionalCost {
	c := SquadMana(mana, max)
	c.DiscardCards = n
	c.Label = "Squad—" + mana + ", " + discardLabel(n)
	if mana == "" {
		c.Label = "Squad—" + discardLabel(n)
	}
	return c
}

// SquadExileFromGraveyard is "Squad—Exile <label> from your graveyard"
// (Ruthless Radrat's "four cards"): each payment exiles `n` cards from the
// caster's graveyard. `max` is the engine's cap on one announcement, and
// the view caps the stepper at what the graveyard covers (CR 118.3).
func SquadExileFromGraveyard(n int, label string, max int) game.AdditionalCost {
	if max < 1 {
		max = 1
	}
	return game.AdditionalCost{
		Optional:   true,
		Key:        SquadKey,
		ExileCards: ExileCardsFromGraveyard(n, label, nil),
		Repeat:     max,
		Label:      "Squad—Exile " + label + " from your graveyard",
	}
}

// checkSquadCardCost is Register's guard for a squad cost with a
// card-shaped half (#6084). It refuses:
//
//   - a squad cost that both discards and exiles, or names anything else
//     (a sacrifice, a tap, life): each would need its own per-payment walk;
//   - a discard that is narrowed, random, X-sized or the whole hand;
//   - an exile that is not a fixed count of cards from the graveyard (an
//     X count, collect evidence, any number, a linked or processing
//     clause): the per-payment sum is only sound for a fixed count;
//   - a squad exile beside any other graveyard exile in the cast's plan,
//     which would share the one exile_ids list.
func checkSquadCardCost(spec Spec) {
	exiles := 0
	for _, oc := range spec.OptionalCosts {
		if oc.Key != SquadKey || (oc.DiscardCards == 0 && oc.ExileCards == nil) {
			continue
		}
		where := fmt.Sprintf("%q squad cost %q", spec.Name, oc.Label)
		rest := oc
		rest.DiscardCards, rest.ExileCards = 0, nil
		if oc.DiscardCards != 0 && oc.ExileCards != nil {
			panic("effects.Register: " + where + " both discards and exiles — build one with SquadDiscard or SquadExileFromGraveyard")
		}
		if rest.CardsDemanded() || rest.Targets != nil || rest.MinX != 0 || rest.AsThoughFlash || !rest.Waterbend.Empty() {
			panic("effects.Register: " + where + " names something besides its discard or graveyard exile")
		}
		if oc.DiscardCards < 0 || (oc.DiscardCards > 0 && (oc.DiscardFiltered() || oc.DiscardAtRandom || oc.DiscardX || oc.DiscardHand)) {
			panic("effects.Register: " + where + " discards other than a fixed number of cards of the caster's choice")
		}
		ec := oc.ExileCards
		if ec == nil {
			continue
		}
		exiles++
		shape := *ec
		shape.N, shape.Label, shape.From, shape.Match = 0, "", "", nil
		if ec.N < 1 || ec.Zone() != game.ZoneGraveyard || !reflect.DeepEqual(shape, game.ExileCost{}) {
			panic("effects.Register: " + where + " exiles other than a fixed number of cards from the graveyard — build it with SquadExileFromGraveyard")
		}
		checkCastExileCardsClause(spec.Name, "squad cost", ec)
	}
	if exiles == 0 {
		return
	}
	others := 0
	for _, oc := range spec.OptionalCosts {
		if oc.ExileCards != nil {
			others++
		}
	}
	if ac := spec.AdditionalCost; ac != nil {
		for _, b := range append([]game.AdditionalCost{*ac}, ac.Either...) {
			if b.ExileCards != nil {
				others++
			}
		}
	}
	if others > 1 {
		panic(fmt.Sprintf("effects.Register: %q pairs a squad graveyard exile with another graveyard exile — they share exile_ids", spec.Name))
	}
}
