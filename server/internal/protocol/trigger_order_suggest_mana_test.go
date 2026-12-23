package protocol

import (
	"reflect"
	"strings"
	"testing"
)

// #7491, from the trig26 trigger-ordering audit's targeted pre-sort test.
// Labels are the engine's, ability texts the printed lines.

const treasureReminder = ` (It's an artifact with "{T}, Sacrifice this token: Add one mana of any color.")`

var (
	manaMihail = [2]string{"Emperor Mihail II — you may pay {1} to create a 1/1 blue Merfolk token",
		"Whenever you cast a Merfolk spell, you may pay {1}. If you do, create a 1/1 blue Merfolk creature token."}
	manaBestiary = [2]string{"Lifecrafter's Bestiary — pay {G} to draw a card",
		"Whenever you cast a creature spell, you may pay {G}. If you do, draw a card."}
	manaDawn = [2]string{"Dawn of Hope — pay {2} to draw a card",
		"Whenever you gain life, you may pay {2}. If you do, draw a card."}
	manaMiara = [2]string{"Miara, Thorn of the Glade — you may pay {1} and 1 life; if you do, draw a card",
		"Whenever Miara or another Elf you control dies, you may pay {1} and 1 life. If you do, draw a card."}

	manaRamirez = [2]string{"Ramirez DePietro — you lose 2 life and create two Treasure tokens",
		"When Ramirez DePietro enters, you lose 2 life and create two Treasure tokens."}
	manaMalcolm = [2]string{"Malcolm — create a Treasure",
		"Whenever one or more Pirates you control deal damage to your opponents, you create a Treasure token for each opponent dealt damage." + treasureReminder}
	manaTithe = [2]string{"Smothering Tithe — Treasure unless drawer pays {2}",
		"Whenever an opponent draws a card, that player may pay {2}. If the player doesn't, you create a Treasure token." + treasureReminder}
	manaCobra = [2]string{"Lotus Cobra — add one mana of any color (landfall)",
		"Landfall — Whenever a land you control enters, add one mana of any color."}
	manaGold = [2]string{"The First Iroan Games — IV: create a Gold token", ""}
)

func TestSuggestTriggerOrderManaBeforeAPayment(t *testing.T) {
	const rule = "mana before what asks for it"
	for _, tc := range []struct {
		name         string
		payer, maker [2]string
	}{
		{"Ramirez before Mihail", manaMihail, manaRamirez},
		{"Malcolm before the Bestiary", manaBestiary, manaMalcolm},
		{"Smothering Tithe before Dawn of Hope", manaDawn, manaTithe},
		{"Lotus Cobra before the Bestiary", manaBestiary, manaCobra},
		{"a Gold before Mihail", manaMihail, manaGold},
		{"a label alone", [2]string{manaBestiary[0], ""}, [2]string{manaRamirez[0], ""}},
	} {
		if got, sorted := suggestFor(30, tc.payer, tc.maker); !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
			t.Errorf("%s: order %v (sorted %v), want the maker (1) first", tc.name, got, sorted)
			continue
		}
		if got, sorted := suggestFor(30, tc.maker, tc.payer); sorted {
			t.Errorf("%s: already in order, but reordered to %v", tc.name, got)
		}
		if why := TriggerOrderSuggestedWhy([]TriggerTraits{traitsOf(tc.maker), traitsOf(tc.payer)}, 30); !strings.Contains(why, rule) {
			t.Errorf("%s: why %q", tc.name, why)
		}
	}
}

// What can't pay, or what the payment would change, keeps its place.
func TestSuggestTriggerOrderManaKeepsItsPlace(t *testing.T) {
	for _, tc := range []struct {
		name string
		a, b [2]string
	}{
		{"a maker that costs life and a payment of life", manaRamirez, manaMiara},
		{"a maker that asks for the mana itself", [2]string{"Widespread Thieving — create a Treasure, then you may pay {W}{U}{B}{R}{G} to play the exiled card",
			"Whenever you cast a multicolored spell, create a Treasure token. Then you may pay {W}{U}{B}{R}{G}. If you do, you may play the exiled card without paying its mana cost."}, manaBestiary},
		{"an amount the payment changes", [2]string{"Karn, Legacy Reforged — add {C} for each artifact you control",
			"At the beginning of your upkeep, add {C} for each artifact you control. This mana can't be spent to cast nonartifact spells."}, manaBestiary},
		{"a tapped Treasure", [2]string{"Long-Bodied Grey Dog — create a tapped Treasure token",
			"When this creature enters, create a tapped Treasure token." + treasureReminder}, manaBestiary},
		{"mana for creature spells only", [2]string{"Eager Flameguide — add {C}{C}{C}; spend this mana only to cast creature spells",
			"When this creature enters, add {C}{C}{C}. Spend this mana only to cast creature spells."}, manaBestiary},
		{"mana at the next main phase", [2]string{"Conduit of Storms — add {R} at the beginning of your next main phase this turn",
			"Whenever this creature attacks, add {R} at the beginning of your next main phase this turn."}, manaBestiary},
		{"another player's Treasure", [2]string{"Pain Distributor — that player creates a Treasure token",
			"Whenever a player casts their first spell each turn, they create a Treasure token."}, manaBestiary},
		{"a payment of energy", manaMalcolm, [2]string{"Glint-Sleeve Siphoner — you may pay {E}{E}",
			"At the beginning of your upkeep, you may pay {E}{E}. If you do, you draw a card and you lose 1 life."}},
		{"a payment of life alone", manaMalcolm, [2]string{"Erebos, Bleak-Hearted — you may pay 2 life; if you do, draw a card",
			"Whenever another creature you control dies, you may pay 2 life. If you do, draw a card."}},
	} {
		for _, pair := range [][2][2]string{{tc.a, tc.b}, {tc.b, tc.a}} {
			if got, sorted := suggestFor(30, pair[0], pair[1]); sorted {
				t.Errorf("%s: reordered to %v; traits %+v / %+v", tc.name, got, traitsOf(pair[0]), traitsOf(pair[1]))
			}
		}
	}
	if tr := traitsOf(manaMiara); !tr.PaysMana || !tr.PaysLife || tr.MakesMana {
		t.Errorf("Miara: PaysMana %v PaysLife %v MakesMana %v", tr.PaysMana, tr.PaysLife, tr.MakesMana)
	}
}
