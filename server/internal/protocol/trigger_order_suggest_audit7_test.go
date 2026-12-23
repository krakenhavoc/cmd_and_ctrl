package protocol

import (
	"reflect"
	"strings"
	"testing"
)

// trigger_order_suggest_audit7_test.go: batches from the trigaudit7
// audit (mirror precon tables and 4-seat theme tables of trigger-heavy
// 40-card decks, seeds 330000 + 100 × table + game).

var (
	anuridScavenger = [2]string{"Anurid Scavenger — sacrifice this creature unless you put one card from your graveyard on the bottom of your library",
		"At the beginning of your upkeep, sacrifice this creature unless you put a card from your graveyard on the bottom of your library."}
	eyeOfJace = [2]string{"Eye of Jace — surveil 1, then maybe sacrifice it for 2 damage and 2 life",
		"At the beginning of your upkeep, surveil 1. Then if there are seven or more cards in your graveyard, sacrifice this artifact, it deals 2 damage to each opponent, and you gain 2 life. (To surveil 1, look at the top card of your library. You may put it into your graveyard.)"}
	barrowGhoul = [2]string{"Barrow Ghoul — sacrifice this creature unless you exile the top creature card of your graveyard",
		"At the beginning of your upkeep, sacrifice this creature unless you exile the top creature card of your graveyard."}
	oversoldCemetery = [2]string{"Oversold Cemetery — return a creature card to your hand",
		"At the beginning of your upkeep, if you have four or more creature cards in your graveyard, you may return target creature card from your graveyard to your hand."}
)

// #7288: an upkeep "sacrifice this creature unless you <take a card from your
// graveyard>" is the take a player who keeps the creature makes, not a
// graveyard feeder. The audit put Anurid Scavenger before Eye of Jace's
// "seven or more cards in your graveyard" (seed 330609, turn 5) and
// Barrow Ghoul before Oversold Cemetery's "four or more creature cards
// in your graveyard" (seed 331204, turns 14 and 15), both as "graveyard
// feeders before what counts the graveyard". The count rechecks its
// condition as it resolves (CR 603.4), so the take first can only cost
// it a card.
func TestSuggestTriggerOrderUnlessTakeIsNoFeeder(t *testing.T) {
	for _, tc := range []struct {
		name        string
		count, take [2]string
	}{
		{"Eye of Jace / Anurid Scavenger", eyeOfJace, anuridScavenger},
		{"Oversold Cemetery / Barrow Ghoul", oversoldCemetery, barrowGhoul},
	} {
		take := traitsOf(tc.take)
		if take.FeedsGraveyard || !take.TakesFromOwnGraveyard {
			t.Errorf("%s: the take read as feeds %v, takes %v; want a take and no feeder", tc.name, take.FeedsGraveyard, take.TakesFromOwnGraveyard)
		}
		got, sorted := suggestFor(20, tc.take, tc.count)
		if !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
			t.Errorf("%s: order %v (sorted %v), want the count first", tc.name, got, sorted)
			continue
		}
		if why := TriggerOrderSuggestedWhy([]TriggerTraits{traitsOf(tc.count), take}, 20); !strings.Contains(why, "a count of your graveyard before what takes from it") {
			t.Errorf("%s: why %q", tc.name, why)
		}
		if got, sorted := suggestFor(20, tc.count, tc.take); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
			t.Errorf("%s: order %v (sorted %v), the count was first and must stay first", tc.name, got, sorted)
		}
	}
	// An "unless" whose other choice takes nothing from the graveyard is
	// read as it was.
	for _, tr := range [][2]string{
		{"Ancient Gold Dragon-like — sacrifice this creature unless you pay {2}",
			"At the beginning of your upkeep, sacrifice this creature unless you pay {2}."},
		{"Lord of the Pit — sacrifice this creature unless you sacrifice another creature",
			"At the beginning of your upkeep, sacrifice a creature other than this creature. If you can't, it deals 7 damage to you."},
	} {
		if tt := traitsOf(tr); !tt.FeedsGraveyard || tt.TakesFromOwnGraveyard {
			t.Errorf("%s: feeds %v, takes %v; want a feeder and no take", tr[0], tt.FeedsGraveyard, tt.TakesFromOwnGraveyard)
		}
	}
}

var (
	lakeTownDraw = [2]string{"The Master of Lake-town — draw a card for each graveyard with seven or more cards in it",
		"When The Master of Lake-town dies, draw a card for each graveyard with seven or more cards in it."}
	lakeTownMill = [2]string{"The Master of Lake-town — that player mills that many cards",
		"Whenever a player loses life, that player mills that many cards. (Damage causes loss of life.)"}
)

// #7289: "draw a card for each graveyard with seven or more cards in it" counts
// every graveyard, so a mill goes before it. The audit kept The Master of
// Lake-town's own dies trigger ahead of three of its mills (seed 331104,
// turn 6): each graveyard a mill brings to seven is a card drawn.
func TestSuggestTriggerOrderMillsBeforeACountOfEachGraveyard(t *testing.T) {
	if tt := traitsOf(lakeTownDraw); !tt.CountsGraveyard || tt.CountsOwnGraveyard {
		t.Errorf("the Master's draw read as counts %v, own %v; want a count of every graveyard", tt.CountsGraveyard, tt.CountsOwnGraveyard)
	}
	got, sorted := suggestFor(10, lakeTownDraw, lakeTownMill, lakeTownMill, lakeTownMill)
	if !sorted || !reflect.DeepEqual(got, []int{1, 2, 3, 0}) {
		t.Fatalf("order %v (sorted %v): the mills must resolve before the draw", got, sorted)
	}
	if why := TriggerOrderSuggestedWhy([]TriggerTraits{traitsOf(lakeTownMill), traitsOf(lakeTownDraw)}, 10); !strings.Contains(why, "graveyard feeders before what counts the graveyard") {
		t.Errorf("why %q does not name the feeder rule", why)
	}
}

var (
	spiritkeeper = [2]string{"Hallowed Spiritkeeper — create X 1/1 white Spirit creature tokens with flying, where X is the number of creature cards in your graveyard",
		"When this creature dies, create X 1/1 white Spirit creature tokens with flying, where X is the number of creature cards in your graveyard."}
	wharfInfiltrator = [2]string{"Wharf Infiltrator — you may draw a card; if you do, discard a card",
		"Whenever this creature deals combat damage to a player, you may draw a card. If you do, discard a card."}
)

// #7290: a discard of its controller's own card feeds their graveyard. The audit
// kept Hallowed Spiritkeeper's "creature cards in your graveyard" count
// ahead of Wharf Infiltrator's loot (seed 331112, turn 12), so a creature
// card the loot discarded made no Spirit. An opponent's discard feeds
// only their graveyard, and keeps its place before a count of yours.
func TestSuggestTriggerOrderYourDiscardBeforeAGraveyardCount(t *testing.T) {
	if tt := traitsOf(wharfInfiltrator); !tt.FeedsGraveyard || tt.FeedsOthersGraveyard {
		t.Errorf("the loot read as feeds %v, others %v; want a feeder of its controller's graveyard", tt.FeedsGraveyard, tt.FeedsOthersGraveyard)
	}
	got, sorted := suggestFor(24, spiritkeeper, wharfInfiltrator)
	if !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
		t.Fatalf("order %v (sorted %v): the loot must resolve before Spiritkeeper's count", got, sorted)
	}
	for _, tr := range [][2]string{
		{"Ultimate Green Goblin — discard a card, then create a Treasure token",
			"At the beginning of your upkeep, discard a card, then create a Treasure token."},
		{"Teo, Spirited Glider — draw a card, then discard a card", ""},
	} {
		if got, sorted := suggestFor(24, spiritkeeper, tr); !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
			t.Errorf("%s: order %v (sorted %v), want the discard first", tr[0], got, sorted)
		}
	}
	vermin := [2]string{"Drainpipe Vermin — you may pay {B}; if you do, target player discards a card",
		"When this creature dies, you may pay {B}. If you do, target player discards a card."}
	if tt := traitsOf(vermin); tt.FeedsGraveyard && !tt.FeedsOthersGraveyard {
		t.Errorf("Drainpipe Vermin's discard read as a feeder of its controller's graveyard")
	}
	if got, sorted := suggestFor(24, spiritkeeper, vermin); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
		t.Errorf("order %v (sorted %v): target player's discard must keep its place", got, sorted)
	}
}

var (
	arabella = [2]string{"Arabella, Abandoned Doll — X damage to each opponent and you gain X life",
		"Whenever Arabella attacks, it deals X damage to each opponent and you gain X life, where X is the number of creatures you control with power 2 or less."}
	gleamOfBattle = [2]string{"Gleam of Battle — put a +1/+1 counter on it",
		"Whenever a creature you control attacks, put a +1/+1 counter on it."}
	electromancer = [2]string{"Overclocked Electromancer — double its power until end of turn",
		"Whenever this creature attacks, double its power until end of turn."}
	haazda = [2]string{"Haazda Vigilante — a +1/+1 counter on target creature you control with power 2 or less",
		"Whenever this creature enters or attacks, put a +1/+1 counter on target creature you control with power 2 or less."}
)

// #7291: a count of creatures "with power 2 or less" goes before what
// raises power: a +1/+1 counter, a +N/+0 or more, or a doubling. The audit
// had five Gleam of Battle counters resolve before Arabella, Abandoned
// Doll's count (seed 330801, turn 9) and Overclocked Electromancer's
// doubling before it (seed 330809, turn 8): a creature raised past power
// 2 first is not counted. A power raise never brings a creature into the
// count, so the count first is never worse. Haazda Vigilante's target,
// "creature you control with power 2 or less", is checked again as it
// resolves (CR 608.2b), so it goes before another counter too, and
// Arabella goes before it.
func TestSuggestTriggerOrderSmallCreatureCountBeforePowerRaise(t *testing.T) {
	got, sorted := suggestFor(6, gleamOfBattle, gleamOfBattle, gleamOfBattle, arabella)
	if !sorted || !reflect.DeepEqual(got, []int{3, 0, 1, 2}) {
		t.Fatalf("order %v (sorted %v): Arabella must resolve before the counters", got, sorted)
	}
	if why := TriggerOrderSuggestedWhy([]TriggerTraits{traitsOf(arabella), traitsOf(gleamOfBattle)}, 6); !strings.Contains(why, "a count of creatures with power N or less before what raises power") {
		t.Errorf("why %q does not name the rule", why)
	}
	for _, tc := range []struct {
		name  string
		batch [][2]string
		want  []int
	}{
		{"the doubling", [][2]string{electromancer, arabella}, []int{1, 0}},
		{"Haazda's counter", [][2]string{haazda, arabella}, []int{1, 0}},
		{"Haazda before Gleam", [][2]string{gleamOfBattle, haazda}, []int{1, 0}},
		{"a +2/+2 pump", [][2]string{{"Syr Alin-like — other creatures you control get +1/+1 until end of turn",
			"Whenever this creature attacks, other creatures you control get +1/+1 until end of turn."}, arabella}, []int{1, 0}},
	} {
		if got, sorted := suggestFor(20, tc.batch...); !sorted || !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: order %v (sorted %v), want %v", tc.name, got, sorted, tc.want)
		}
	}
	// A pump of toughness only, or a -1/-0, raises no power: kept.
	for _, kept := range [][2]string{
		{"Charging Paladin — it gets +0/+3 until end of turn",
			"Whenever this creature attacks, it gets +0/+3 until end of turn."},
		{"Ant-Man's Air Force — up to one target creature gets -1/-0",
			"Whenever this creature attacks, up to one target creature gets -1/-0 until end of turn."},
	} {
		if got, sorted := suggestFor(20, kept, arabella); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
			t.Errorf("%s: order %v (sorted %v), want the batch kept", kept[0], got, sorted)
		}
	}
	// Arabella first stays first.
	if got, sorted := suggestFor(20, arabella, gleamOfBattle); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
		t.Errorf("order %v (sorted %v): the count was first and must stay first", got, sorted)
	}
}
