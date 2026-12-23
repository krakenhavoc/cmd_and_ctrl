package protocol

import (
	"reflect"
	"strings"
	"testing"
)

var (
	kozileksReturn = [2]string{"Kozilek's Return — you may exile this card from your graveyard. If you do, this card deals 5 damage to each creature",
		"Whenever you cast an Eldrazi creature spell with mana value 7 or greater, you may exile this card from your graveyard. If you do, this card deals 5 damage to each creature."}
	artisanOfKozilek = [2]string{"Artisan of Kozilek — return target creature card from your graveyard to the battlefield",
		"When you cast this spell, you may return target creature card from your graveyard to the battlefield."}
)

// #7159, owner decision (2026-12-22): damage dealt to each creature goes
// before a trigger that puts its controller's creature onto the
// battlefield, the counterpart of #7103 (a counter on your creature
// first). The trigaudit2 audit had Artisan of Kozilek's reanimation
// resolve before the same player's Kozilek's Return (seed 160510, turn
// 10), so the returned creature was dealt the 5 damage too.
func TestSuggestTriggerOrderDamageToEachBeforeYourNewCreature(t *testing.T) {
	if tr := traitsOf(artisanOfKozilek); !tr.MakesOwnCreature {
		t.Errorf("Artisan of Kozilek's reanimation not read as putting its controller's creature onto the battlefield")
	}
	if !traitsOf(kozileksReturn).DamagesEachCreature {
		t.Errorf("Kozilek's Return not read as damage to each creature")
	}
	got, sorted := suggestFor(30, artisanOfKozilek, kozileksReturn)
	if !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
		t.Fatalf("order %v (sorted %v): Kozilek's Return's damage must resolve before Artisan of Kozilek's return", got, sorted)
	}
	if why := TriggerOrderSuggestedWhy([]TriggerTraits{traitsOf(kozileksReturn), traitsOf(artisanOfKozilek)}, 30); !strings.Contains(why, "damage to each creature before your new creatures") {
		t.Errorf("why %q does not name the rule", why)
	}
	if got, sorted := suggestFor(30, kozileksReturn, artisanOfKozilek); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
		t.Errorf("order %v (sorted %v): the damage was first and must stay first", got, sorted)
	}

	// Other makers of the controller's own creatures: a token, a put
	// from the hand, a manifest, a return of a dying creature.
	swordtooth := [2]string{"Raging Swordtooth — 1 damage to each other creature",
		"When this creature enters, it deals 1 damage to each other creature."}
	for _, own := range [][2]string{
		{"Ophiomancer-like — create a 1/1 black Snake creature token with deathtouch",
			"At the beginning of each upkeep, create a 1/1 black Snake creature token with deathtouch."},
		{"Kodama of the East Tree — put a permanent card from your hand onto the battlefield",
			"Whenever another nontoken permanent you control enters, if it wasn't put onto the battlefield with this ability, you may put a permanent card with equal or lesser mana value from your hand onto the battlefield."},
		{"Curator Beastie — manifest dread",
			"Whenever this creature or another nontoken creature you control dies, manifest dread."},
		{"Valkyrie's Call — return that card to the battlefield under its owner's control with a +1/+1 counter on it",
			"Whenever a nontoken, non-Angel creature you control dies, return that card to the battlefield under its owner's control with a +1/+1 counter on it."},
	} {
		if got, sorted := suggestFor(30, own, swordtooth); !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
			t.Errorf("%s: order %v (sorted %v), want the damage first", own[0], got, sorted)
		}
	}

	// A maker of another player's creature, and a copy of a creature the
	// sweep may kill first (Benthic Anomaly, seed 160512 turn 11), keep
	// their places.
	for _, kept := range [][2]string{
		{"Benthic Anomaly — create a token that's a copy of one of those creatures",
			"When you cast this spell, for each opponent, choose a creature that player controls. Create a token that's a copy of one of those creatures, except its power is equal to the total power of those creatures, its toughness is equal to the total toughness of those creatures, and it's a colorless Eldrazi creature."},
		{"Hunted Horror-like — target opponent creates two 3/3 green Centaur creature tokens",
			"Whenever this creature attacks, target opponent creates two 3/3 green Centaur creature tokens with protection from black."},
		{"Forbidden Orchard — target opponent creates a 1/1 colorless Spirit creature token",
			"Whenever you tap this land for mana, target opponent creates a 1/1 colorless Spirit creature token."},
		{"Necromantic Selection-like — return target creature card from a graveyard to the battlefield under its owner's control",
			"Whenever this creature attacks, return target creature card from a graveyard to the battlefield under its owner's control."},
	} {
		if traitsOf(kept).MakesOwnCreature {
			t.Errorf("%s read as putting its controller's creature onto the battlefield", kept[0])
		}
		if got, sorted := suggestFor(30, kept, swordtooth); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
			t.Errorf("%s: order %v (sorted %v), want the batch kept", kept[0], got, sorted)
		}
	}

	// A one-sided sweep spares the new creature anyway.
	hellrider := [2]string{"Hellrider-like — 1 damage to each creature your opponents control",
		"Whenever this creature attacks, it deals 1 damage to each creature your opponents control."}
	if got, sorted := suggestFor(30, artisanOfKozilek, hellrider); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
		t.Errorf("order %v (sorted %v): a sweep of only the opponents' creatures must keep its place", got, sorted)
	}
}
