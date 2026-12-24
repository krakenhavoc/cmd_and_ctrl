package legal_test

import (
	"fmt"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// choose_cards_covering_test.go: #7521. A prompt with a floor above zero has
// no empty answer, so its seat has a move only if the enumerator finds a set
// the card's rule accepts. A rule that wants one card of each kind over a
// board that is mostly one kind used to run the subset walk's budget dry
// first, and the table stopped.

// subtypeSlot is "a <land type>", Global Ruin's slot.
func subtypeSlot(sub string) game.SlotFits {
	return func(c game.Card) bool { return c.HasSubtype(sub) }
}

func slotRule(slots ...game.SlotFits) func([]game.Card) bool {
	return func(picked []game.Card) bool { return game.FillsDistinctSlots(picked, slots) }
}

func TestChooseCardsWithAFloorAlwaysOffersACoveringSet(t *testing.T) {
	// A board is its lots in order: the scarce kinds last.
	type lot struct {
		typeLine string
		colors   []string
		n        int
		power    int
	}
	oneOfEach := effects.LilianaKeepsOneOfEachType
	types := func(names ...string) []game.SlotFits {
		var out []game.SlotFits
		for _, n := range names {
			out = append(out, effects.TypeSlot(n))
		}
		return out
	}
	for _, tc := range []struct {
		name     string
		board    []lot
		min, max int
		rule     func([]game.Card) bool
	}{
		{"three types, tokens first", []lot{{"Creature — Saproling", nil, 40, 0}, {"Basic Land — Forest", nil, 12, 0}, {"Artifact", nil, 1, 0}},
			1, 3, oneOfEach([]string{"artifact", "creature", "land"})},
		{"five types, creatures first", []lot{{"Creature — Beast", nil, 14, 0}, {"Basic Land — Forest", nil, 10, 0}, {"Artifact", nil, 2, 0}, {"Enchantment", nil, 1, 0}, {"Legendary Planeswalker — Liliana", nil, 1, 0}},
			1, 5, oneOfEach([]string{"artifact", "creature", "enchantment", "land", "planeswalker"})},
		{"every type, many combinations", []lot{{"Creature — Beast", nil, 20, 0}, {"Land", nil, 12, 0}, {"Land Creature — Forest Dryad", nil, 1, 0}, {"Artifact Creature — Golem", nil, 3, 0}, {"Enchantment Creature — God", nil, 2, 0}, {"Artifact", nil, 5, 0}, {"Enchantment", nil, 4, 0}, {"Legendary Planeswalker — Liliana", nil, 1, 0}, {"Battle — Siege", nil, 1, 0}},
			1, 6, oneOfEach([]string{"artifact", "battle", "creature", "enchantment", "land", "planeswalker"})},
		{"four types, no lands", []lot{{"Creature — Beast", nil, 16, 0}, {"Artifact", nil, 4, 0}, {"Enchantment", nil, 1, 0}, {"Legendary Planeswalker — Liliana", nil, 1, 0}},
			1, 4, oneOfEach([]string{"artifact", "creature", "enchantment", "planeswalker"})},
		{"exactly three slots", []lot{{"Creature — Beast", nil, 40, 0}, {"Basic Land — Forest", nil, 10, 0}, {"Artifact", nil, 1, 0}},
			3, 3, slotRule(types("artifact", "creature", "land")...)},
		{"exactly five slots, two filled by one kind", []lot{{"Creature — Beast", nil, 14, 0}, {"Basic Land — Forest", nil, 10, 0}, {"Legendary Planeswalker — Liliana", nil, 1, 0}, {"Artifact Enchantment", nil, 2, 0}},
			5, 5, slotRule(types("artifact", "creature", "enchantment", "land", "planeswalker")...)},
		{"land types", []lot{{"Basic Land — Forest", nil, 10, 0}, {"Basic Land — Island", nil, 4, 0}, {"Basic Land — Plains", nil, 1, 0}, {"Basic Land — Swamp", nil, 1, 0}, {"Basic Land — Mountain", nil, 1, 0}},
			5, 5, slotRule(subtypeSlot("Forest"), subtypeSlot("Island"), subtypeSlot("Plains"), subtypeSlot("Swamp"), subtypeSlot("Mountain"))},
		{"colours", []lot{{"Sorcery", []string{"G"}, 14, 0}, {"Sorcery", []string{"U"}, 2, 0}, {"Sorcery", []string{"W"}, 1, 0}, {"Sorcery", []string{"B"}, 1, 0}, {"Sorcery", []string{"R"}, 1, 0}},
			5, 5, slotRule(effects.ColorSlot("W"), effects.ColorSlot("U"), effects.ColorSlot("B"), effects.ColorSlot("R"), effects.ColorSlot("G"))},
		// Celestial Judgment: a creature of each different power among them.
		{"powers", []lot{{"Creature — Beast", nil, 12, 1}, {"Creature — Beast", nil, 8, 2}, {"Creature — Beast", nil, 4, 3}, {"Creature — Beast", nil, 2, 4}, {"Creature — Beast", nil, 1, 5}, {"Creature — Beast", nil, 1, 6}, {"Creature — Beast", nil, 1, 7}, {"Creature — Beast", nil, 1, 8}},
			8, 8, effects.MidB13DifferentPowers},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := newTable(t)
			me := g.Seats[0]
			var ids []uuid.UUID
			for _, l := range tc.board {
				for range l.n {
					ids = append(ids, battlefieldCard(g, me, game.Card{Name: fmt.Sprintf("Card%d", len(ids)), TypeLine: l.typeLine, Colors: l.colors, Power: l.power, Toughness: 1}))
				}
			}
			g.WithWriteLock(func() {
				g.QueueChooseCardsForEffect(chooseCardsHooked(game.ChooseCardsPrompt{
					Chooser: me.ID, FromPlayer: me.ID, Question: "Keep one of each",
					Cards: ids, Min: tc.min, Max: tc.max, Zone: game.ZoneBattlefield,
				}, nil, tc.rule))
			})
			moves := legal.EnumerateFor(g, me.ID)
			if len(moves) == 0 {
				t.Fatal("the seat owing the choice is offered no move")
			}
			if len(moves) > 12 {
				t.Errorf("%d moves, over the per-source cap of 12", len(moves))
			}
			dispatchAll(t, g, me.ID, moves)
		})
	}
}

// TestChooseCardsCoveringSearchIsOnlyAFallback: where the ordinary walk finds
// an answer, the moves and their order are the ordinary walk's.
func TestChooseCardsCoveringSearchIsOnlyAFallback(t *testing.T) {
	g := newTable(t)
	me := g.Seats[0]
	var ids []uuid.UUID
	for i, tl := range []string{"Creature — Beast", "Creature — Beast", "Artifact"} {
		ids = append(ids, battlefieldCard(g, me, game.Card{Name: fmt.Sprintf("Card%d", i), TypeLine: tl, Toughness: 1}))
	}
	g.WithWriteLock(func() {
		g.QueueChooseCardsForEffect(chooseCardsHooked(game.ChooseCardsPrompt{
			Chooser: me.ID, FromPlayer: me.ID, Question: "Keep one of each",
			Cards: ids, Min: 1, Max: 2, Zone: game.ZoneBattlefield,
		}, nil, effects.LilianaKeepsOneOfEachType([]string{"artifact", "creature"})))
	})
	moves := legal.EnumerateFor(g, me.ID)
	want := [][]uuid.UUID{{ids[0], ids[2]}, {ids[1], ids[2]}}
	if len(moves) != len(want) {
		t.Fatalf("moves %v, want %d", labels(moves), len(want))
	}
	for i, m := range moves {
		got := pickedCardIDs(t, m)
		if len(got) != 2 || got[0] != want[i][0] || got[1] != want[i][1] {
			t.Errorf("move %d is %q, want the pool-order set %d", i, m.Label, i)
		}
	}
}
