package protocol

import (
	"reflect"
	"testing"
)

// #8472: discover casts the card it finds (CR 701.57a), and that spell
// resolves before the rest of the batch, so Pantlaza, Sun-Favored's
// discover goes after its controller's own Wakening Sun's Avatar: in seed
// 11010100 (data110, turn 20) the discover first cast Hornet Nest, which
// the Avatar then destroyed.
func TestSuggestTriggerOrderDiscoverAfterYourDestroyAll(t *testing.T) {
	pantlaza := [2]string{"Pantlaza, Sun-Favored — discover X",
		"Whenever Pantlaza or another Dinosaur you control enters, you may discover X, where X is that creature's toughness. Do this only once each turn. (Exile cards from the top of your library until you exile a nonland card with that mana value or less. Cast it without paying its mana cost or put it into your hand. Put the rest on the bottom in a random order.)"}
	avatar := [2]string{"Wakening Sun's Avatar — destroy all non-Dinosaur creatures",
		"When this creature enters, if you cast it from your hand, destroy all non-Dinosaur creatures."}
	if got, sorted := suggestFor(30, pantlaza, avatar); !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
		t.Errorf("order %v (sorted %v): the Avatar's destroy-all must resolve before Pantlaza's discover", got, sorted)
	}
	if tr := traitsOf(pantlaza); !tr.MakesCreatures || !tr.MakesOwnCreature || tr.MakesTokens {
		t.Errorf("discover read as %+v, want a maker of its controller's creature and no token", tr)
	}
	// Seed 11010103, turn 14: the same with Rampaging Ferocidon and
	// Garruk's Uprising in the batch.
	ferocidon := [2]string{"Rampaging Ferocidon — 1 damage to that creature's controller",
		"Whenever another creature enters, this creature deals 1 damage to that creature's controller."}
	uprising := [2]string{"Garruk's Uprising — draw a card", ""}
	got, _ := suggestFor(30, ferocidon, pantlaza, uprising, avatar)
	if indexOf(got, 3) > indexOf(got, 1) {
		t.Errorf("order %v: the Avatar must resolve before Pantlaza's discover", got)
	}
	// Cascade's keyword trigger is read the same way, and Kozilek's
	// Return's damage to each creature goes first as well (#7159).
	cascade := [2]string{"Bloodbraid Challenger — cascade", ""}
	if tr := traitsOf(cascade); !tr.MakesOwnCreature {
		t.Errorf("cascade read as %+v, want a maker of its controller's creature", tr)
	}
	kozilek := [2]string{"Kozilek's Return — exile it from your graveyard; if you do, it deals 5 damage to each creature",
		"Whenever you cast an Eldrazi creature spell with mana value 7 or greater, you may exile Kozilek's Return from your graveyard. If you do, Kozilek's Return deals 5 damage to each creature."}
	if got, sorted := suggestFor(30, cascade, kozilek); !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
		t.Errorf("order %v (sorted %v): the damage to each creature must resolve before the cascade", got, sorted)
	}
	// A discover beside a trigger it can't change keeps the declared order.
	if got, sorted := suggestFor(30, pantlaza, uprising); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
		t.Errorf("order %v (sorted %v): want the batch kept", got, sorted)
	}
}

// #8473: Salvation Colossus's pump reaches only the creatures there as it
// resolves (CR 611.2c), and Satya, Aetherflux Genius's token is a copy of
// "up to one other target nontoken creature you control", a creature (CR
// 707.2), so Satya's copy goes first (seeds 11010503, 11010500, 11010501).
func TestSuggestTriggerOrderSatyaCopyBeforeATeamPump(t *testing.T) {
	colossus := [2]string{"Salvation Colossus — other creatures get +2/+2 and indestructible",
		"Whenever you attack, other creatures you control get +2/+2 and gain indestructible until end of turn."}
	satya := [2]string{"Satya, Aetherflux Genius — create a tapped and attacking token copy; you get {E}{E}",
		"Whenever Satya attacks, create a tapped and attacking token that's a copy of up to one other target nontoken creature you control. You get {E}{E} (two energy counters). At the beginning of the next end step, sacrifice that token unless you pay an amount of {E} equal to its mana value."}
	if got, sorted := suggestFor(30, colossus, satya); !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
		t.Errorf("order %v (sorted %v): Satya's copy must resolve before the Colossus's pump", got, sorted)
	}
	if tr := traitsOf(satya); !tr.MakesCreatures || !tr.MakesAttackers {
		t.Errorf("Satya read as %+v, want a maker of an attacking creature", tr)
	}
	kharasha := [2]string{"Kharasha Foothills — for each other opponent, you may create a token copy of the attacker tapped and attacking them",
		"Whenever a creature you control attacks a player, for each other opponent, you may create a token that's a copy of that creature, tapped and attacking that opponent. Exile those tokens at the beginning of the next end step."}
	got, _ := suggestFor(30, colossus, kharasha, satya)
	if indexOf(got, 0) != 2 {
		t.Errorf("order %v: the Colossus's pump must resolve after both copies", got)
	}
}

func indexOf(order []int, i int) int {
	for k, v := range order {
		if v == i {
			return k
		}
	}
	return -1
}
