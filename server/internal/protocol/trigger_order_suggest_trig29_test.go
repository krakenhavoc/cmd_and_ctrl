package protocol

import (
	"reflect"
	"strings"
	"testing"
)

// The trig29 audit (lockstep four-seat games, seeds 7880000 + 100 ×
// table + game): triggers on opponents' turns.

// #7707: an "if" that compares an opponent's count with its controller's
// is checked again as it resolves (CR 603.4). What raises the
// controller's side of the count goes after it.
func TestSuggestTriggerOrderAnOpponentCheckBeforeWhatGrowsYourOwn(t *testing.T) {
	keeper := [2]string{"Keeper of the Accord — create a Soldier",
		"At the beginning of each opponent's end step, if that player controls more creatures than you, create a 1/1 white Soldier creature token."}
	keeperLand := [2]string{"Keeper of the Accord — you may search for a basic Plains",
		"At the beginning of each opponent's end step, if that player controls more lands than you, you may search your library for a basic Plains card, put it onto the battlefield tapped, then shuffle."}
	thalisse := [2]string{"Thalisse, Reverent Medium — create X 1/1 white Spirit creature tokens with flying, where X is the number of tokens you created this turn", ""}
	ghostway := [2]string{"Ghostway — return the exiled creatures", ""}
	knight := [2]string{"Knight of the White Orchid — search for a Plains",
		"When this creature enters, if an opponent controls more lands than you, you may search your library for a Plains card, put it onto the battlefield, then shuffle."}
	solemn := [2]string{"Solemn Simulacrum — search for a basic land",
		"When this creature enters, you may search your library for a basic land card, put that card onto the battlefield tapped, then shuffle."}
	researchers := [2]string{"Joined Researchers — becomes prepared",
		"At the beginning of each end step, if an opponent has more cards in hand than you, this creature becomes prepared."}
	gaffer := [2]string{"The Gaffer — draw a card", "At the beginning of each end step, if you gained 3 or more life this turn, draw a card."}

	for kind, tr := range map[string][2]string{"creatures": keeper, "lands": knight, "cards": researchers} {
		if got := traitsOf(tr).ChecksOpponentMore; got != kind {
			t.Errorf("%s: ChecksOpponentMore %q, want %q", tr[0], got, kind)
		}
	}
	if got := traitsOf(keeperLand).ChecksOpponentMore; got != "lands" {
		t.Errorf("Keeper's Plains: ChecksOpponentMore %q, want lands", got)
	}
	if !traitsOf(solemn).PutsOwnLand || !traitsOf(keeperLand).PutsOwnLand || traitsOf(knight).ChecksOpponentMore == "" {
		t.Error("Solemn's and Keeper's land searches are not read as puts of your own land")
	}

	// As harvested, the raiser first: each pair is turned round.
	for _, c := range []struct {
		name          string
		first, second [2]string
	}{
		{"Thalisse's Spirits before Keeper's Soldier", thalisse, keeper},
		{"Ghostway's return before Keeper's Soldier", ghostway, keeper},
		{"Solemn's land before Knight of the White Orchid", solemn, knight},
		{"The Gaffer's draw before Joined Researchers", gaffer, researchers},
	} {
		if got, sorted := suggestFor(40, c.first, c.second); !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
			t.Errorf("%s: order %v (sorted %v), want the check first", c.name, got, sorted)
		}
		if got, sorted := suggestFor(40, c.second, c.first); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
			t.Errorf("%s, check first: order %v (sorted %v), want it kept", c.name, got, sorted)
		}
	}
	if why := TriggerOrderSuggestedWhy([]TriggerTraits{traitsOf(keeper), traitsOf(thalisse)}, 40); !strings.Contains(why, "a check against an opponent before what grows your own") {
		t.Errorf("why %q does not name the rule", why)
	}

	// Keeper's two checks are of different counts: the Plains changes no
	// creature count and the Soldier no land count, so they keep their
	// place either way. Two Soldiers each raise the count the other
	// checks and tie.
	for _, batch := range [][][2]string{{keeperLand, keeper}, {keeper, keeperLand}, {keeper, keeper}} {
		if got, sorted := suggestFor(40, batch...); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
			t.Errorf("%s then %s: order %v (sorted %v), want it kept", batch[0][0], batch[1][0], got, sorted)
		}
	}
	// Another player's land put and a life comparison are not read here.
	if traitsOf([2]string{"Collective Voyage — each player searches for basic lands", "Join forces — Starting with you, each player may pay any amount of mana. Each player searches their library for up to X basic land cards, where X is the total amount of mana paid this way, puts them onto the battlefield tapped, then shuffles."}).PutsOwnLand {
		t.Error("another player's put is read as a put of your own land")
	}
	if got := traitsOf([2]string{"Linvala, the Preserver — gain 5 life", "When Linvala enters, if an opponent has more life than you, you gain 5 life."}).ChecksOpponentMore; got != "" {
		t.Errorf("Linvala's life check: ChecksOpponentMore %q, want none", got)
	}
}
