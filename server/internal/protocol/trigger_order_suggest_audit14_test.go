package protocol

import (
	"reflect"
	"testing"
)

// The trigaudit14 audit (lockstep games on feat/trigaudit13-2, seeds
// 760000 and 770000 + 100 × table + game).

// #7402: Mobilize's "sacrifice the Warriors" was moved before Muster the
// Departed's "Morbid — At the beginning of your end step, if a creature
// died this turn, populate" (seed 770502, turn 16), as removal before a
// count of deaths. Morbid is an intervening "if" (CR 603.4): it was true
// when Muster triggered, and no death undoes it. With the sacrifice first
// the Warriors are gone and the populate can't copy one.
func TestSuggestTriggerOrderMorbidIsNoCountOfDeaths(t *testing.T) {
	muster := [2]string{"Muster the Departed — morbid, populate",
		"Morbid — At the beginning of your end step, if a creature died this turn, populate. (Create a token that's a copy of a creature token you control.)"}
	mobilize := [2]string{"Mobilize — sacrifice the Warriors", ""}
	if tr := traitsOf(muster); tr.CountsDeaths {
		t.Errorf("Muster the Departed reads as a count of deaths: %+v", tr)
	}
	if got, sorted := suggestFor(5, muster, mobilize); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
		t.Errorf("Muster the Departed, then Mobilize: reordered to %v (sorted %v)", got, sorted)
	}
	// The same intervening "if" without an ability word.
	plain := [2]string{"A plain intervening check — draw a card", "At the beginning of your end step, if a creature died this turn, draw a card."}
	if traitsOf(plain).CountsDeaths {
		t.Errorf("an intervening death check reads as a count of deaths")
	}
	// What still counts deaths: a number of them, a condition the effect
	// checks as it resolves, and a negative condition a death can break.
	for _, tc := range [][2]string{
		{"Vile Redeemer — you may pay {C}; if you do, create an Eldrazi Scion for each nontoken creature that died under your control this turn",
			"At the beginning of your end step, you may pay {C}. If you do, create a 1/1 colorless Eldrazi Scion creature token for each nontoken creature that died under your control this turn."},
		{"An effect-side check — draw a card if a creature died this turn", "At the beginning of your end step, draw a card if a creature died this turn."},
		{"A negative check — gain 2 life", "At the beginning of your end step, if no creatures died this turn, you gain 2 life."},
	} {
		if !traitsOf(tc).CountsDeaths {
			t.Errorf("%s: not read as a count of deaths", tc[0])
		}
	}
}

// #7403: Birthing Ritual's "you may sacrifice a creature" resolved before
// Ghostway's delayed "return the exiled creatures" (seed 770307, turn 11),
// and Demonic Taskmaster's sacrifice is not held after Gisa's put of the
// creature cards she exiled (seed 770006, turn 11). The sacrifice is
// chosen as it resolves; the returned creatures first only widen it.
func TestSuggestTriggerOrderExiledCardsBackBeforeASacrificeOfYourChoice(t *testing.T) {
	ritual := [2]string{"Birthing Ritual — look at the top seven cards of your library; you may sacrifice a creature",
		"At the beginning of your end step, if you control a creature, look at the top seven cards of your library. Then you may sacrifice a creature. If you do, you may put a creature card with mana value X or less from among those cards onto the battlefield, where X is 1 plus the sacrificed creature's mana value. Put the rest on the bottom of your library in a random order."}
	ghostway := [2]string{"Ghostway — return the exiled creatures", ""}
	taskmaster := [2]string{"Demonic Taskmaster — sacrifice a creature other than this creature",
		"At the beginning of your upkeep, sacrifice a creature other than this creature."}
	gisa := [2]string{"Gisa, Glorious Resurrector — put all creature cards exiled with Gisa onto the battlefield under your control; they gain decayed",
		"At the beginning of your upkeep, put all creature cards exiled with Gisa onto the battlefield under your control. They gain decayed. (A creature with decayed can't block. When it attacks, sacrifice it at end of combat.)"}
	const why = "your exiled cards back before a sacrifice of your choice"
	for _, tc := range []struct {
		name      string
		sac, back [2]string
	}{
		{"the audit's batch", ritual, ghostway},
		{"Gisa and Demonic Taskmaster", taskmaster, gisa},
	} {
		got, sorted := suggestFor(20, tc.sac, tc.back)
		if !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
			t.Errorf("%s: order %v (sorted %v), want the return (1) first; traits %+v / %+v",
				tc.name, got, sorted, traitsOf(tc.sac), traitsOf(tc.back))
			continue
		}
		if w := TriggerOrderSuggestedWhy([]TriggerTraits{traitsOf(tc.back), traitsOf(tc.sac)}, 20); w != why {
			t.Errorf("%s: why %q, want %q", tc.name, w, why)
		}
	}
	// A return to a hand or a graveyard, another player's return and one
	// under an owner's control give the sacrifice nothing new.
	for _, tc := range [][2]string{
		{"Bottled Cloister — return all cards you own exiled with this artifact to your hand, then draw a card",
			"At the beginning of your upkeep, return all cards you own exiled with Bottled Cloister to your hand, then draw a card."},
		{"Mimic Vat — exile that card; if you do, return each other card exiled with this artifact to its owner's graveyard",
			"Imprint — Whenever a nontoken creature dies, you may exile that card. If you do, return each other card exiled with Mimic Vat to its owner's graveyard."},
		{"Dimensional Breach — that player returns one of the exiled cards they own to the battlefield", ""},
		{"An owner's return — return the exiled card to the battlefield under its owner's control", ""},
	} {
		if traitsOf(tc).ReturnsExiled {
			t.Errorf("%s: read as a return of exiled cards to its controller", tc[0])
		}
		if got, sorted := suggestFor(20, ritual, tc); sorted {
			t.Errorf("%s: reordered to %v before Birthing Ritual", tc[0], got)
		}
	}
}
