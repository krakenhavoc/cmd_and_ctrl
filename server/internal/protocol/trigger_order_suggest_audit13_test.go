package protocol

import (
	"reflect"
	"strings"
	"testing"
)

// The trigaudit13 audit (lockstep games on develop e9c640130 with
// feat/trigaudit12-1, seeds 700000 + 100 × table + game).

// #7390: Moldgraf Monstrosity's "When this creature dies, exile it, then
// return two creature cards at random from your graveyard to the
// battlefield" resolved before Nightmare Shepherd's "you may exile it.
// If you do, create a token that's a copy of that creature" (seed
// 700705, turn 11). Once Moldgraf has exiled itself the Shepherd finds
// nothing and makes no token; with the Shepherd first, Moldgraf's exile
// finds nothing, but its "then return" still happens (no "if you do",
// CR 608.2c). The Shepherd's "may" lets the player decline. Neither its
// "exile it. If you do" nor Moldgraf's "exile it, then" was read.
func TestSuggestTriggerOrderShepherdTakesTheDyingCardBeforeItsOwnExile(t *testing.T) {
	moldgraf := [2]string{"Moldgraf Monstrosity — exile it, then return two creature cards at random from your graveyard to the battlefield",
		"When this creature dies, exile it, then return two creature cards at random from your graveyard to the battlefield."}
	shepherd := [2]string{"Nightmare Shepherd — exile it; if you do, create a 1/1 Nightmare token copy",
		"Whenever another nontoken creature you control dies, you may exile it. If you do, create a token that's a copy of that creature, except it's 1/1 and it's a Nightmare in addition to its other types."}
	kinzu := [2]string{"Kinzu of the Bleak Coven — you may pay 2 life and exile it; if you do, create a 1/1 token copy with toxic 1",
		"Whenever another nontoken creature you control dies, you may pay 2 life and exile it. If you do, create a token that's a copy of that creature, except it's 1/1 and has toxic 1."}
	rider := [2]string{"Murderous Rider — put it on the bottom of its owner's library",
		"When this creature dies, put it on the bottom of its owner's library."}
	plunderer := [2]string{"Pitiless Plunderer — create a Treasure",
		"Whenever another creature you control dies, create a Treasure token. (It's an artifact with \"{T}, Sacrifice this token: Add one mana of any color.\")"}

	for _, tc := range []struct {
		name        string
		take, other [2]string
		why         string
	}{
		{"the audit's batch", shepherd, moldgraf, "an optional take of a dying card before another exile of it"},
		{"Kinzu's paid take", kinzu, moldgraf, "an optional take of a dying card before another exile of it"},
		{"Nightmare Shepherd before Murderous Rider", shepherd, rider, "an optional take of a dying card before its own move"},
	} {
		got, sorted := suggestFor(40, tc.other, tc.take)
		if !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
			t.Errorf("%s: order %v (sorted %v), want the take (1) first; traits %+v / %+v",
				tc.name, got, sorted, traitsOf(tc.other), traitsOf(tc.take))
			continue
		}
		if why := TriggerOrderSuggestedWhy([]TriggerTraits{traitsOf(tc.take), traitsOf(tc.other)}, 40); !strings.Contains(why, tc.why) {
			t.Errorf("%s: why %q, want %q", tc.name, why, tc.why)
		}
	}
	// The Shepherd and a Treasure maker share nothing: no reorder.
	if got, sorted := suggestFor(40, plunderer, shepherd); sorted {
		t.Errorf("Pitiless Plunderer and Nightmare Shepherd: reordered to %v", got)
	}
	// Moldgraf's exile of itself is a plain exile; the Shepherd's is a take.
	if tr := traitsOf(moldgraf); !tr.ExilesDyingCard || tr.TakesDyingCard {
		t.Errorf("Moldgraf Monstrosity: ExilesDyingCard %v TakesDyingCard %v, want true false", tr.ExilesDyingCard, tr.TakesDyingCard)
	}
	if tr := traitsOf(shepherd); !tr.TakesDyingCard || tr.ExilesDyingCard {
		t.Errorf("Nightmare Shepherd: TakesDyingCard %v ExilesDyingCard %v, want true false", tr.TakesDyingCard, tr.ExilesDyingCard)
	}
}
