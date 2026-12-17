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
			TriggerTraits{MakesCounters: true, Draws: true, Discards: true}},
		{"a token's granted ability", "Ophiomancer — create a Snake",
			`At the beginning of each upkeep, if you control no Snakes, create a 1/1 black Snake creature token with deathtouch and "When this creature dies, draw a card."`,
			TriggerTraits{MakesTokens: true, MakesCreatures: true}},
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
