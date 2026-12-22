package protocol

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_order_suggest_test.go — #6689: a player's "Order your
// triggers" prompt arrives pre-sorted by the rules the bot orders its own
// batches with (#6676), so one click accepts a sensible order.

// queueLabelledTriggerOrder queues a trigger_order prompt for seat 0 over
// pending triggers with these labels, in collected order, and returns
// their IDs.
func queueLabelledTriggerOrder(t *testing.T, g *game.Game, labels ...string) (*game.Player, []uuid.UUID) {
	t.Helper()
	me := g.Seats[0]
	ids := make([]uuid.UUID, len(labels))
	g.WithWriteLock(func() {
		for i, l := range labels {
			ids[i] = uuid.New()
			g.PendingTriggers = append(g.PendingTriggers, &game.StackItem{
				ID:           ids[i],
				Kind:         game.StackItemTriggered,
				Controller:   me.ID,
				SourceCardID: uuid.New(),
				Label:        l,
			})
		}
		g.QueueChoiceForEffect(game.PendingChoice{
			Kind:            game.PendingChoiceTriggerOrder,
			Chooser:         me.ID,
			Count:           len(ids),
			Reason:          "Order your triggers",
			TriggerOrderIDs: ids,
		})
	})
	return me, ids
}

func suggestedIDs(ids ...uuid.UUID) []string {
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = id.String()
	}
	return out
}

// A scry resolves before the draw it improves, though the draw was
// collected second (and so would resolve first if the batch were left in
// collected order).
func TestTriggerOrderSuggestedPutsTheScryBeforeTheDraw(t *testing.T) {
	g := newTwoSeatGame(t)
	me, ids := queueLabelledTriggerOrder(t, g,
		"Temple of Mystery — scry 1",
		"Tatyova, Benthic Druid — gain 1 life and draw a card (landfall)",
	)
	ch := choiceFor(t, FilterViewFor(ViewOfGame(g), me.ID.String()), string(game.PendingChoiceTriggerOrder))
	want := suggestedIDs(ids[0], ids[1])
	if !reflect.DeepEqual(ch.TriggerOrderSuggested, want) {
		t.Fatalf("suggested = %v, want the scry first %v", ch.TriggerOrderSuggested, want)
	}
	if ch.TriggerOrderSuggestedWhy == "" {
		t.Error("a sorted suggestion carries no reason")
	}
}

// At 1 life, the life gain resolves before City of Brass's damage.
func TestTriggerOrderSuggestedGainsLifeBeforeLethalDamage(t *testing.T) {
	g := newTwoSeatGame(t)
	g.WithWriteLock(func() { g.Seats[0].Life = 1 })
	me, ids := queueLabelledTriggerOrder(t, g,
		"Y'shtola — you gain 2 life",
		"City of Brass — City of Brass deals 1 damage to you",
	)
	ch := choiceFor(t, FilterViewFor(ViewOfGame(g), me.ID.String()), string(game.PendingChoiceTriggerOrder))
	want := suggestedIDs(ids[0], ids[1])
	if !reflect.DeepEqual(ch.TriggerOrderSuggested, want) {
		t.Fatalf("suggested = %v, want the life gain first %v", ch.TriggerOrderSuggested, want)
	}
}

// A batch the rules cannot read is suggested in the order a skipped batch
// takes (the last collected resolves first), with no reason, so the
// one-click answer is the "Auto-order" answer of before.
func TestTriggerOrderSuggestedKeepsTheSkipOrderWhenNothingApplies(t *testing.T) {
	g := newTwoSeatGame(t)
	me, ids := queueLabelledTriggerOrder(t, g,
		"Purphoros — 2 damage to each opponent",
		"Impact Tremors — 1 damage to each opponent",
		"Witty Roastmaster — 1 damage to each opponent",
	)
	ch := choiceFor(t, FilterViewFor(ViewOfGame(g), me.ID.String()), string(game.PendingChoiceTriggerOrder))
	want := suggestedIDs(ids[2], ids[1], ids[0])
	if !reflect.DeepEqual(ch.TriggerOrderSuggested, want) {
		t.Fatalf("suggested = %v, want the skip order %v", ch.TriggerOrderSuggested, want)
	}
	if ch.TriggerOrderSuggestedWhy != "" {
		t.Errorf("an unsorted suggestion carries a reason %q", ch.TriggerOrderSuggestedWhy)
	}
	raw, err := json.Marshal(ch)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"trigger_order_suggested":[`) {
		t.Errorf("the suggestion is not on the wire: %s", raw)
	}
}

// Every other kind carries no suggestion.
func TestTriggerOrderSuggestedIsOnlyOnTriggerOrderPrompts(t *testing.T) {
	g := newTwoSeatGame(t)
	me := g.Seats[0]
	g.WithWriteLock(func() {
		g.QueueChoiceForEffect(game.PendingChoice{
			Kind:       game.PendingChoiceDiscardFromHand,
			Chooser:    me.ID,
			FromPlayer: me.ID,
			Count:      1,
			Reason:     "discard a card",
		})
	})
	ch := choiceFor(t, FilterViewFor(ViewOfGame(g), me.ID.String()), string(game.PendingChoiceDiscardFromHand))
	if ch.TriggerOrderSuggested != nil {
		t.Errorf("a discard prompt carries %v", ch.TriggerOrderSuggested)
	}
}

// The ordering is the best by the pairwise rules: a token maker and a
// counter maker resolve before what counts the board and reads power,
// whatever order they were collected in.
func TestSuggestTriggerOrderSortsAWholeBatch(t *testing.T) {
	traits := []TriggerTraits{
		{CountsBoard: true},                       // 0: "creatures you control get +1/+1"
		{ReadsPower: true},                        // 1: draws equal to its power
		{MakesTokens: true, MakesCreatures: true}, // 2
		{MakesCounters: true},                     // 3
	}
	got, sorted := SuggestTriggerOrder(traits, 40)
	if !sorted {
		t.Fatal("not sorted")
	}
	pos := make(map[int]int)
	for i, x := range got {
		pos[x] = i
	}
	if pos[2] > pos[0] || pos[3] > pos[1] {
		t.Errorf("order %v: makers must resolve before what reads them", got)
	}
}

// #6751: an ability a clause quotes (a token's, in its reminder text)
// says what the token does later, not what the trigger does now. An
// investigate draws nothing and sacrifices nothing as it resolves, a Food
// gains no life, a Blood token discards nothing, so none of them is
// ordered as a draw, a death or a life gain. The rest of a reminder is
// what the keyword does: connive draws, then discards.
func TestTriggerTraitsIgnoreQuotedAbilities(t *testing.T) {
	for _, tc := range []struct {
		name, label, text string
		want              TriggerTraits
	}{
		{"investigate", "Morska, Undersea Sleuth — investigate",
			`At the beginning of your upkeep, investigate. (Create a Clue token. It's an artifact with "{2}, Sacrifice this token: Draw a card.")`,
			TriggerTraits{MakesTokens: true}},
		{"food or treasure", "Tireless Provisioner — create a Treasure (landfall)",
			`Landfall — Whenever a land you control enters, create a Food token or a Treasure token. (Food is an artifact with "{2}, {T}, Sacrifice this token: You gain 3 life." Treasure is an artifact with "{T}, Sacrifice this token: Add one mana of any color.")`,
			TriggerTraits{MakesTokens: true}},
		{"blood", "Glass-Cast Heart — create a Blood token",
			`Whenever this Equipment becomes attached to a creature, create a Blood token. (It's an artifact with "{1}, {T}, Discard a card, Sacrifice this token: Draw a card.")`,
			TriggerTraits{MakesTokens: true}},
		{"connive keeps its reminder", "Ledger Shredder — connive",
			`Whenever a player casts their second spell each turn, this creature connives. (Draw a card, then discard a card. If you discarded a nonland card, put a +1/+1 counter on this creature.)`,
			TriggerTraits{MakesCounters: true, BoostsSelf: true, CountersOnOwn: true, Draws: true, Discards: true}},
		{"a token's granted ability", "Ophiomancer — create a Snake",
			`At the beginning of each upkeep, if you control no Snakes, create a 1/1 black Snake creature token with deathtouch and "When this creature dies, draw a card."`,
			TriggerTraits{MakesTokens: true, MakesCreatures: true, PutsOwnCreature: true}},
		{"scry keeps its words", "Temple of Mystery — scry 1",
			`When this land enters, scry 1. (Look at the top card of your library. You may put that card on the bottom.)`,
			TriggerTraits{Filters: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := TriggerTraitsOf(&StackItemView{Label: tc.label, AbilityText: tc.text}, nil)
			got.Creates = "" // what a maker creates, read for #6766
			if got != tc.want {
				t.Errorf("traits = %+v, want %+v", got, tc.want)
			}
		})
	}
}

// #6751: so a Food maker is not put ahead of City of Brass's lethal ping
// as "life gain before life loss": the Food gains nothing until it is
// sacrificed, and the batch keeps the order it would take unasked.
func TestSuggestTriggerOrderDoesNotReadAFoodAsLifeGain(t *testing.T) {
	city := TriggerTraitsOf(&StackItemView{Label: "City of Brass — 1 damage to you",
		AbilityText: "Whenever this land becomes tapped, it deals 1 damage to you."}, nil)
	food := TriggerTraitsOf(&StackItemView{Label: "Tireless Provisioner — create a Treasure (landfall)",
		AbilityText: `Landfall — Whenever a land you control enters, create a Food token or a Treasure token. (Food is an artifact with "{2}, {T}, Sacrifice this token: You gain 3 life." Treasure is an artifact with "{T}, Sacrifice this token: Add one mana of any color.")`}, nil)
	if _, sorted := SuggestTriggerOrder([]TriggerTraits{city, food}, 1); sorted {
		t.Error("the Food maker was moved ahead of the ping as if it gained life")
	}
}

// suggestFor is the suggested order of triggers given as label and
// printed text, in the order they would resolve unasked.
func suggestFor(life int, trigs ...[2]string) ([]int, bool) {
	traits := make([]TriggerTraits, len(trigs))
	for i, tr := range trigs {
		traits[i] = TriggerTraitsOf(&StackItemView{Label: tr[0], AbilityText: tr[1]}, nil)
	}
	return SuggestTriggerOrder(traits, life)
}

// #6799: the Goblins Ainok Strike Leader makes enter attacking, so they
// are counted by Tesak's "for each attacking creature" when they come
// first (seed 12726, turn 11 of the #6720 audit kept Tesak first).
func TestSuggestTriggerOrderMakesAttackersBeforeTheyAreCounted(t *testing.T) {
	got, _ := suggestFor(34,
		[2]string{"Tesak, Judith's Hellhound — add {R} for each attacking creature", "Whenever Tesak attacks, add {R} for each attacking creature."},
		[2]string{"Ainok Strike Leader — a tapped and attacking Goblin for each opponent", "Whenever you attack with this creature and/or your commander, for each opponent, create a 1/1 red Goblin creature token that's tapped and attacking that player."},
	)
	if !reflect.DeepEqual(got, []int{1, 0}) {
		t.Errorf("order %v: the attacking Goblins must come before Tesak counts the attackers", got)
	}
}

// #6799: "for each creature card in your graveyard" and "for each
// creature destroyed this way" do not count the board, so a token maker
// is not moved ahead of them. Ahead of Whiptongue Hydra the player's own
// fliers would be destroyed.
func TestSuggestTriggerOrderReadsOnlyBoardCounts(t *testing.T) {
	hydra := [2]string{"Whiptongue Hydra — destroy all creatures with flying; put a +1/+1 counter on this creature for each one",
		"When this creature enters, destroy all creatures with flying. Put a +1/+1 counter on this creature for each creature destroyed this way."}
	thopter := [2]string{"Sai, Master Thopterist — create a Thopter",
		"Whenever you cast an artifact spell, create a 1/1 colorless Thopter artifact creature token with flying."}
	spider := [2]string{"Skyfisher Spider — you may gain 1 life for each creature card in your graveyard",
		"When this creature dies, you may gain 1 life for each creature card in your graveyard. If you do, exile this card from your graveyard."}
	rat := [2]string{"Ogre Slumlord — create a Rat", "Whenever another nontoken creature dies, you may create a 1/1 black Rat creature token."}
	for name, batch := range map[string][][2]string{
		"Whiptongue Hydra": {hydra, thopter},
		"Skyfisher Spider": {spider, rat},
	} {
		if got, sorted := suggestFor(30, batch...); sorted {
			t.Errorf("%s: order %v, a token maker moved ahead of a count that is not the board", name, got)
		}
	}
}

// #6799: a Gold token is not an attacking creature, so Curse of
// Opulence is not moved ahead of Tesak's count of attackers.
func TestSuggestTriggerOrderCountsOnlyCreatureTokensForACreatureCount(t *testing.T) {
	if got, sorted := suggestFor(19,
		[2]string{"Tesak, Judith's Hellhound — add {R} for each attacking creature", "Whenever Tesak attacks, add {R} for each attacking creature."},
		[2]string{"Curse of Opulence — create a Gold token", "Whenever enchanted player is attacked, create a Gold token. (It's an artifact with \"Sacrifice this token: Add one mana of any color.\")"},
	); sorted {
		t.Errorf("order %v: a Gold token moved ahead of a count of attacking creatures", got)
	}
}

// #6766: the round-10 judged positions, read from their labels alone as
// the recorded views carry them. The surveil filters the card "each
// player draws" (judged-1689e581-1598-s0); Clavileño's Vampire Demon is
// on the battlefield for Cordial Vampire's counters
// (judged-1b6d3b51-1161-s3); Rhystic Study's draw gives connive's
// discard one more card to choose from (judged-23bbdda8-1696-s2).
func TestSuggestTriggerOrderRoundTenJudgedBatches(t *testing.T) {
	for _, tc := range []struct {
		name   string
		labels []string
		first  int
		before [2]int
	}{
		{"surveil before each player draws", []string{
			"Morska, Undersea Sleuth — investigate",
			"Scrawling Crawler — each player draws a card",
			"Case of the Shifting Visage — surveil 1",
		}, -1, [2]int{2, 1}},
		{"Vampire token before the counters on each Vampire", []string{
			"Cordial Vampire — a +1/+1 counter on each Vampire you control",
			"Clavileño — draw a card and create a tapped 4/3 white and black Vampire Demon creature token with flying",
			"Cordial Vampire — a +1/+1 counter on each Vampire you control",
		}, 1, [2]int{}},
		{"a Saproling is no Plant", []string{
			"Avenger of Zendikar — +1/+1 counter on each Plant (landfall)",
			"Sporemound — create a 1/1 green Saproling",
		}, 0, [2]int{}},
		{"draw before connive", []string{
			"Ledger Shredder — connive",
			"Rhystic Study — draw unless caster pays {1}",
		}, 1, [2]int{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			trigs := make([][2]string, len(tc.labels))
			for i, l := range tc.labels {
				trigs[i] = [2]string{l, ""}
			}
			got, _ := suggestFor(20, trigs...)
			pos := make(map[int]int, len(got))
			for i, x := range got {
				pos[x] = i
			}
			if tc.first >= 0 && got[0] != tc.first {
				t.Errorf("order %v: %q must resolve first", got, tc.labels[tc.first])
			}
			if tc.first < 0 && pos[tc.before[0]] > pos[tc.before[1]] {
				t.Errorf("order %v: %q must resolve before %q", got, tc.labels[tc.before[0]], tc.labels[tc.before[1]])
			}
		})
	}
}

// #6864: the round-12 audit's put-onto-the-battlefield, put-from-hand and
// reveal-to-hand batches, read from their labels and printed clauses.
// Kodama of the East Tree puts a permanent card onto the battlefield, so
// it resolves before End-Raze Forerunners pumps the team (seed 21506,
// turn 7). Alandra's Drake is made before her "Alandra and Drakes you
// control each get +X/+X" (seed 21627, turn 13), the two triggers from
// one source read as two. Garruk's Uprising's draw resolves before
// Ghalta puts creature cards from the hand (seed 21324, turn 12), and a
// surveil before Twilight Prophet's reveal-to-hand (seed 21710, turn 18).
func TestSuggestTriggerOrderRoundTwelvePutAndRevealBatches(t *testing.T) {
	kodama := [2]string{"Kodama of the East Tree — you may put a permanent card with equal or lesser mana value from your hand onto the battlefield",
		"Whenever another permanent you control enters, if it wasn't put onto the battlefield with this ability, you may put a permanent card with equal or lesser mana value from your hand onto the battlefield."}
	endRaze := [2]string{"End-Raze Forerunners — other creatures you control get +2/+2 and gain vigilance and trample until end of turn",
		"When this creature enters, other creatures you control get +2/+2 and gain vigilance and trample until end of turn."}
	drake := [2]string{"Alandra — create a 2/2 blue Drake creature token with flying",
		"Whenever you draw your second card each turn, create a 2/2 blue Drake creature token with flying."}
	alandraPump := [2]string{"Alandra — Alandra and Drakes you control each get +X/+X until end of turn, where X is the number of cards in your hand",
		"Whenever you draw your fifth card each turn, Alandra and Drakes you control each get +X/+X until end of turn, where X is the number of cards in your hand."}
	ghalta := [2]string{"Ghalta, Stampede Tyrant — put any number of creature cards from your hand onto the battlefield",
		"When Ghalta enters, put any number of creature cards from your hand onto the battlefield."}
	uprising := [2]string{"Garruk's Uprising — draw a card",
		"Whenever a creature you control with power 4 or greater enters, draw a card."}
	prophet := [2]string{"Twilight Prophet — reveal the top card of your library and put it into your hand; each opponent loses X life and you gain X life",
		"At the beginning of your upkeep, if you have the city's blessing, reveal the top card of your library and put it into your hand. Each opponent loses X life and you gain X life, where X is that card's mana value."}
	visage := [2]string{"Case of the Shifting Visage — surveil 1", "At the beginning of your upkeep, surveil 1."}
	tail := [2]string{"Unshakable Tail — surveil 1", "When this creature enters and at the beginning of your upkeep, surveil 1."}
	for _, tc := range []struct {
		name  string
		batch [][2]string // in the order they would resolve unasked
		first string
	}{
		{"Kodama before End-Raze Forerunners", [][2]string{endRaze, kodama}, kodama[0]},
		{"Alandra's Drake before her pump", [][2]string{alandraPump, drake}, drake[0]},
		{"Garruk's Uprising before Ghalta", [][2]string{ghalta, uprising}, uprising[0]},
		{"surveil before Twilight Prophet", [][2]string{prophet, visage}, visage[0]},
		{"two surveils before Twilight Prophet", [][2]string{prophet, visage, tail}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, _ := suggestFor(30, tc.batch...)
			if tc.first != "" {
				if tc.batch[got[0]][0] != tc.first {
					t.Errorf("order %v: %q must resolve first", got, tc.first)
				}
				return
			}
			if tc.batch[got[len(got)-1]][0] != prophet[0] {
				t.Errorf("order %v: Twilight Prophet's reveal must resolve after both surveils", got)
			}
		})
	}
}

// #6864: what the new readings see, and what they leave alone. A put
// from the hand is a maker of the permanent put and a reader of the hand;
// a reveal to the hand is a draw; a land put from the library is
// neither.
func TestTriggerTraitsReadPutsAndReveals(t *testing.T) {
	for _, tc := range []struct {
		name, label, text string
		check             func(TriggerTraits) bool
	}{
		{"a creature card from the hand", "Ghalta, Stampede Tyrant — put any number of creature cards from your hand onto the battlefield", "",
			func(t TriggerTraits) bool { return t.MakesCreatures && t.LandFromHand && !t.Draws }},
		{"a permanent card from the hand", "Kodama of the East Tree — you may put a permanent card with equal or lesser mana value from your hand onto the battlefield", "",
			func(t TriggerTraits) bool { return t.MakesCreatures && t.LandFromHand }},
		{"a reveal to the hand", "Twilight Prophet — reveal the top card of your library and put it into your hand; each opponent loses X life and you gain X life", "",
			func(t TriggerTraits) bool { return t.Draws }},
		{"a land from the library", "Knight of the White Orchid — search for a Plains", "When this creature enters, if an opponent controls more lands than you, you may search your library for a Plains card, put it onto the battlefield, then shuffle.",
			func(t TriggerTraits) bool { return !t.MakesCreatures && !t.LandFromHand && !t.Draws }},
		{"a team pump by type", "Alandra — Alandra and Drakes you control each get +X/+X until end of turn, where X is the number of cards in your hand", "",
			func(t TriggerTraits) bool { return t.CountsBoard && t.CountsCreatures }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := TriggerTraitsOf(&StackItemView{Label: tc.label, AbilityText: tc.text}, nil); !tc.check(got) {
				t.Errorf("traits = %+v", got)
			}
		})
	}
}

// #6863: +1/+1 counters resolve before what proliferates them, doubles
// them or counts the creatures that have one. Avenger of Zendikar's
// counters before Evolution Sage's proliferate (seed 21825, turn 8: +7
// counters); Scurry Oak's evolve before Armorcraft Judge's draw (seed
// 21214, turn 9: +1 card); Earthbender Ascension's quest counter, with
// its reflexive +1/+1 counter, before Mossborn Hydra doubles (seed 21403,
// turn 12); and a plain counter before Kalonian Hydra doubles.
func TestSuggestTriggerOrderPutsCountersBeforeWhatReadsThem(t *testing.T) {
	avenger := [2]string{"Avenger of Zendikar — +1/+1 counter on each Plant (landfall)",
		"Landfall — Whenever a land you control enters, you may put a +1/+1 counter on each Plant creature you control."}
	sage := [2]string{"Evolution Sage — proliferate (landfall)",
		"Landfall — Whenever a land you control enters, proliferate. (Choose any number of permanents and/or players, then give each another counter of each kind already there.)"}
	evolve := [2]string{"Evolve — Grizzly Bears entered", ""}
	judge := [2]string{"Armorcraft Judge — draw a card for each creature you control with a +1/+1 counter",
		"When this creature enters, draw a card for each creature you control with a +1/+1 counter on it."}
	earthbender := [2]string{"Earthbender Ascension — put a quest counter on it",
		"Landfall — Whenever a land you control enters, put a quest counter on this enchantment. When you do, if it has four or more quest counters on it, put a +1/+1 counter on target creature you control. It gains trample until end of turn."}
	mossborn := [2]string{"Mossborn Hydra — double its +1/+1 counters (landfall)",
		"Landfall — Whenever a land you control enters, double the number of +1/+1 counters on this creature."}
	kalonian := [2]string{"Kalonian Hydra — double the +1/+1 counters on each creature you control",
		"Whenever this creature attacks, double the number of +1/+1 counters on each creature you control."}
	luminarch := [2]string{"Luminarch Aspirant — put a +1/+1 counter on target creature you control",
		"At the beginning of combat on your turn, put a +1/+1 counter on target creature you control."}
	for _, tc := range []struct {
		name  string
		batch [][2]string // in the order they would resolve unasked
		first string
	}{
		{"Avenger before Evolution Sage", [][2]string{sage, avenger}, avenger[0]},
		{"evolve before Armorcraft Judge", [][2]string{judge, evolve}, evolve[0]},
		{"Earthbender Ascension before Mossborn Hydra", [][2]string{mossborn, earthbender}, earthbender[0]},
		{"a counter before Kalonian Hydra", [][2]string{kalonian, luminarch}, luminarch[0]},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, sorted := suggestFor(30, tc.batch...)
			if tc.batch[got[0]][0] != tc.first {
				t.Fatalf("order %v: %q must resolve first", got, tc.first)
			}
			if !sorted {
				t.Fatal("a reordered batch is not reported as sorted")
			}
			ts := []TriggerTraits{
				TriggerTraitsOf(&StackItemView{Label: tc.batch[got[0]][0], AbilityText: tc.batch[got[0]][1]}, nil),
				TriggerTraitsOf(&StackItemView{Label: tc.batch[got[1]][0], AbilityText: tc.batch[got[1]][1]}, nil),
			}
			if why := TriggerOrderSuggestedWhy(ts, 30); !strings.Contains(why, "counters before what reads them") {
				t.Errorf("why = %q", why)
			}
		})
	}
}

// #6863: "with a +1/+1 counter" reads counters; it puts none.
func TestTriggerTraitsACounterCountMakesNoCounter(t *testing.T) {
	got := TriggerTraitsOf(&StackItemView{Label: "Armorcraft Judge — draw a card for each creature you control with a +1/+1 counter"}, nil)
	if got.MakesCounters || !got.ReadsCounters {
		t.Errorf("traits = %+v, want a counter reader that makes none", got)
	}
}

// #6862: Ulalek, Fused Atrocity copies the other triggered abilities
// still on the stack when it resolves, so it resolves first in a batch
// with the ones it would copy: Vile Redeemer's Scions (seed 22002, turn
// 15), Forsaken Monument's life (seed 22026, turn 8).
func TestSuggestTriggerOrderResolvesACopyAllTriggerFirst(t *testing.T) {
	ulalek := [2]string{"Ulalek, Fused Atrocity — you may pay {C}{C}; if you do, copy all spells you control, then copy all other activated and triggered abilities you control",
		"Whenever you cast an Eldrazi spell, you may pay {C}{C}. If you do, copy all spells you control, then copy all other activated and triggered abilities you control. You may choose new targets for the copies. (Mana abilities can't be copied.)"}
	redeemer := [2]string{"Vile Redeemer — you may pay {C}; if you do, create an Eldrazi Scion for each nontoken creature that died under your control this turn",
		"When you cast this spell, you may pay {C}. If you do, create a 1/1 colorless Eldrazi Scion creature token for each nontoken creature that died under your control this turn."}
	monument := [2]string{"Forsaken Monument — you gain 2 life", "Whenever you cast a colorless spell, you gain 2 life."}
	for _, tc := range []struct {
		name  string
		batch [][2]string
	}{
		{"before Vile Redeemer", [][2]string{redeemer, ulalek}},
		{"before Forsaken Monument", [][2]string{monument, ulalek}},
		{"before both", [][2]string{monument, redeemer, ulalek}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, sorted := suggestFor(30, tc.batch...)
			if tc.batch[got[0]][0] != ulalek[0] || !sorted {
				t.Errorf("order %v (sorted %v): Ulalek's copy trigger must resolve first", got, sorted)
			}
		})
	}
	// Two copy triggers copy each other whichever goes first: no order.
	if got, sorted := suggestFor(30, ulalek, ulalek); sorted {
		t.Errorf("order %v: two copy-all triggers were reordered", got)
	}
}

// #6962: a bounce land entering tapped under Amulet of Vigor. With the
// untap first the land can be tapped for mana before its own return
// resolves (and then be the land returned); with the return first the
// untap finds it gone or does nothing for the mana. The passaudit run
// kept the return first in all four such batches (seeds 20101 turn 2,
// 20106 turn 15, 20107 turn 9, 20121 turn 8).
func TestSuggestTriggerOrderUntapsBeforeABounceLandReturns(t *testing.T) {
	amulet := [2]string{"Amulet of Vigor — untap it", "Whenever a permanent you control enters tapped, untap it."}
	for _, karoo := range [][2]string{
		{"Orzhov Basilica — return a land you control", "When this land enters, return a land you control to its owner's hand."},
		{"Simic Growth Chamber — return a land you control", "When this land enters, return a land you control to its owner's hand."},
	} {
		got, sorted := suggestFor(40, karoo, amulet)
		if !reflect.DeepEqual(got, []int{1, 0}) || !sorted {
			t.Errorf("%s: order %v (sorted %v): Amulet of Vigor's untap must resolve before the return", karoo[0], got, sorted)
		}
		why := TriggerOrderSuggestedWhy([]TriggerTraits{traitsOf(amulet), traitsOf(karoo)}, 40)
		if !strings.Contains(why, "untap before a land returns to hand") {
			t.Errorf("%s: why %q does not name the untap rule", karoo[0], why)
		}
	}
	// Junk Winder taps an opponent's permanent: "doesn't untap" is no untap.
	winder := traitsOf([2]string{"Junk Winder — tap target nonland permanent an opponent controls; it doesn't untap during its controller's next untap step",
		"Whenever a token you control enters, tap target nonland permanent an opponent controls. It doesn't untap during its controller's next untap step."})
	if winder.Untaps {
		t.Error("Junk Winder's tap read as an untap")
	}
	// An untap and a scry land: no rule moves either.
	if got, sorted := suggestFor(40, [2]string{"Temple of Mystery — scry 1", "When this land enters, scry 1."}, amulet); sorted {
		t.Errorf("Temple of Mystery and Amulet of Vigor reordered to %v", got)
	}
}

func traitsOf(tr [2]string) TriggerTraits {
	return TriggerTraitsOf(&StackItemView{Label: tr[0], AbilityText: tr[1]}, nil)
}

// #6963: Trail of Mystery's +2/+2 and Temur War Shaman's fight trigger
// together when a creature is turned face up. The fight resolving first
// is fought by the unpumped creature; the passaudit run kept that order
// in both such batches (seed 20400, turns 7 and 9).
func TestSuggestTriggerOrderPumpsBeforeAFight(t *testing.T) {
	shaman := [2]string{"Temur War Shaman — have it fight target creature you don't control",
		"Whenever a permanent you control is turned face up, if it's a creature, you may have it fight target creature you don't control."}
	trail := [2]string{"Trail of Mystery — it gets +2/+2 until end of turn",
		"Whenever a permanent you control is turned face up, if it's a creature, it gets +2/+2 until end of turn."}
	got, sorted := suggestFor(33, shaman, trail)
	if !reflect.DeepEqual(got, []int{1, 0}) || !sorted {
		t.Fatalf("order %v (sorted %v): Trail of Mystery's pump must resolve before the fight", got, sorted)
	}
	if why := TriggerOrderSuggestedWhy([]TriggerTraits{traitsOf(trail), traitsOf(shaman)}, 33); !strings.Contains(why, "pumps before what reads power") {
		t.Errorf("why %q does not name the pump rule", why)
	}
	// An evolve counter goes before a fight too ("counters before what
	// reads power"), and a pump that reads power itself is not moved.
	evolve := [2]string{"Evolve — Apex Altisaur entered", ""}
	altisaur := [2]string{"Apex Altisaur — it fights up to one target creature you don't control",
		"When this creature enters, it fights up to one target creature you don't control."}
	if got, _ := suggestFor(40, altisaur, evolve); !reflect.DeepEqual(got, []int{1, 0}) {
		t.Errorf("order %v: the evolve counter must resolve before the fight", got)
	}
	altar := traitsOf([2]string{"Altar of the Goyf — the lone attacker gets +X/+X until end of turn, where X is the number of card types among cards in all graveyards",
		"Whenever a creature you control attacks alone, it gets +X/+X until end of turn, where X is the number of card types among cards in all graveyards."})
	if !altar.Pumps || altar.ReadsPower {
		t.Errorf("Altar of the Goyf read as %+v: a pump that reads no power", altar)
	}
}

// #6964: what only adds to a graveyard resolves before what counts it,
// and Mimic Vat's optional imprint before a dying card's own move to the
// bottom of its library. The labels are the engine's own stack labels.
// Aminatou's surveil 2 goes ahead of Cemetery Tampering only when its
// cards are what bring the graveyard to twenty after Tampering's mill
// (15 or 16 cards before it); otherwise Tampering's mill goes first and
// the surveil sets up the next draw (TestSuggestTriggerOrderReadsTheGraveyardForTampering).
func TestSuggestTriggerOrderFeedsTheGraveyardBeforeItIsCounted(t *testing.T) {
	annihilator := [2]string{"Annihilator 2 — defending player sacrifices 2 permanents", ""}
	altar := [2]string{"Altar of the Goyf — the lone attacker gets +X/+X until end of turn, where X is the number of card types among cards in all graveyards",
		"Whenever a creature you control attacks alone, it gets +X/+X until end of turn, where X is the number of card types among cards in all graveyards."}
	vat := [2]string{"Mimic Vat — exile that card; if you do, return each other card exiled with this artifact to its owner's graveyard",
		"Imprint — Whenever a nontoken creature dies, you may exile that card. If you do, return each other card exiled with this artifact to its owner's graveyard."}
	rider := [2]string{"Murderous Rider — put it on the bottom of its owner's library",
		"When this creature dies, put it on the bottom of its owner's library."}
	tampering := [2]string{"Cemetery Tampering — you may mill three cards; then if there are twenty or more cards in your graveyard, you may play the exiled card",
		"At the beginning of your upkeep, you may mill three cards. Then if there are twenty or more cards in your graveyard, you may play the exiled card without paying its mana cost."}
	mill := [2]string{"Sidisi, Brood Tyrant — mill three cards", "Whenever Sidisi enters or attacks, mill three cards."}
	// #7043: Winter picks from the graveyard as it resolves, so Demonic
	// Covenant's mill goes first in either arrival order (seed 72011,
	// turn 14 of the trig7 audit kept Winter first).
	covenant := [2]string{"Demonic Covenant — create a 5/5 black Demon with flying, then mill two cards; sacrifice this if they share all card types",
		"At the beginning of your end step, create a 5/5 black Demon creature token with flying, then mill two cards. If two cards that share all their card types were milled this way, sacrifice this enchantment."}
	winter := [2]string{"Winter, Cynical Opportunist — you may exile any number of cards from your graveyard with four or more card types among them",
		"Delirium — At the beginning of your end step, you may exile any number of cards from your graveyard with four or more card types among them. If you do, put a permanent card from among them onto the battlefield with a finality counter on it."}
	// Mortal Combat checks its "if" again as it resolves (CR 603.4), so
	// a mill first can only bring it to twenty.
	combat := [2]string{"Mortal Combat — if twenty or more creature cards are in your graveyard, you win the game",
		"At the beginning of your upkeep, if twenty or more creature cards are in your graveyard, you win the game."}
	for _, tc := range []struct {
		name   string
		batch  [][2]string // in the order they would resolve unasked
		first  string      // "" for a batch the pre-sort must leave as given
		reason string
	}{
		{"Annihilator before Altar of the Goyf", [][2]string{altar, annihilator}, annihilator[0], "graveyard feeders before what counts the graveyard"},
		{"Mimic Vat before Murderous Rider", [][2]string{rider, vat}, vat[0], "an optional take of a dying card before its own move"},
		{"a mill before Cemetery Tampering", [][2]string{tampering, mill}, mill[0], "graveyard feeders before what counts the graveyard"},
		{"Demonic Covenant before Winter", [][2]string{winter, covenant}, covenant[0], "graveyard feeders before what counts the graveyard"},
		{"Demonic Covenant stays before Winter", [][2]string{covenant, winter}, covenant[0], "graveyard feeders before what counts the graveyard"},
		{"a mill before Mortal Combat", [][2]string{combat, mill}, mill[0], "graveyard feeders before what counts the graveyard"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, sorted := suggestFor(30, tc.batch...)
			if tc.first == "" {
				if sorted {
					t.Errorf("order %v: the pre-sort moved a batch no rule settles", got)
				}
				return
			}
			if tc.batch[got[0]][0] != tc.first {
				t.Errorf("order %v: %q must resolve first", got, tc.first)
			}
			traits := make([]TriggerTraits, len(got))
			for i, x := range got {
				traits[i] = TriggerTraitsOf(&StackItemView{Label: tc.batch[x][0], AbilityText: tc.batch[x][1]}, nil)
			}
			if why := TriggerOrderSuggestedWhy(traits, 30); !strings.Contains(why, tc.reason) {
				t.Errorf("why %q does not name %q", why, tc.reason)
			}
		})
	}
}

// #6964: Aminatou's surveil 2 and Cemetery Tampering (seeds 20403,
// 20405, 20406, 20416, 20428 of the passaudit run). The surveil goes
// first only inside the window where Tampering's mill of three leaves the
// graveyard short of twenty and the surveil's two cards reach it (15 or
// 16 before). Elsewhere Tampering's mill goes first: a surveil before it
// only arranges the cards the mill takes, and after it picks the next
// draw. Both batch orders are checked, and the graveyard is the
// controller's, as the view fills it.
func TestSuggestTriggerOrderReadsTheGraveyardForTampering(t *testing.T) {
	tampering := [2]string{"Cemetery Tampering — you may mill three cards; then if there are twenty or more cards in your graveyard, you may play the exiled card",
		"At the beginning of your upkeep, you may mill three cards. Then if there are twenty or more cards in your graveyard, you may play the exiled card without paying its mana cost."}
	surveil := [2]string{"Aminatou, Veil Piercer — surveil 2", "At the beginning of your upkeep, surveil 2."}
	for _, tc := range []struct {
		yard  int
		first [2]string
		why   string
	}{
		{0, tampering, "a self-mill check before a surveil it would mill"},
		{14, tampering, "a self-mill check before a surveil it would mill"},
		{15, surveil, "a surveil before a graveyard check only its cards can reach"},
		{16, surveil, "a surveil before a graveyard check only its cards can reach"},
		{17, tampering, "a self-mill check before a surveil it would mill"},
		{30, tampering, "a self-mill check before a surveil it would mill"},
	} {
		for _, batch := range [][][2]string{{tampering, surveil}, {surveil, tampering}} {
			traits := make([]TriggerTraits, len(batch))
			for i, tr := range batch {
				traits[i] = TriggerTraitsOf(&StackItemView{Label: tr[0], AbilityText: tr[1]}, nil)
				traits[i].Graveyard = tc.yard
			}
			order, _ := SuggestTriggerOrder(traits, 30)
			if batch[order[0]] != tc.first {
				t.Errorf("graveyard %d, batch %q first: %q must resolve first", tc.yard, batch[0][0], tc.first[0])
			}
			ordered := []TriggerTraits{traits[order[0]], traits[order[1]]}
			if why := TriggerOrderSuggestedWhy(ordered, 30); !strings.Contains(why, tc.why) {
				t.Errorf("graveyard %d: why %q does not name %q", tc.yard, why, tc.why)
			}
		}
	}
	tr := TriggerTraitsOf(&StackItemView{Label: tampering[0], AbilityText: tampering[1]}, nil)
	if tr.MillsSelf != 3 || tr.GraveyardAtLeast != 20 {
		t.Errorf("Tampering reads mill %d, threshold %d; want 3 and 20", tr.MillsSelf, tr.GraveyardAtLeast)
	}
}

// #6942: energy a trigger gives resolves before a trigger that pays
// energy or counts it. Satya, Aetherflux Genius before Razorfield
// Ripper (seed 34603, round 10: power 15 against 13), before Filigree
// Racer (seed 35605, round 16) and before Aetherstorm Roc (seed 34601,
// round 6). Satya's own end-step payment is a delayed trigger, so Satya
// reads no energy now; two Rippers have no order between them.
func TestSuggestTriggerOrderPutsEnergyBeforeWhatSpendsOrCountsIt(t *testing.T) {
	satya := [2]string{"Satya, Aetherflux Genius — create a tapped and attacking token copy; you get {E}{E}",
		"Whenever Satya attacks, create a tapped and attacking token that's a copy of up to one other target nontoken creature you control. You get {E}{E} (two energy counters). At the beginning of the next end step, sacrifice that token unless you pay an amount of {E} equal to its mana value."}
	ripper := [2]string{"Razorfield Ripper — you get {E}, then it gets +X/+X",
		"Whenever this creature or equipped creature attacks, you get {E} (an energy counter), then it gets +X/+X until end of turn, where X is the amount of {E} you have."}
	racer := [2]string{"Filigree Racer — you may pay {E}{E}",
		"Whenever this Vehicle attacks, you may pay {E}{E}. When you do, target instant or sorcery card in your graveyard gains jump-start until end of turn."}
	roc := [2]string{"Aetherstorm Roc — you may pay {E}{E}",
		"Whenever this creature attacks, you may pay {E}{E}. If you do, put a +1/+1 counter on it and tap up to one target creature defending player controls."}
	for _, tc := range []struct {
		name  string
		batch [][2]string // in the order they would resolve unasked
	}{
		{"Satya before Razorfield Ripper", [][2]string{ripper, satya}},
		{"Satya before Filigree Racer", [][2]string{racer, satya}},
		{"Satya before Aetherstorm Roc", [][2]string{roc, satya}},
		{"Satya before two Rippers", [][2]string{ripper, ripper, satya}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, sorted := suggestFor(30, tc.batch...)
			if tc.batch[got[0]][0] != satya[0] || !sorted {
				t.Fatalf("order %v (sorted %v): Satya must resolve first", got, sorted)
			}
			ts := []TriggerTraits{
				TriggerTraitsOf(&StackItemView{Label: tc.batch[got[0]][0], AbilityText: tc.batch[got[0]][1]}, nil),
				TriggerTraitsOf(&StackItemView{Label: tc.batch[got[1]][0], AbilityText: tc.batch[got[1]][1]}, nil),
			}
			if why := TriggerOrderSuggestedWhy(ts, 30); !strings.Contains(why, "energy before what spends or counts it") {
				t.Errorf("why = %q", why)
			}
		})
	}
	// The labels alone, as a view without printed text carries them.
	if got := TriggerTraitsOf(&StackItemView{Label: ripper[0]}, nil); !got.CountsEnergy || got.SpendsEnergy {
		t.Errorf("%q: traits = %+v, want an energy counter that spends none", ripper[0], got)
	}
	for _, l := range []string{racer[0], roc[0]} {
		if got := TriggerTraitsOf(&StackItemView{Label: l}, nil); !got.SpendsEnergy || got.CountsEnergy {
			t.Errorf("%q: traits = %+v, want an energy spender", l, got)
		}
	}
	if got := TriggerTraitsOf(&StackItemView{Label: satya[0], AbilityText: satya[1]}, nil); !got.MakesEnergy || got.SpendsEnergy || got.CountsEnergy {
		t.Errorf("Satya: traits = %+v, want an energy maker that reads none", got)
	}
	if got, sorted := suggestFor(30, ripper, ripper); sorted {
		t.Errorf("two Rippers reordered to %v", got)
	}
}

// #7068: the trig9 3-seat audit (seeds 90500, 90512). Blaster Hulk's
// "you may pay eight {E}" is a payment, so the Hulk is a maker that also
// spends: Satya goes before it, and it is not put before Razorfield
// Ripper, whose +X/+X the Hulk's payment would shrink by eight (the
// player's call, left as given both ways). A counter that spends none
// goes before a spender that makes none: the Ripper before Filigree
// Racer or Aetherstorm Roc, either way the batch arrives.
func TestSuggestTriggerOrderReadsEnergySpendersAndCounters(t *testing.T) {
	satya := [2]string{"Satya, Aetherflux Genius — create a tapped and attacking token copy; you get {E}{E}",
		"Whenever Satya attacks, create a tapped and attacking token that's a copy of up to one other target nontoken creature you control. You get {E}{E} (two energy counters). At the beginning of the next end step, sacrifice that token unless you pay an amount of {E} equal to its mana value."}
	ripper := [2]string{"Razorfield Ripper — you get {E}, then it gets +X/+X",
		"Whenever this creature or equipped creature attacks, you get {E} (an energy counter), then it gets +X/+X until end of turn, where X is the amount of {E} you have."}
	racer := [2]string{"Filigree Racer — you may pay {E}{E}",
		"Whenever this Vehicle attacks, you may pay {E}{E}. When you do, target instant or sorcery card in your graveyard gains jump-start until end of turn."}
	roc := [2]string{"Aetherstorm Roc — you may pay {E}{E}",
		"Whenever this creature attacks, you may pay {E}{E}. If you do, put a +1/+1 counter on it and tap up to one target creature defending player controls."}
	hulk := [2]string{"Blaster Hulk — you get {E}{E}, then you may pay eight {E}",
		"Whenever this creature attacks, you get {E}{E}, then you may pay eight {E}. When you pay this way, it deals 8 damage divided as you choose among up to eight targets."}

	for _, tr := range [][2]string{hulk, {hulk[0], ""}} {
		got := TriggerTraitsOf(&StackItemView{Label: tr[0], AbilityText: tr[1]}, nil)
		if !got.MakesEnergy || !got.SpendsEnergy || got.CountsEnergy {
			t.Errorf("Blaster Hulk (text %v): traits = %+v, want a maker that also spends", tr[1] != "", got)
		}
	}
	names := func(batch [][2]string, order []int) []string {
		out := make([]string, len(order))
		for i, x := range order {
			out[i] = strings.SplitN(batch[x][0], " ", 2)[0]
		}
		return out
	}
	for _, tc := range []struct {
		name  string
		batch [][2]string // in the order they would resolve unasked
		want  []string
		why   string
	}{
		{"Satya before Blaster Hulk", [][2]string{hulk, satya}, []string{"Satya,", "Blaster"}, "energy before what spends or counts it"},
		{"Ripper before Racer", [][2]string{racer, ripper}, []string{"Razorfield", "Filigree"}, "a count of energy before what spends it"},
		{"Ripper before Racer, kept", [][2]string{ripper, racer}, []string{"Razorfield", "Filigree"}, ""},
		{"Ripper before Roc", [][2]string{roc, ripper}, []string{"Razorfield", "Aetherstorm"}, "a count of energy before what spends it"},
		{"seed 90512: Satya, Ripper, Racer", [][2]string{racer, ripper, satya}, []string{"Satya,", "Razorfield", "Filigree"}, ""},
		{"Hulk and Ripper kept as given", [][2]string{hulk, ripper}, []string{"Blaster", "Razorfield"}, ""},
		{"Ripper and Hulk kept as given", [][2]string{ripper, hulk}, []string{"Razorfield", "Blaster"}, ""},
		{"seed 90500: Satya first, Hulk and Ripper as given", [][2]string{ripper, hulk, satya}, []string{"Satya,", "Razorfield", "Blaster"}, ""},
		{"seed 90500 swapped", [][2]string{hulk, ripper, satya}, []string{"Satya,", "Blaster", "Razorfield"}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, _ := suggestFor(30, tc.batch...)
			if g := names(tc.batch, got); strings.Join(g, " ") != strings.Join(tc.want, " ") {
				t.Fatalf("order %v, want %v", g, tc.want)
			}
			if tc.why == "" {
				return
			}
			ts := []TriggerTraits{
				TriggerTraitsOf(&StackItemView{Label: tc.batch[got[0]][0], AbilityText: tc.batch[got[0]][1]}, nil),
				TriggerTraitsOf(&StackItemView{Label: tc.batch[got[1]][0], AbilityText: tc.batch[got[1]][1]}, nil),
			}
			if why := TriggerOrderSuggestedWhy(ts, 30); !strings.Contains(why, tc.why) {
				t.Errorf("why = %q, want it to name %q", why, tc.why)
			}
		})
	}
}

// #7044: two readers the trig7 audit found the pre-sort did not read.
// Kalonian Hydra's doubled counters before Goreclaw's pump of "each
// creature you control with power 4 or greater" (seed 71704, turn 12):
// the set Goreclaw pumps is fixed as it resolves (CR 611.2c). Lumra's
// returned lands before Avenger of Zendikar's "Plant for each land you
// control" (seed 71707, turn 7), and Solemn Simulacrum's basic land too.
// Both arrival orders are checked; each batch's other order was already
// the good one, by luck.
func TestSuggestTriggerOrderReadsPowerThresholdsAndLandCounts(t *testing.T) {
	hydra := [2]string{"Kalonian Hydra — double the +1/+1 counters on each creature you control",
		"Whenever this creature attacks, double the number of +1/+1 counters on each creature you control."}
	goreclaw := [2]string{"Goreclaw, Terror of Qal Sisma — pump and trample for power-4 creatures",
		"Whenever Goreclaw attacks, each creature you control with power 4 or greater gets +1/+1 and gains trample until end of turn."}
	lumra := [2]string{"Lumra — mill four, then return all land cards from your graveyard tapped",
		"When Lumra enters, mill four cards. Then return all land cards from your graveyard to the battlefield tapped."}
	avenger := [2]string{"Avenger of Zendikar — a Plant for each land you control",
		"When this creature enters, create a 0/1 green Plant creature token for each land you control."}
	solemn := [2]string{"Solemn Simulacrum — search for a basic land",
		"When this creature enters, you may search your library for a basic land card, put that card onto the battlefield tapped, then shuffle."}
	for _, tc := range []struct {
		name          string
		first, second [2]string
		why           string
	}{
		{"Kalonian Hydra before Goreclaw", hydra, goreclaw, "counters before what reads power"},
		{"Lumra before Avenger of Zendikar", lumra, avenger, "lands before what counts them"},
		{"Solemn Simulacrum before Avenger of Zendikar", solemn, avenger, "lands before what counts them"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, batch := range [][][2]string{{tc.second, tc.first}, {tc.first, tc.second}} {
				got, _ := suggestFor(30, batch...)
				if batch[got[0]] != tc.first {
					t.Errorf("batch %q first, order %v: %q must resolve first", batch[0][0], got, tc.first[0])
				}
			}
			if why := TriggerOrderSuggestedWhy([]TriggerTraits{traitsOf(tc.first), traitsOf(tc.second)}, 30); !strings.Contains(why, tc.why) {
				t.Errorf("why %q does not name %q", why, tc.why)
			}
		})
	}
	// Goreclaw's own +1/+1 still goes before a fight it can grow.
	shaman := [2]string{"Temur War Shaman — have it fight target creature you don't control",
		"Whenever a permanent you control is turned face up, if it's a creature, you may have it fight target creature you don't control."}
	if got, _ := suggestFor(30, shaman, goreclaw); !reflect.DeepEqual(got, []int{1, 0}) {
		t.Errorf("order %v: Goreclaw's pump must still resolve before the fight", got)
	}
	// A land put into the hand is not a land on the battlefield.
	trail := traitsOf([2]string{"Trail of Mystery — search for a basic land card, reveal it, put it into your hand",
		"Whenever a face-down creature you control enters, you may search your library for a basic land card, reveal it, put it into your hand, then shuffle."})
	if trail.PutsLands {
		t.Errorf("Trail of Mystery read as putting a land onto the battlefield: %+v", trail)
	}
}

// suggestForSources is suggestFor with each trigger's source named, as
// the view carries it: a counter or a pump on one creature reaches a
// power read only when it is the same creature (#7045).
func suggestForSources(life int, trigs ...[3]string) ([]int, bool, []TriggerTraits) {
	traits := make([]TriggerTraits, len(trigs))
	for i, tr := range trigs {
		traits[i] = TriggerTraitsOf(&StackItemView{Label: tr[0], AbilityText: tr[1], SourceCardID: tr[2]}, nil)
	}
	got, sorted := SuggestTriggerOrder(traits, life)
	return got, sorted, traits
}

// #7045: "counters before what reads power" and "pumps before what reads
// power" fired when the counter or pump landed on one creature and the
// power read was another's (the trig7 audit, seeds 71414 turn 4 and 71108
// turn 7). Neither order changes anything there, so the batch keeps the
// order it came in and the reason line names no power rule. The batches
// where the counter or pump does reach the creature whose power is read
// still sort.
func TestSuggestTriggerOrderPowerRulesReadWhoseCreature(t *testing.T) {
	valgavoth := [3]string{"Valgavoth, Harrower of Souls — put a +1/+1 counter on it and draw a card",
		"Whenever an opponent loses life for the first time during each of their turns, put a +1/+1 counter on Valgavoth and draw a card.", "valgavoth"}
	arsonist := [3]string{"Gleeful Arsonist — damage equal to its power to that player",
		"Whenever an opponent casts a noncreature spell, this creature deals damage equal to its power to that player.", "arsonist"}
	raptor := [3]string{"Marauding Raptor — 2 damage to the creature that entered; +2/+0 if it is a Dinosaur",
		"Whenever another creature you control enters, this creature deals 2 damage to it. If a Dinosaur is dealt damage this way, this creature gets +2/+0 until end of turn.", "raptor"}
	altisaur := [3]string{"Apex Altisaur — it fights up to one target creature you don't control",
		"When this creature enters, it fights up to one target creature you don't control.", "altisaur"}
	for _, tc := range []struct {
		name string
		a, b [3]string
	}{
		{"Valgavoth's counter and Gleeful Arsonist's damage", valgavoth, arsonist},
		{"Marauding Raptor's pump and Apex Altisaur's fight", raptor, altisaur},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, batch := range [][][3]string{{tc.a, tc.b}, {tc.b, tc.a}} {
				got, sorted, traits := suggestForSources(30, batch...)
				if sorted || !reflect.DeepEqual(got, []int{0, 1}) {
					t.Errorf("batch %q first: order %v (sorted %v), want it kept", batch[0][0], got, sorted)
				}
				if why := TriggerOrderSuggestedWhy(traits, 30); strings.Contains(why, "power") {
					t.Errorf("batch %q first: why %q names a power rule", batch[0][0], why)
				}
			}
		})
	}

	// The same source: a creature's own counter or pump before its own
	// power read.
	selfPump := [3]string{"Pyreswipe Hawk — gets +X/+0 until end of turn, X the greatest mana value among artifacts you control",
		"Whenever this creature attacks, it gets +X/+0 until end of turn, where X is the greatest mana value among artifacts you control.", "hawk"}
	selfFight := [3]string{"Grothama — you may have this creature fight Grothama, All-Devouring", "", "hawk"}
	bane := [3]string{"Bane of Progress — destroy all artifacts and enchantments",
		"When this creature enters, destroy all artifacts and enchantments. Put a +1/+1 counter on this creature for each permanent destroyed this way.", "bane"}
	baneFight := [3]string{"Voracious Hydra — fight", "When this creature enters, it fights target creature you don't control.", "bane"}
	// The creature that entered: The Great Henge's counter is on it, and
	// Voracious Hydra's fight reads it.
	henge := [3]string{"The Great Henge — put a +1/+1 counter on it and draw a card",
		"Whenever a nontoken creature you control enters, put a +1/+1 counter on it and draw a card.", "henge"}
	hydra := [3]string{"Voracious Hydra — choose one: double its counters, or fight target creature you don't control",
		"This creature fights target creature you don't control.", "hydra"}
	// A team pump reaches every creature its controller controls.
	team := [3]string{"Rally — creatures you control get +1/+1 until end of turn",
		"Whenever another Ally you control enters, creatures you control get +1/+1 until end of turn.", "rally"}
	for _, tc := range []struct {
		name        string
		first, read [3]string
		why         string
	}{
		{"Pyreswipe Hawk's pump before its Grothama fight", selfPump, selfFight, "pumps before what reads power"},
		{"Bane of Progress's counters before its own fight", bane, baneFight, "counters before what reads power"},
		{"The Great Henge's counter before Voracious Hydra's fight", henge, hydra, "counters before what reads power"},
		{"a team pump before Gleeful Arsonist's damage", team, arsonist, "pumps before what reads power"},
		{"a team pump before Apex Altisaur's fight", team, altisaur, "pumps before what reads power"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, _, _ := suggestForSources(30, tc.read, tc.first)
			if !reflect.DeepEqual(got, []int{1, 0}) {
				t.Errorf("order %v: %q must resolve first", got, tc.first[0])
			}
			if got, _, _ := suggestForSources(30, tc.first, tc.read); !reflect.DeepEqual(got, []int{0, 1}) {
				t.Errorf("order %v: %q must stay first", got, tc.first[0])
			}
			_, _, traits := suggestForSources(30, tc.first, tc.read)
			if why := TriggerOrderSuggestedWhy(traits, 30); !strings.Contains(why, tc.why) {
				t.Errorf("why %q does not name %q", why, tc.why)
			}
		})
	}
}

// #7096: Gray Merchant of Asphodel's drain counts its controller's
// devotion to black as it resolves (CR 700.5), so Metamorphosis
// Fanatic's reanimation goes first: the returned creature's black
// symbols are counted. The trig11 audit had the drain first (seed 94910,
// turn 9, with Myr Battlesphere's four Myr). The Myr are tokens with no
// mana cost, so they add no devotion and keep their place.
func TestSuggestTriggerOrderPutsPermanentsBeforeDevotion(t *testing.T) {
	merchant := [2]string{"Gray Merchant of Asphodel — each opponent loses X life, where X is your devotion to black",
		"When this creature enters, each opponent loses X life, where X is your devotion to black. You gain life equal to the life lost this way."}
	fanatic := [2]string{"Metamorphosis Fanatic — return up to one target creature card from your graveyard to the battlefield",
		"When this creature enters, return up to one target creature card from your graveyard to the battlefield with a lifelink counter on it."}
	battlesphere := [2]string{"Myr Battlesphere — create four 1/1 colorless Myr artifact creature tokens",
		"When this creature enters, create four 1/1 colorless Myr artifact creature tokens."}

	// The seed 94910 batch, as it would have resolved: the drain first.
	traits := []TriggerTraits{traitsOf(merchant), traitsOf(battlesphere), traitsOf(fanatic)}
	// The drain moves to the end, past both; the Myr and the return
	// keep the order they came in.
	got, sorted := SuggestTriggerOrder(traits, 40)
	if !sorted || !reflect.DeepEqual(got, []int{1, 2, 0}) {
		t.Fatalf("order %v (sorted %v): want [1 2 0], Metamorphosis Fanatic's return before Gray Merchant's drain", got, sorted)
	}
	ordered := []TriggerTraits{traits[got[0]], traits[got[1]], traits[got[2]]}
	if why := TriggerOrderSuggestedWhy(ordered, 40); !strings.Contains(why, "permanents before what counts devotion") {
		t.Errorf("why %q does not name the devotion rule", why)
	}

	// Already in the right order: kept.
	if got, sorted := suggestFor(40, fanatic, merchant); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
		t.Errorf("order %v (sorted %v): the return was first and must stay first", got, sorted)
	}
	// A plain token maker adds no devotion: no rule moves it.
	if got, sorted := suggestFor(40, merchant, battlesphere); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
		t.Errorf("order %v (sorted %v): Myr tokens have no mana cost and must not be moved for devotion", got, sorted)
	}

	for _, tc := range []struct {
		name  string
		tr    [2]string
		puts  bool
		reads bool
	}{
		{"Metamorphosis Fanatic's return", fanatic, true, false},
		{"Gray Merchant's drain", merchant, false, true},
		{"Myr Battlesphere's tokens", battlesphere, false, false},
		{"Kodama of the East Tree's put", [2]string{"Kodama of the East Tree — put a permanent card from your hand onto the battlefield",
			"Whenever another nontoken permanent you control enters, if it wasn't put onto the battlefield with this ability, you may put a permanent card with equal or lesser mana value from your hand onto the battlefield."}, true, false},
		{"a token copy (CR 707.2 copies the mana cost)", [2]string{"Helm of the Host — create a token that's a copy of equipped creature",
			"At the beginning of combat on your turn, create a token that's a copy of equipped creature, except the token isn't legendary. That token gains haste."}, true, false},
		{"a land card", [2]string{"Solemn Simulacrum — search for a basic land card and put it onto the battlefield tapped",
			"When this creature enters, you may search your library for a basic land card, put that card onto the battlefield tapped, then shuffle."}, false, false},
		{"a blink", [2]string{"Ephemerate — exile target creature you control, then return it to the battlefield",
			"Exile target creature you control, then return it to the battlefield under its owner's control."}, false, false},
		{"Thassa's Oracle", [2]string{"Thassa's Oracle — look at the top X cards of your library, where X is your devotion to blue",
			"When this creature enters, look at the top X cards of your library, where X is your devotion to blue. Put up to one of them on top of your library and the rest on the bottom of your library in a random order."}, false, true},
	} {
		tr := traitsOf(tc.tr)
		if tr.PutsPermanentCard != tc.puts || tr.ReadsDevotion != tc.reads {
			t.Errorf("%s: PutsPermanentCard %v ReadsDevotion %v, want %v %v", tc.name, tr.PutsPermanentCard, tr.ReadsDevotion, tc.puts, tc.reads)
		}
	}
}

// #7100: Mimic Vat's imprint is a "may", so it goes before Patron of the
// Vein's exile of the same dying card; the Patron's counters are put on
// the Vampires either way (the trig12 audit had the Patron first, seed
// 104101, turns 9 and 10). Mari, the Killing Quill's exile is worth
// something to its controller, so it keeps its place.
func TestSuggestTriggerOrderTakesADyingCardBeforeAnotherExile(t *testing.T) {
	vat := [2]string{"Mimic Vat — exile that card; if you do, return each other card exiled with this artifact to its owner's graveyard",
		"Imprint — Whenever a nontoken creature dies, you may exile that card. If you do, return each other card exiled with this artifact to its owner's graveyard."}
	patron := [2]string{"Patron of the Vein — exile the creature and put a +1/+1 counter on each Vampire you control",
		"Whenever a creature an opponent controls dies, exile it and put a +1/+1 counter on each Vampire you control."}
	mari := [2]string{"Mari, the Killing Quill — exile it with a hit counter on it",
		"Whenever a creature an opponent controls dies, exile it with a hit counter on it."}

	traits := []TriggerTraits{traitsOf(patron), traitsOf(vat)}
	got, sorted := SuggestTriggerOrder(traits, 40)
	if !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
		t.Fatalf("order %v (sorted %v): Mimic Vat must resolve before Patron of the Vein", got, sorted)
	}
	if why := TriggerOrderSuggestedWhy([]TriggerTraits{traits[1], traits[0]}, 40); !strings.Contains(why, "an optional take of a dying card before another exile of it") {
		t.Errorf("why %q does not name the rule", why)
	}
	if got, sorted := suggestFor(40, vat, patron); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
		t.Errorf("order %v (sorted %v): the Vat was first and must stay first", got, sorted)
	}
	if got, sorted := suggestFor(40, mari, vat); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
		t.Errorf("order %v (sorted %v): Mari's exile is the player's call and must keep its place", got, sorted)
	}
	if tr := traitsOf(mari); tr.ExilesDyingCard {
		t.Errorf("Mari, the Killing Quill read as a plain exile of the dying card")
	}
}

// #7101: Pantlaza, Sun-Favored's "discover X, where X is that creature's
// toughness" reads the creature that entered as it resolves, so Llanowar
// Reborn's graft, which moves a +1/+1 counter onto it, goes first (the
// trig12 audit had Pantlaza first, seed 103806, turn 4). Trostani's
// "life equal to that creature's toughness" reads the same.
func TestSuggestTriggerOrderCountersBeforeThatCreaturesToughness(t *testing.T) {
	graft := [2]string{"Llanowar Reborn — graft: you may move a +1/+1 counter from this permanent onto that creature",
		"Graft 1 (This land enters with a +1/+1 counter on it. Whenever a creature enters, you may move a +1/+1 counter from this land onto it.)"}
	pantlaza := [2]string{"Pantlaza, Sun-Favored — discover X",
		"Whenever Pantlaza or another Dinosaur you control enters, you may discover X, where X is that creature's toughness. Do this only once each turn."}
	trostani := [2]string{"Trostani — gain life equal to its toughness",
		"Whenever another creature you control enters, you gain life equal to that creature's toughness."}
	for _, reader := range [][2]string{pantlaza, trostani} {
		got, sorted := suggestFor(40, reader, graft)
		if !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
			t.Errorf("%s: order %v (sorted %v), want the graft first", reader[0], got, sorted)
		}
		if got, sorted := suggestFor(40, graft, reader); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
			t.Errorf("%s: order %v (sorted %v), the graft was first and must stay first", reader[0], got, sorted)
		}
	}
	if why := TriggerOrderSuggestedWhy([]TriggerTraits{traitsOf(graft), traitsOf(pantlaza)}, 40); !strings.Contains(why, "counters on the creature that entered before what reads its size") {
		t.Errorf("why %q does not name the rule", why)
	}
	// Evolve's counter and Marauding Raptor's +2/+0 land on another
	// creature than the one Pantlaza reads, so neither is moved.
	evolve := [2]string{"Evolve — Ripjaw Raptor entered", ""}
	raptor := [2]string{"Marauding Raptor — 2 damage to the creature that entered; +2/+0 if it is a Dinosaur",
		"Whenever another creature you control enters, this creature deals 2 damage to it. If a Dinosaur is dealt damage this way, this creature gets +2/+0 until end of turn."}
	for _, other := range [][2]string{evolve, raptor} {
		if got, sorted := suggestFor(40, pantlaza, other); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
			t.Errorf("%s: order %v (sorted %v), want the batch kept", other[0], got, sorted)
		}
	}
	// The Great Henge's counter lands on the creature that entered.
	henge := [2]string{"The Great Henge — put a +1/+1 counter on it and draw a card",
		"Whenever a nontoken creature you control enters, put a +1/+1 counter on it and draw a card."}
	if !traitsOf(henge).CountersOnEntering {
		t.Errorf("The Great Henge not read as a counter on the creature that entered")
	}
}

// #7102: "you draw a card and lose 1 life" names its loser once, before
// the draw. Phyrexian Arena's loss went before Creeping Bloodsucker's
// gain in the trig12 audit (seed 104111, turns 17 to 19, at 3 life). At
// 1 life the Arena first is lethal (CR 704.5a).
func TestSuggestTriggerOrderReadsADrawAndLoseAsALoss(t *testing.T) {
	arena := [2]string{"Phyrexian Arena — draw a card, lose 1 life", "At the beginning of your upkeep, you draw a card and lose 1 life."}
	bloodsucker := [2]string{"Creeping Bloodsucker — 1 damage to each opponent, gain that much life",
		"At the beginning of your upkeep, this creature deals 1 damage to each opponent. You gain life equal to the damage dealt this way."}
	for _, life := range []int{3, 1} {
		got, sorted := suggestFor(life, arena, bloodsucker)
		if !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
			t.Errorf("life %d: order %v (sorted %v), want Creeping Bloodsucker's gain first", life, got, sorted)
		}
	}
	for _, tc := range []struct {
		name string
		tr   [2]string
		lose int
	}{
		{"Phyrexian Arena", arena, 1},
		{"Phyrexian Arena's label alone", [2]string{arena[0], ""}, 1},
		{"Demonic Covenant", [2]string{"Demonic Covenant — you draw a card and lose 1 life",
			"Whenever one or more Demons you control attack a player, you draw a card and lose 1 life."}, 1},
		{"an opponent's loss", [2]string{"Scrawling Crawler — that player loses 1 life", "Whenever an opponent draws a card, that player loses 1 life."}, 0},
	} {
		if got := traitsOf(tc.tr).LosesLife; got != tc.lose {
			t.Errorf("%s: LosesLife %d, want %d", tc.name, got, tc.lose)
		}
	}
}

// #7103, owner decision (2026-12-21): a +1/+1 counter on a creature the
// trigger's controller controls goes before damage dealt to each
// creature. The trig12 audit had Raging Swordtooth's "1 damage to each
// other creature" first (seed 103800, turn 15); evolve first raises the
// evolving creature's toughness before the damage is checked against it
// (CR 704.5g), and evolve's own comparison (CR 702.100a) reads power and
// toughness, which damage does not change. A counter aimed at "target
// creature", which may be another player's, keeps its place.
func TestSuggestTriggerOrderCountersOnYourCreaturesBeforeDamageToEach(t *testing.T) {
	swordtooth := [2]string{"Raging Swordtooth — 1 damage to each other creature",
		"When this creature enters, it deals 1 damage to each other creature."}
	evolve := [2]string{"Evolve — Raging Swordtooth entered", ""}

	// The seed 103800 batch, as it came: the damage first.
	got, sorted := suggestFor(40, swordtooth, evolve)
	if !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
		t.Fatalf("order %v (sorted %v): evolve must resolve before Raging Swordtooth's damage", got, sorted)
	}
	if why := TriggerOrderSuggestedWhy([]TriggerTraits{traitsOf(evolve), traitsOf(swordtooth)}, 40); !strings.Contains(why, "counters on your creatures before damage to each creature") {
		t.Errorf("why %q does not name the rule", why)
	}
	if got, sorted := suggestFor(40, evolve, swordtooth); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
		t.Errorf("order %v (sorted %v): evolve was first and must stay first", got, sorted)
	}

	bristly := [2]string{"Bristly Bill, Spine Sower — put a +1/+1 counter on target creature",
		"Landfall — Whenever a land you control enters, put a +1/+1 counter on target creature."}
	henge := [2]string{"The Great Henge — put a +1/+1 counter on it and draw a card",
		"Whenever a nontoken creature you control enters, put a +1/+1 counter on it and draw a card."}
	graft := [2]string{"Llanowar Reborn — graft: you may move a +1/+1 counter from this permanent onto that creature",
		"Graft 1 (This land enters with a +1/+1 counter on it. Whenever a creature enters, you may move a +1/+1 counter from this land onto it.)"}
	cordial := [2]string{"Cordial Vampire — put a +1/+1 counter on each Vampire you control",
		"Whenever this creature or another creature dies, put a +1/+1 counter on each Vampire you control."}
	// Another player's creature may be the target: kept.
	if got, sorted := suggestFor(40, swordtooth, bristly); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
		t.Errorf("Bristly Bill: order %v (sorted %v), a targeted counter must keep its place", got, sorted)
	}
	for _, own := range [][2]string{henge, cordial} {
		if got, sorted := suggestFor(40, swordtooth, own); !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
			t.Errorf("%s: order %v (sorted %v), want the counter first", own[0], got, sorted)
		}
	}
	// Graft's creature may be anyone's: kept.
	if got, sorted := suggestFor(40, swordtooth, graft); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
		t.Errorf("graft: order %v (sorted %v), want the batch kept", got, sorted)
	}

	for _, tc := range []struct {
		name    string
		tr      [2]string
		damages bool
	}{
		{"Raging Swordtooth", swordtooth, true},
		{"a sweep of each creature and each player", [2]string{"Pestilence — 1 damage to each creature and each player", ""}, true},
		{"a one-sided sweep", [2]string{"Hellrider-like — 1 damage to each creature your opponents control",
			"Whenever this creature attacks, it deals 1 damage to each creature your opponents control."}, false},
		{"damage to each opponent", [2]string{"Purphoros — 2 damage to each opponent",
			"Whenever another creature you control enters, Purphoros deals 2 damage to each opponent."}, false},
	} {
		if got := traitsOf(tc.tr).DamagesEachCreature; got != tc.damages {
			t.Errorf("%s: DamagesEachCreature %v, want %v", tc.name, got, tc.damages)
		}
	}

	// A counter on the sweep's own source misses "each other creature".
	selfCounter := [3]string{"Raging Swordtooth — put a +1/+1 counter on this creature",
		"Whenever another creature you control dies, put a +1/+1 counter on this creature.", "S"}
	if got, sorted, _ := suggestForSources(40, [3]string{swordtooth[0], swordtooth[1], "S"}, selfCounter); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
		t.Errorf("order %v (sorted %v): a counter on the spared source must keep its place", got, sorted)
	}
}

// #7159, owner decision (2026-12-22), the counterpart of #7103: damage to
// each creature goes before a trigger that puts its controller's creature
// onto the battlefield, so the new creature isn't dealt it.
func TestSuggestTriggerOrderDamageToEachBeforeYourNewCreature(t *testing.T) {
	artisan := [2]string{"Artisan of Kozilek — return target creature card from your graveyard to the battlefield",
		"When you cast this spell, you may return target creature card from your graveyard to the battlefield."}
	kozileksReturn := [2]string{"Kozilek's Return — exile it from your graveyard; if you do, it deals 5 damage to each creature",
		"Whenever you cast an Eldrazi creature spell with mana value 7 or greater, you may exile this card from your graveyard. If you do, this card deals 5 damage to each creature."}

	// The seed 160510 batch, as it came: the reanimation first.
	got, sorted := suggestFor(40, artisan, kozileksReturn)
	if !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
		t.Fatalf("order %v (sorted %v): the 5 damage must resolve before the creature returns", got, sorted)
	}
	if why := TriggerOrderSuggestedWhy([]TriggerTraits{traitsOf(kozileksReturn), traitsOf(artisan)}, 40); !strings.Contains(why, "damage to each creature before your new creature") {
		t.Errorf("why %q does not name the rule", why)
	}
	if got, sorted := suggestFor(40, kozileksReturn, artisan); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
		t.Errorf("order %v (sorted %v): the damage was first and must stay first", got, sorted)
	}

	for _, tc := range []struct {
		name string
		tr   [2]string
		own  bool
	}{
		{"a reanimation", artisan, true},
		{"a creature token", [2]string{"Maker — create a 1/1 white Soldier creature token",
			"Whenever you cast a spell, create a 1/1 white Soldier creature token."}, true},
		{"a creature token by its label alone", [2]string{"Maker — create two 2/2 black Zombies", ""}, true},
		{"a creature card from the hand", [2]string{"Putter — put a creature card from your hand onto the battlefield", ""}, true},
		{"a manifest", [2]string{"Curator Beastie — manifest dread", "Whenever this creature enters or attacks, manifest dread."}, true},
		{"a token copy (Benthic Anomaly)", [2]string{"Benthic Anomaly — create a token that's a copy of one of them",
			"When you cast this spell, choose two target creatures an opponent controls. You create a token that's a copy of one of them, except it's a 1/1 creature token."}, false},
		{"an opponent's token", [2]string{"Giver — each opponent creates a 1/1 green Snake creature token",
			"Whenever you cast a spell, each opponent creates a 1/1 green Snake creature token."}, false},
		{"every player's reanimation", [2]string{"Exhumer — each player returns a creature card from their graveyard to the battlefield",
			"When you cast this spell, each player returns a creature card from their graveyard to the battlefield."}, false},
		{"a creature for its owner", [2]string{"Returner — put target creature card from a graveyard onto the battlefield under its owner's control", ""}, false},
		{"an amass", [2]string{"Orc — amass Orcs 2", "Whenever you cast a spell, amass Orcs 2."}, false},
		{"a Treasure", [2]string{"Hoarder — create a Treasure token", "Whenever you cast a spell, create a Treasure token."}, false},
		{"a creature card to the hand", [2]string{"Regrower — return target creature card from your graveyard to your hand", ""}, false},
		{"a counter on a creature", [2]string{"Trainer — put a +1/+1 counter on target creature", ""}, false},
	} {
		if got := traitsOf(tc.tr).PutsOwnCreature; got != tc.own {
			t.Errorf("%s: PutsOwnCreature %v, want %v", tc.name, got, tc.own)
		}
		if tc.own {
			if got, sorted := suggestFor(40, tc.tr, kozileksReturn); !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
				t.Errorf("%s: order %v (sorted %v), want the damage first", tc.name, got, sorted)
			}
		} else if got, sorted := suggestFor(40, tc.tr, kozileksReturn); strings.Contains(tc.name, "Benthic") && (sorted || !reflect.DeepEqual(got, []int{0, 1})) {
			t.Errorf("%s: order %v (sorted %v), want the batch kept", tc.name, got, sorted)
		}
	}

	// Damage to only the opponents' creatures leaves the new one alone.
	oneSided := [2]string{"Hellrider-like — 1 damage to each creature your opponents control",
		"Whenever this creature attacks, it deals 1 damage to each creature your opponents control."}
	if got, sorted := suggestFor(40, artisan, oneSided); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
		t.Errorf("a one-sided sweep: order %v (sorted %v), want the batch kept", got, sorted)
	}
}

// #7130: evolve's counter goes on the evolving creature (CR 702.100a),
// never on the creature whose entering triggered it. Apex Altisaur's
// fight reads only its own power, so with both sources named the batch
// keeps its order (the trig13 audit had evolve moved first, seed 131209,
// turn 9). With no sources named it is not known to miss, and the evolve
// still goes first (#6963).
func TestSuggestTriggerOrderEvolveMissesAnotherSourcesFight(t *testing.T) {
	evolve := [3]string{"Evolve — Apex Altisaur entered", "", "evolver"}
	altisaur := [3]string{"Apex Altisaur — it fights up to one target creature you don't control",
		"When this creature enters, it fights up to one target creature you don't control.", "altisaur"}
	got, sorted, traits := suggestForSources(30, altisaur, evolve)
	if sorted || !reflect.DeepEqual(got, []int{0, 1}) {
		t.Errorf("order %v (sorted %v): the evolve counter misses the Altisaur's fight, want the batch kept", got, sorted)
	}
	if why := TriggerOrderSuggestedWhy([]TriggerTraits{traits[1], traits[0]}, 30); strings.Contains(why, "power") {
		t.Errorf("why %q names a power rule", why)
	}
	if !traitsOf([2]string{evolve[0], ""}).BoostsSelf {
		t.Errorf("evolve not read as a counter on its own source")
	}
}

// #7157: evolve compares the creature that entered with the evolving
// creature as it resolves (CR 702.100a, an intervening "if" checked
// again then, CR 603.4), so Llanowar Reborn's graft, which moves a +1/+1
// counter onto that creature, goes first. The trigaudit2 audit (seed
// 160135, turn 18) had evolve first, for "counters before what reads
// them": graft's reminder, "enters with a +1/+1 counter on it", was read
// as a trigger whose result grows with the counters already there.
func TestSuggestTriggerOrderGraftBeforeEvolve(t *testing.T) {
	evolve := [2]string{"Evolve — Wayta, Trainer Prodigy entered", ""}
	graft := [2]string{"Llanowar Reborn — graft: you may move a +1/+1 counter from this permanent onto that creature",
		"Graft 1 (This land enters with a +1/+1 counter on it. Whenever a creature enters, you may move a +1/+1 counter from this land onto it.)"}
	got, sorted := suggestFor(30, evolve, graft)
	if !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
		t.Errorf("order %v (sorted %v), want the graft before evolve", got, sorted)
	}
	if got, sorted := suggestFor(30, graft, evolve); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
		t.Errorf("order %v (sorted %v), the graft was first and must stay first", got, sorted)
	}
	if why := TriggerOrderSuggestedWhy([]TriggerTraits{traitsOf(graft), traitsOf(evolve)}, 30); !strings.Contains(why, "counters on the creature that entered before what reads its size") {
		t.Errorf("why %q does not name the rule", why)
	}
	if traitsOf(graft).ReadsCounters {
		t.Errorf("graft's reminder read as a trigger that reads the counters already there")
	}
	// A real reader of counters still is one.
	sage := [2]string{"Evolution Sage — proliferate", "Whenever a land you control enters, proliferate."}
	if !traitsOf(sage).ReadsCounters {
		t.Errorf("proliferate no longer read as reading counters")
	}
}

// #7158: Jacked Rabbit's "tokens equal to this creature's power" reads
// only its own source's power, so Pyreswipe Hawk's "it gets +X/+0", on
// the Hawk, misses it (the trigaudit2 audit moved the Hawk first for
// "pumps before what reads power", seed 160003, turn 22).
func TestSuggestTriggerOrderOwnPumpMissesAnotherSourcesOwnPowerRead(t *testing.T) {
	rabbit := [3]string{"Jacked Rabbit — create a number of 1/1 white Rabbit tokens equal to its power",
		"Whenever this creature attacks, create a number of 1/1 white Rabbit creature tokens equal to this creature's power.", "rabbit"}
	hawk := [3]string{"Pyreswipe Hawk — gets +X/+0 until end of turn, X the greatest mana value among artifacts you control",
		"Whenever this creature attacks, it gets +X/+0 until end of turn, where X is the greatest mana value among artifacts you control.", "hawk"}
	got, sorted, traits := suggestForSources(30, rabbit, hawk)
	if sorted || !reflect.DeepEqual(got, []int{0, 1}) {
		t.Errorf("order %v (sorted %v): the Hawk's pump misses the Rabbit's read, want the batch kept", got, sorted)
	}
	if why := TriggerOrderSuggestedWhy([]TriggerTraits{traits[1], traits[0]}, 30); strings.Contains(why, "power") {
		t.Errorf("why %q names a power rule", why)
	}
	if !traits[0].ReadsOwnPower {
		t.Errorf("Jacked Rabbit not read as reading only its own power")
	}
	// With the Rabbit's own pump (one source) the pump still goes first.
	selfPump := [3]string{"Jacked Rabbit — it gets +2/+0 until end of turn",
		"Whenever this creature attacks, it gets +2/+0 until end of turn.", "rabbit"}
	if got, sorted, _ := suggestForSources(30, rabbit, selfPump); !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
		t.Errorf("order %v (sorted %v): a pump on the reader itself must go first", got, sorted)
	}
	// "its power" after a condition on another creature reads that
	// creature, which a pump on "it" may reach: not an own read.
	other := [2]string{"Wrathful Raptors — the damaged Dinosaur deals that much damage",
		"Whenever a Dinosaur you control is dealt damage, it deals damage equal to its power to any target."}
	if traitsOf(other).ReadsOwnPower {
		t.Errorf("a read of another creature's power taken as an own read")
	}
}

// #7180, #7158's first left-over batch (trigaudit2 audit, seed 160235, turn 9):
// Printlifter Ooze's 0/0 token "enters with X +1/+1 counters on it" was
// moved before Temur War Shaman's fight, for "counters before what reads
// power". The counters are on a token that did not exist when the
// fight's creatures were set: "it", the creature turned face up, and a
// target chosen as the trigger was put on the stack (CR 603.3d). Either
// order does the same, so the batch keeps its order.
func TestSuggestTriggerOrderCountersOnANewTokenMissAFight(t *testing.T) {
	ooze := [2]string{"Printlifter Ooze — create a 0/0 green Ooze token with trample and X +1/+1 counters",
		"Whenever this creature or another creature you control is turned face up, create a 0/0 green Ooze creature token with trample. The token enters with X +1/+1 counters on it, where X is the number of other creatures you control."}
	shaman := [2]string{"Temur War Shaman — have it fight target creature you don't control",
		"Whenever a permanent you control is turned face up, if it's a creature, you may have it fight target creature you don't control."}
	if got, sorted := suggestFor(30, shaman, ooze); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
		t.Errorf("order %v (sorted %v): the token's counters miss the fight, want the batch kept", got, sorted)
	}
	if why := TriggerOrderSuggestedWhy([]TriggerTraits{traitsOf(ooze), traitsOf(shaman)}, 30); strings.Contains(why, "power") {
		t.Errorf("why %q names a power rule", why)
	}
	// A count of power across the board can reach the new token: Goreclaw's
	// "each creature you control with power 4 or greater" still goes after.
	goreclaw := [2]string{"Goreclaw, Terror of Qal Sisma — each creature you control with power 4 or greater gets +1/+1 and trample",
		"Whenever Goreclaw attacks, each creature you control with power 4 or greater gets +1/+1 and gains trample until end of turn."}
	if got, sorted := suggestFor(30, goreclaw, ooze); !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
		t.Errorf("order %v (sorted %v): the token can join Goreclaw's count, want it first", got, sorted)
	}
	// A counter on an existing creature still goes before the fight.
	evolve := [2]string{"Evolve — Apex Altisaur entered", ""}
	if got, sorted := suggestFor(30, shaman, evolve); !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
		t.Errorf("order %v (sorted %v): a counter on an existing creature must go before the fight", got, sorted)
	}
}

// #7181, #7158's second left-over batch (seed 160337, turn 14): Orochi
// Soul-Reaver's Treasure and manifest were moved before Drana's "+1/+1
// counter on each attacking creature you control", for "tokens before
// what counts them". A permanent put onto the battlefield is attacking
// only when the effect says so (CR 508.4), so neither is counted; the
// batch keeps its order. A token made tapped and attacking still goes
// first.
func TestSuggestTriggerOrderNonAttackingTokensMissAnAttackerCount(t *testing.T) {
	drana := [2]string{"Drana — a +1/+1 counter on each attacking creature you control",
		"Whenever Drana deals combat damage to a player, put a +1/+1 counter on each attacking creature you control."}
	orochi := [2]string{"Orochi Soul-Reaver — create a Treasure and manifest the top card of that player's library",
		"Whenever one or more creatures you control deal combat damage to a player, create a Treasure token and manifest the top card of that player's library. (Put it onto the battlefield face down as a 2/2 creature. Turn it face up any time for its mana cost if it's a creature card.)"}
	if got, sorted := suggestFor(30, drana, orochi); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
		t.Errorf("order %v (sorted %v): the Treasure and manifest aren't attacking, want the batch kept", got, sorted)
	}
	if why := TriggerOrderSuggestedWhy([]TriggerTraits{traitsOf(orochi), traitsOf(drana)}, 30); strings.Contains(why, "tokens before what counts them") {
		t.Errorf("why %q names the token-count rule", why)
	}
	ainok := [2]string{"Ainok Strike Leader — a tapped and attacking Goblin for each opponent",
		"Whenever you attack with this creature and/or your commander, for each opponent, create a 1/1 red Goblin creature token that's tapped and attacking that player."}
	if got, sorted := suggestFor(30, drana, ainok); !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
		t.Errorf("order %v (sorted %v): attacking Goblins are counted, want them first", got, sorted)
	}
	// A count of every creature still counts the manifest.
	team := [2]string{"Cathars' Crusade — a +1/+1 counter on each creature you control",
		"Whenever a creature you control enters, put a +1/+1 counter on each creature you control."}
	if got, sorted := suggestFor(30, team, orochi); !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
		t.Errorf("order %v (sorted %v): the manifest is counted by 'each creature you control', want it first", got, sorted)
	}
}
