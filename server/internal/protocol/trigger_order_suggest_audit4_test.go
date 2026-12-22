package protocol

import (
	"reflect"
	"strings"
	"testing"
)

// trigger_order_suggest_audit4_test.go: batches from the trigaudit4
// audit (288 games on 4-seat cube draft tables, cross-set precon tables
// and precon + wide tables, seeds 270000 + 100 × table + game).

var (
	shredderHalves = [2]string{"Shredder — that player loses half their life, rounded up",
		"Whenever Shredder deals combat damage to a player, that player loses half their life, rounded up."}
	yurikoReveal = [2]string{"Yuriko, the Tiger's Shadow — reveal the top card of your library",
		"Whenever a Ninja you control deals combat damage to a player, reveal the top card of your library and put that card into your hand. Each opponent loses life equal to that card's mana value."}
)

// #7232: a loss of half an opponent's life, rounded up, takes a share of the
// total as it resolves, so a fixed loss of that player's before it only
// makes the share smaller: at 20 life, Yuriko's 3 then Shredder's half
// leaves 8, Shredder's half then Yuriko's 3 leaves 7. The share never
// reaches its controller, so no gain or loss of theirs is at stake.
func TestSuggestTriggerOrderHalvingBeforeAnOpponentsOtherLosses(t *testing.T) {
	higure := [2]string{"Higure, the Still Wind — you may search your library for a Ninja card",
		"Whenever Higure deals combat damage to a player, you may search your library for a Ninja card, reveal it, put it into your hand, then shuffle."}
	// Seed 270808, turn 6 (table PW2): both Shredder triggers resolved
	// after a Yuriko trigger.
	got, sorted := suggestFor(23, higure, yurikoReveal, shredderHalves, yurikoReveal, shredderHalves, yurikoReveal)
	if !sorted {
		t.Fatalf("order %v: the batch must be sorted", got)
	}
	pos := map[int]int{}
	for i, x := range got {
		pos[x] = i
	}
	for _, y := range []int{1, 3, 5} {
		for _, s := range []int{2, 4} {
			if pos[s] > pos[y] {
				t.Errorf("order %v: Shredder %d resolves after Yuriko %d", got, s, y)
			}
		}
	}
	if pos[0] != 0 && pos[0] < pos[2] && pos[0] < pos[4] {
		t.Errorf("order %v: Higure, which no rule orders, moved", got)
	}
	ordered := make([]TriggerTraits, len(got))
	all := [][2]string{higure, yurikoReveal, shredderHalves, yurikoReveal, shredderHalves, yurikoReveal}
	for i, x := range got {
		ordered[i] = traitsOf(all[x])
	}
	if why := TriggerOrderSuggestedWhy(ordered, 23); !strings.Contains(why, "a halving of an opponent's life before their other losses") {
		t.Errorf("why %q does not name the rule", why)
	}

	// Seed 270811, turn 12 (table PW2): Massacre Wurm's "that player
	// loses 2 life" is a fixed loss too.
	wurm := [2]string{"Massacre Wurm — that player loses 2 life",
		"Whenever a creature an opponent controls dies, that player loses 2 life."}
	if got, sorted := suggestFor(34, wurm, wurm, yurikoReveal, shredderHalves); !sorted || got[0] != 3 {
		t.Errorf("order %v (sorted %v): Shredder must resolve before the Wurm and Yuriko", got, sorted)
	}
	// Damage to each opponent is a fixed loss as well.
	giant := [2]string{"Tectonic Giant — 3 damage to each opponent",
		"Whenever this creature attacks or becomes the target of a spell an opponent controls, this creature deals 3 damage to each opponent."}
	if got, sorted := suggestFor(30, giant, shredderHalves); !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
		t.Errorf("order %v (sorted %v): Shredder must resolve before the 3 damage", got, sorted)
	}
	// Shredder first stays first.
	if got, sorted := suggestFor(21, shredderHalves, yurikoReveal, yurikoReveal); sorted || !reflect.DeepEqual(got, []int{0, 1, 2}) {
		t.Errorf("order %v (sorted %v): Shredder was first and must stay first", got, sorted)
	}
}

// #7232: a share loss that can reach the controller is not moved before an
// opponent's loss: Havoc Festival's "that player" is its controller on
// their own upkeep, and Dire Fleet Ravager's "each player" includes them.
func TestSuggestTriggerOrderHalvingThatCanReachItsControllerKeepsItsPlace(t *testing.T) {
	festival := [2]string{"Havoc Festival — that player loses half their life, rounded up",
		"At the beginning of each player's upkeep, that player loses half their life, rounded up."}
	ravager := [2]string{"Dire Fleet Ravager — each player loses a third of their life, rounded up",
		"When this creature enters, each player loses a third of their life, rounded up."}
	crawler := [2]string{"Scrawling Crawler — that player loses 1 life",
		"Whenever an opponent draws a card, that player loses 1 life."}
	for _, share := range [][2]string{festival, ravager} {
		if got, sorted := suggestFor(20, crawler, share); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
			t.Errorf("%s: order %v (sorted %v): must keep its place", share[0], got, sorted)
		}
		if traitsOf(share).HalvesOpponentsLife {
			t.Errorf("%s read as halving only an opponent's life", share[0])
		}
	}
	for _, opp := range [][2]string{shredderHalves,
		{"Blood Tribute — target opponent loses half their life, rounded up", "When this enters, target opponent loses half their life, rounded up."},
		{"Betor, Kin to All — each opponent loses half their life, rounded up", "At the beginning of your end step, each opponent loses half their life, rounded up."},
	} {
		if !traitsOf(opp).HalvesOpponentsLife {
			t.Errorf("%s not read as halving an opponent's life", opp[0])
		}
	}
}

// #7233: a sacrificed token goes to the graveyard only for an instant and then
// ceases to exist (CR 111.7, 704.5d), so Satya's "sacrifice the token
// unless you pay" adds no card to Winter's graveyard: "graveyard feeders
// before what counts the graveyard" was given for it (seed 270209, turns
// 5 and 6, table Y2), although either order does the same.
func TestSuggestTriggerOrderATokenSacrificeFeedsNoGraveyard(t *testing.T) {
	winter := [2]string{"Winter, Cynical Opportunist — you may exile any number of cards from your graveyard with four or more card types among them",
		"Delirium — At the beginning of your end step, you may exile any number of cards from your graveyard with four or more card types among them. If you do, put a permanent card from among them onto the battlefield under your control."}
	satya := [2]string{"Satya, Aetherflux Genius — sacrifice the token unless you pay {E} equal to its mana value", ""}
	if got, sorted := suggestFor(30, winter, satya); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
		t.Errorf("order %v (sorted %v): Satya's token sacrifice must not move before Winter", got, sorted)
	}
	for _, tok := range [][2]string{satya,
		{"Lamentation — sacrifice the tokens", ""},
		{"Throw Shade — sacrifice the Shade token", ""},
	} {
		tr := traitsOf(tok)
		if tr.FeedsGraveyard {
			t.Errorf("%s read as a graveyard feeder", tok[0])
		}
		if !tr.CausesDeaths {
			t.Errorf("%s: a sacrificed creature token still dies", tok[0])
		}
	}
	// A sacrifice of a card still feeds it.
	edict := [2]string{"Fleshbag Marauder — each player sacrifices a creature",
		"When this creature enters, each player sacrifices a creature of their choice."}
	if !traitsOf(edict).FeedsGraveyard {
		t.Errorf("an edict that includes you no longer feeds the graveyard")
	}
	mixed := [2]string{"Test — sacrifice the token, then mill two cards", ""}
	if !traitsOf(mixed).FeedsGraveyard {
		t.Errorf("a token sacrifice with a mill no longer feeds the graveyard")
	}
}
