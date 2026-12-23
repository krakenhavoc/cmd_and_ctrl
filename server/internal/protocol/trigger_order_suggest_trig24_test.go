package protocol

import (
	"reflect"
	"strings"
	"testing"
)

// #7453, from the trig24 audit (lockstep heuristic games on
// feat/trig23-1, hand cube, seeds 880507 turn 11 and 880305 turn 6).
// Labels are the engine's, ability texts the printed lines.

var (
	trig24April = [2]string{"April O'Neil, Hacktivist — draw a card for each card type among spells you've cast this turn",
		"At the beginning of your end step, draw a card for each card type among spells you've cast this turn."}
	trig24Manabond = [2]string{"Manabond — reveal your hand, put all land cards from it onto the battlefield, then discard your hand",
		"At the beginning of your end step, you may reveal your hand and put all land cards from it onto the battlefield. If you do, discard your hand."}
	trig24Smellerbee = [2]string{"Smellerbee, Rebel Fighter — you may discard your hand; if you do, draw cards equal to the number of attacking creatures",
		"Whenever Smellerbee attacks, you may discard your hand. If you do, draw cards equal to the number of attacking creatures."}
	trig24Wolf = [2]string{"Wolf of Devil's Breach — you may pay {1}{R} and discard a card: damage to target creature or planeswalker equal to its mana value",
		"Whenever this creature attacks, you may pay {1}{R} and discard a card. If you do, this creature deals damage to target creature or planeswalker equal to the discarded card's mana value."}
	trig24Ring = [2]string{"The Ring — your Ring-bearer attacked: draw a card, then discard a card", ""}
	trig24Sire = [2]string{"Sire of Insanity — each player discards their hand",
		"At the beginning of each end step, each player discards their hand."}
	trig24Devourer = [2]string{"Book Devourer — you may discard all the cards in your hand; if you do, draw that many cards",
		"Whenever this creature deals combat damage to a player, you may discard all the cards in your hand. If you do, draw that many cards."}
	trig24Mindmoil = [2]string{"Mindmoil — put your hand on the bottom of your library in any order, then draw that many cards",
		"Whenever you cast a spell, put the cards in your hand on the bottom of your library in any order, then draw that many cards."}
	trig24Regent = [2]string{"Moonveil Regent — you may discard your hand; if you do, draw a card for each of that spell's colors",
		"Whenever you cast a spell, you may discard your hand. If you do, draw a card for each of that spell's colors."}
	trig24Malfegor = [2]string{"Malfegor — discard your hand; each opponent sacrifices a creature for each card discarded",
		"When Malfegor enters, discard your hand. Each opponent sacrifices a creature of their choice for each card discarded this way."}
)

func TestSuggestTriggerOrderDiscardYourHandBeforeADraw(t *testing.T) {
	for _, tc := range []struct {
		name  string
		trig  [2]string
		whole bool
	}{
		{"Manabond", trig24Manabond, true},
		{"Smellerbee", trig24Smellerbee, true},
		{"Sire of Insanity", trig24Sire, true},
		{"Malfegor, which counts the cards", trig24Malfegor, false},
		{"Book Devourer, which draws that many back", trig24Devourer, false},
		{"Wolf of Devil's Breach", trig24Wolf, false},
		{"the Ring's loot", trig24Ring, false},
	} {
		if got := traitsOf(tc.trig).DiscardsHand; got != tc.whole {
			t.Errorf("%s: DiscardsHand %v, want %v", tc.name, got, tc.whole)
		}
	}
	for _, tc := range []struct {
		name        string
		first, then [2]string
		rule        string
	}{
		{"Manabond before April's draw", trig24Manabond, trig24April, "your hand discarded before you draw"},
		{"Sire of Insanity before the Ring's loot", trig24Sire, trig24Ring, "your hand discarded before you draw"},
		{"Wolf's discard before Smellerbee's", trig24Wolf, trig24Smellerbee, "a chosen discard before your hand is discarded"},
	} {
		if got, sorted := suggestFor(20, tc.then, tc.first); !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
			t.Errorf("%s: order %v (sorted %v), want 1 first; traits %+v / %+v",
				tc.name, got, sorted, traitsOf(tc.then), traitsOf(tc.first))
			continue
		}
		if got, _ := suggestFor(20, tc.first, tc.then); !reflect.DeepEqual(got, []int{0, 1}) {
			t.Errorf("%s: already in order, but reordered to %v", tc.name, got)
		}
		if why := TriggerOrderSuggestedWhy([]TriggerTraits{traitsOf(tc.first), traitsOf(tc.then)}, 20); !strings.Contains(why, tc.rule) {
			t.Errorf("%s: why %q, want %q", tc.name, why, tc.rule)
		}
	}
	// Mindmoil's refill of "that many" ends with as many cards either
	// way, so Moonveil Regent and Mindmoil (seed 880207, turn 9) keep
	// their order. Book Devourer's refill is not a discard of the hand
	// either, so it keeps "draws before discards" (seed 880301, turn 9).
	for _, pair := range [][2][2]string{{trig24Regent, trig24Mindmoil}} {
		for _, p := range [][2][2]string{{pair[0], pair[1]}, {pair[1], pair[0]}} {
			if got, sorted := suggestFor(20, p[0], p[1]); sorted {
				t.Errorf("%q and %q: reordered to %v", p[0][0], p[1][0], got)
			}
		}
	}
}
