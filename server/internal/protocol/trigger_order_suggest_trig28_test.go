package protocol

import (
	"reflect"
	"strings"
	"testing"
)

// #7491: a trigger that makes mana or a mana token goes before its
// controller's "you may pay {N}. If you do, …" from the same batch, so a
// tapped-out player can pay with the Treasure (trig26's targeted test on
// develop e08b568af; harvest order shown first in each pair).
func TestSuggestTriggerOrderManaBeforeAPaymentOfMana(t *testing.T) {
	mihail := [2]string{"Emperor Mihail II — you may pay {1}; if you do, create a 1/1 blue Merfolk",
		"Whenever you cast a Merfolk spell, you may pay {1}. If you do, create a 1/1 blue Merfolk creature token."}
	ramirez := [2]string{"Ramirez DePietro, Pillager — you lose 2 life and create two Treasure tokens",
		"When Ramirez DePietro enters, you lose 2 life and create two Treasure tokens."}
	bestiary := [2]string{"Lifecrafter's Bestiary — you may pay {G}; if you do, draw a card",
		"Whenever you cast a creature spell, you may pay {G}. If you do, draw a card."}
	malcolm := [2]string{"Malcolm, Keen-Eyed Navigator — create a Treasure token for each opponent dealt damage",
		`Whenever one or more Pirates you control deal damage to your opponents, you create a Treasure token for each opponent dealt damage. (It's an artifact with "{T}, Sacrifice this token: Add one mana of any color.")`}
	payDraw := [2]string{"Rhystic Scholar — you may pay {2}; if you do, draw a card",
		"Whenever an opponent casts a spell, you may pay {2}. If you do, draw a card."}
	tithe := [2]string{"Smothering Tithe — that player may pay {2}; if they don't, create a Treasure",
		`Whenever an opponent draws a card, that player may pay {2}. If the player doesn't, you create a Treasure token. (It's an artifact with "{T}, Sacrifice this token: Add one mana of any color.")`}

	for _, c := range []struct {
		name       string
		pay, maker [2]string
	}{
		{"Mihail and Ramirez", mihail, ramirez},
		{"Bestiary and Malcolm", bestiary, malcolm},
		{"a {2} draw and Smothering Tithe", payDraw, tithe},
	} {
		if tr := traitsOf(c.maker); !tr.MakesMana || tr.PaysMana {
			t.Errorf("%s: the maker reads makes %v pays %v", c.name, tr.MakesMana, tr.PaysMana)
		}
		if tr := traitsOf(c.pay); tr.MakesMana || !tr.PaysMana {
			t.Errorf("%s: the payment reads makes %v pays %v", c.name, tr.MakesMana, tr.PaysMana)
		}
		got, sorted := suggestFor(30, c.pay, c.maker)
		if !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
			t.Errorf("%s: order %v (sorted %v), want the mana first", c.name, got, sorted)
		}
		if got, sorted := suggestFor(30, c.maker, c.pay); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
			t.Errorf("%s: order %v (sorted %v), the mana was first and must stay first", c.name, got, sorted)
		}
	}
	if why := TriggerOrderSuggestedWhy([]TriggerTraits{traitsOf(ramirez), traitsOf(mihail)}, 30); !strings.Contains(why, "mana before a payment of mana") {
		t.Errorf("why %q does not name the rule", why)
	}

	// An Eldrazi Scion or Spawn sacrifices for {C}: Carrier Thrall's Scion
	// before Timothar, Baron of Bats' "you may pay {1} and exile it".
	timothar := [2]string{"Timothar, Baron of Bats — you may pay {1} and exile it; if you do, create a 1/1 Bat that returns it",
		`Whenever another nontoken Vampire you control dies, you may pay {1} and exile it. If you do, create a 1/1 black Bat creature token with flying. It gains "When this token deals combat damage to a player, sacrifice it and return the exiled card to the battlefield tapped."`}
	thrall := [2]string{"Carrier Thrall — create a 1/1 colorless Eldrazi Scion creature token",
		`When this creature dies, create a 1/1 colorless Eldrazi Scion creature token. It has "Sacrifice this token: Add {C}."`}
	if got, sorted := suggestFor(30, timothar, thrall); !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
		t.Errorf("order %v (sorted %v): the Scion must come before Timothar's payment", got, sorted)
	}

	// "Add {R}" is mana too.
	adder := [2]string{"Neheb's Shrine — add {R}{R}", "At the beginning of your precombat main phase, add {R}{R}."}
	if got, sorted := suggestFor(30, mihail, adder); !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
		t.Errorf("order %v (sorted %v): the added mana must come before the payment", got, sorted)
	}
}

// What keeps its place beside a "you may pay {N}".
func TestSuggestTriggerOrderManaBeforePaymentLeavesTheseAlone(t *testing.T) {
	mihail := [2]string{"Emperor Mihail II — you may pay {1}; if you do, create a 1/1 blue Merfolk",
		"Whenever you cast a Merfolk spell, you may pay {1}. If you do, create a 1/1 blue Merfolk creature token."}
	ramirez := [2]string{"Ramirez DePietro, Pillager — you lose 2 life and create two Treasure tokens",
		"When Ramirez DePietro enters, you lose 2 life and create two Treasure tokens."}
	cases := []struct {
		name string
		a, b [2]string
	}{
		// A maker that pays for its own Treasure reads the payment.
		{"a maker that pays", mihail, [2]string{"Pay-for-Treasure — you may pay {1}; if you do, create a Treasure",
			"Whenever you cast a spell, you may pay {1}. If you do, create a Treasure token."}},
		// A count of Treasures creates none.
		{"a count of Treasures", mihail, [2]string{"Treasure Counter — gain 1 life for each Treasure you control",
			"At the beginning of your end step, you gain 1 life for each Treasure you control."}},
		// Energy and life are not mana.
		{"an energy payment", [2]string{"Energy Spender — you may pay {E}{E}; if you do, draw a card",
			"Whenever you attack, you may pay {E}{E}. If you do, draw a card."}, ramirez},
		{"a life payment", [2]string{"Life Payer — you may pay 2 life; if you do, draw a card",
			"Whenever you attack, you may pay 2 life. If you do, draw a card."}, ramirez},
		// A maker that costs life before a payment that also takes life.
		{"life on both sides", [2]string{"Mana and Life — you may pay {1} and 2 life; if you do, draw a card",
			"Whenever you attack, you may pay {1} and 2 life. If you do, draw a card."}, ramirez},
		// Another player's Treasure pays nothing of theirs.
		{"a Treasure for an opponent", mihail, [2]string{"Gift — target opponent creates a Treasure token",
			"Whenever you attack, target opponent creates a Treasure token."}},
	}
	for _, c := range cases {
		if got, sorted := suggestFor(30, c.a, c.b); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
			t.Errorf("%s: order %v (sorted %v), want it kept", c.name, got, sorted)
		}
	}
}
