package protocol

import (
	"reflect"
	"strings"
	"testing"
)

// #7793: a plain draw goes before its controller's payment from the same
// batch (Phyrexian Arena before Mystic Remora's cumulative upkeep), and a
// mana cumulative upkeep reads as a payment of mana, so a Treasure made in
// the batch goes before it too (#7491's rule). Harvest order shown first.
func TestSuggestTriggerOrderDrawBeforeAPayment(t *testing.T) {
	arena := [2]string{"Phyrexian Arena — draw a card, lose 1 life",
		"At the beginning of your upkeep, you draw a card and you lose 1 life."}
	remora := [2]string{"Mystic Remora — cumulative upkeep {1}",
		"Cumulative upkeep {1} (At the beginning of your upkeep, put an age counter on this permanent, then sacrifice it unless you pay its upkeep cost for each age counter on it.)"}
	confidant := [2]string{"Dark Confidant — reveal the top card of your library and put it into your hand",
		"At the beginning of your upkeep, reveal the top card of your library and put that card into your hand. You lose life equal to its mana value."}
	bestiary := [2]string{"Lifecrafter's Bestiary — you may pay {G}; if you do, draw a card",
		"Whenever you cast a creature spell, you may pay {G}. If you do, draw a card."}
	scholar := [2]string{"Archmage Emeritus — draw a card (magecraft)",
		"Magecraft — Whenever you cast or copy an instant or sorcery spell, draw a card."}

	if tr := traitsOf(remora); !tr.PaysMana || tr.PaysLife || tr.MakesMana {
		t.Errorf("Remora reads pays %v, pays life %v, makes %v; want a payment of mana only", tr.PaysMana, tr.PaysLife, tr.MakesMana)
	}
	for _, c := range []struct {
		name      string
		pay, draw [2]string
	}{
		{"Remora and Arena", remora, arena},
		{"Remora and Dark Confidant", remora, confidant},
		{"Bestiary and Archmage Emeritus", bestiary, scholar},
	} {
		got, sorted := suggestFor(30, c.pay, c.draw)
		if !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
			t.Errorf("%s: order %v (sorted %v), want the draw first", c.name, got, sorted)
		}
		if got, sorted := suggestFor(30, c.draw, c.pay); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
			t.Errorf("%s: order %v (sorted %v), the draw was first and must stay first", c.name, got, sorted)
		}
	}
	if why := TriggerOrderSuggestedWhy([]TriggerTraits{traitsOf(arena), traitsOf(remora)}, 30); !strings.Contains(why, "a draw before a payment") {
		t.Errorf("why %q does not name the rule", why)
	}

	// A Treasure made in the same upkeep can pay the cumulative upkeep.
	treasure := [2]string{"Revel in Riches — create a Treasure token",
		`Whenever a creature an opponent controls dies, create a Treasure token. (It's an artifact with "{T}, Sacrifice this token: Add one mana of any color.")`}
	if got, sorted := suggestFor(30, remora, treasure); !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
		t.Errorf("order %v (sorted %v): the Treasure must come before Remora's upkeep", got, sorted)
	}
}

// What keeps its place beside a payment.
func TestSuggestTriggerOrderDrawBeforeAPaymentLeavesTheseAlone(t *testing.T) {
	arena := [2]string{"Phyrexian Arena — draw a card, lose 1 life",
		"At the beginning of your upkeep, you draw a card and you lose 1 life."}
	lifeUpkeep := [2]string{"Glacial Chasm — cumulative upkeep: pay 2 life",
		"Cumulative upkeep—Pay 2 life. (At the beginning of your upkeep, put an age counter on this permanent, then sacrifice it unless you pay its upkeep cost for each age counter on it.)"}
	if tr := traitsOf(lifeUpkeep); !tr.PaysLife || tr.PaysMana {
		t.Errorf("a life cumulative upkeep reads pays life %v, pays mana %v", tr.PaysLife, tr.PaysMana)
	}
	// Arena's loss could leave too little life to pay: its place is the
	// player's call.
	if got, sorted := suggestFor(30, lifeUpkeep, arena); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
		t.Errorf("order %v (sorted %v): Arena must keep its place beside a payment of life", got, sorted)
	}
	// A loot discards: it keeps its place.
	loot := [2]string{"Merfolk Looter — draw a card, then discard a card",
		"Whenever this creature deals combat damage to a player, draw a card, then discard a card."}
	remora := [2]string{"Mystic Remora — cumulative upkeep {1}",
		"Cumulative upkeep {1} (At the beginning of your upkeep, put an age counter on this permanent, then sacrifice it unless you pay its upkeep cost for each age counter on it.)"}
	if got, sorted := suggestFor(30, remora, loot); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
		t.Errorf("order %v (sorted %v): a loot must keep its place", got, sorted)
	}
	// Energy is not mana.
	energy := [2]string{"Probe — cumulative upkeep {E}", "Cumulative upkeep {E}"}
	if tr := traitsOf(energy); tr.PaysMana {
		t.Error("an energy cumulative upkeep reads as a payment of mana")
	}
}
