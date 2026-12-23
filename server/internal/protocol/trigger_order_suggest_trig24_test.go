package protocol

import (
	"reflect"
	"strings"
	"testing"
)

// #7453 and #7454, from the trig24 audit (lockstep heuristic games on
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

// #7454, from the trig24 audit's anthem cube (seed 890709, turn 8).
var (
	trig24Gunship = [2]string{"Thunderhawk Gunship — attacking creatures you control gain flying until end of turn",
		"Whenever this Vehicle attacks, attacking creatures you control gain flying until end of turn."}
	trig24Rite = [2]string{"Rite of Ascension — battlefront: a tapped and attacking 2/1 Klingon Warrior for each opponent you attacked this turn",
		"Battlefront — Whenever you attack, for each opponent you attacked this turn, create a tapped and attacking 2/1 red Klingon Warrior creature token."}
	trig24Trample = [2]string{"Ondu Champion — rally: creatures you control gain trample until end of turn",
		"Rally — Whenever this creature or another Ally you control enters, creatures you control gain trample until end of turn."}
	trig24Rager = [2]string{"Blood-Chin Rager — Warrior creatures you control gain menace until end of turn",
		"Whenever this creature attacks, Warrior creatures you control gain menace until end of turn."}
	trig24Soldier = [2]string{"Attended Knight — create a 1/1 white Soldier",
		"When this creature enters, create a 1/1 white Soldier creature token."}
	trig24Kinga = [2]string{"K't'inga-Class Battle Cruiser — one or two target Klingons and/or Warriors you control gain flying until end of turn",
		"Whenever this Spacecraft enters or attacks, one or two target Klingons and/or Warriors you control gain flying until end of turn."}
)

func TestSuggestTriggerOrderTokensBeforeATeamKeywordGrant(t *testing.T) {
	if tr := traitsOf(trig24Gunship); !tr.CountsBoard || !tr.CountsCreatures || !tr.CountsAttacking {
		t.Errorf("Gunship: CountsBoard %v CountsCreatures %v CountsAttacking %v, want all true",
			tr.CountsBoard, tr.CountsCreatures, tr.CountsAttacking)
	}
	for _, tc := range []struct {
		text, kind string
	}{
		{"whenever this creature attacks, warrior creatures you control gain menace until end of turn.", "warrior"},
		{"whenever vulture attacks, other villains you control gain flying until end of turn.", "villain"},
		{"archangel avacyn — creatures you control gain indestructible until end of turn", ""},
		{"whenever this creature or another ally you control enters, you may have ally creatures you control gain flying until end of turn.", "ally"},
		{"at the beginning of combat on your turn, if you have a full party, creatures you control gain \"whenever this creature deals combat damage to a player, draw a card\" until end of turn.", ""},
	} {
		if kind, ok := teamGrantKind(tc.text); !ok || kind != tc.kind {
			t.Errorf("teamGrantKind(%q) = %q, %v; want %q, true", tc.text, kind, ok, tc.kind)
		}
	}
	for _, text := range []string{
		"one or two target klingons and/or warriors you control gain flying until end of turn.",
		"legendary creatures you control gain protection from each of that creature's colors until end of turn.",
		"attacking modified creatures you control gain double strike until end of turn.",
		"you and planeswalkers you control gain hexproof.",
	} {
		if kind, ok := teamGrantKind(text); ok {
			t.Errorf("teamGrantKind(%q) = %q, true; want no grant", text, kind)
		}
	}
	const rule = "tokens before what counts them"
	for _, tc := range []struct {
		name        string
		maker, team [2]string
	}{
		{"Rite's attacking Warriors before the Gunship", trig24Rite, trig24Gunship},
		{"a Soldier before a trample grant", trig24Soldier, trig24Trample},
		{"Rite's Warriors before Blood-Chin Rager's Warrior grant", trig24Rite, trig24Rager},
	} {
		if got, sorted := suggestFor(20, tc.team, tc.maker); !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
			t.Errorf("%s: order %v (sorted %v), want the maker (1) first; traits %+v / %+v",
				tc.name, got, sorted, traitsOf(tc.team), traitsOf(tc.maker))
			continue
		}
		if got, _ := suggestFor(20, tc.maker, tc.team); !reflect.DeepEqual(got, []int{0, 1}) {
			t.Errorf("%s: already in order, but reordered to %v", tc.name, got)
		}
		if why := TriggerOrderSuggestedWhy([]TriggerTraits{traitsOf(tc.maker), traitsOf(tc.team)}, 20); !strings.Contains(why, rule) {
			t.Errorf("%s: why %q", tc.name, why)
		}
	}
	// A Soldier that isn't attacking misses the Gunship's "attacking
	// creatures", a Soldier is no Warrior, and K't'inga's targets are
	// chosen as it goes on the stack: no reorder either way.
	for _, tc := range []struct {
		name string
		a, b [2]string
	}{
		{"a Soldier and the Gunship", trig24Soldier, trig24Gunship},
		{"a Soldier and Blood-Chin Rager", trig24Soldier, trig24Rager},
		{"Rite and K't'inga", trig24Rite, trig24Kinga},
	} {
		for _, pair := range [][2][2]string{{tc.a, tc.b}, {tc.b, tc.a}} {
			if got, sorted := suggestFor(20, pair[0], pair[1]); sorted {
				t.Errorf("%s: reordered to %v", tc.name, got)
			}
		}
	}
}
