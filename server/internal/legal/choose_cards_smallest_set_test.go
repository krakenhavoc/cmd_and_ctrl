package legal_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// choose_cards_smallest_set_test.go: #8408. Winter, Cynical Opportunist's
// "exile any number of cards from your graveyard with four or more card
// types among them" is an optional choose_cards prompt with a set rule.
// The walk offers the first accepted set of each size in graveyard order,
// so a permanent deep in the graveyard came only inside a long prefix: the
// bot exiled fourteen cards for Metamorphosis Fanatic where four would do
// (bot159, seed 1590000 turn 8).

// winterGraveyard is 29 one-type cards whose first four already hold four
// types, then an enchantment last: the card worth putting.
func winterGraveyard(t *testing.T) (*game.Game, *game.Player, []uuid.UUID, uuid.UUID) {
	t.Helper()
	g := newTable(t)
	me := g.Seats[0]
	lines := []string{"Creature — Elf", "Basic Land — Forest", "Instant", "Sorcery"}
	var ids []uuid.UUID
	for i := range 29 {
		ids = append(ids, graveyardCard(me, game.Card{Name: fmt.Sprintf("Card%d", i), TypeLine: lines[i%len(lines)]}))
	}
	want := graveyardCard(me, game.Card{Name: "Deadbridge Chant", TypeLine: "Enchantment"})
	ids = append(ids, want)
	g.WithWriteLock(func() {
		g.QueueChooseCardsForEffect(chooseCardsHooked(game.ChooseCardsPrompt{
			Chooser: me.ID, FromPlayer: me.ID,
			Question: "Winter, Cynical Opportunist — you may exile any number of cards from your graveyard with four or more card types among them",
			Cards:    ids, Min: 0, Max: 0, Zone: game.ZoneGraveyard,
		}, nil, effects.Cmdr2S29FourCardTypes))
	})
	return g, me, ids, want
}

// setsHolding is the sizes of the offered sets that name id.
func setsHolding(t *testing.T, moves []legal.Move, id uuid.UUID) []int {
	t.Helper()
	var out []int
	for _, m := range moves {
		if m.Type != legal.TypeResolveChoice {
			continue
		}
		if got := pickedCardIDs(t, m); slices.Contains(got, id) {
			out = append(out, len(got))
		}
	}
	return out
}

func TestSetRulePromptOffersTheSmallestSetHoldingTheBestCard(t *testing.T) {
	g, me, _, want := winterGraveyard(t)
	moves := legal.EnumerateForWithOptions(g, me.ID, legal.Options{
		OrderTargets: func(c legal.TargetCandidate) float64 {
			if c.ID == want {
				return 10
			}
			return 0
		},
		SmallestSetPerCard: true,
	})
	sizes := setsHolding(t, moves, want)
	if !slices.Contains(sizes, 4) {
		t.Fatalf("no four-card set holding the enchantment was offered (sets holding it: %v); offered %v", sizes, labels(moves))
	}
	if len(moves) > 13 {
		t.Errorf("%d moves, over the per-source cap of 12 and the empty answer", len(moves))
	}
	dispatchAll(t, g, me.ID, moves)
}

// Without the option, or without a ranking, the list is the walk's: the
// enchantment at the bottom of the graveyard is in no offered set.
func TestSetRulePromptWithoutTheOptionIsUnchanged(t *testing.T) {
	for _, opts := range []legal.Options{
		{},
		{OrderTargets: func(legal.TargetCandidate) float64 { return 0 }},
		{SmallestSetPerCard: true},
	} {
		g, me, _, want := winterGraveyard(t)
		if sizes := setsHolding(t, legal.EnumerateForWithOptions(g, me.ID, opts), want); len(sizes) != 0 {
			t.Errorf("options %+v offered sets holding the last card (sizes %v); the walk alone should not reach it", opts, sizes)
		}
	}
}

// A prompt with no set rule is left alone: its singles are the walk's.
func TestSmallestSetPerCardNeedsASetRule(t *testing.T) {
	g := newTable(t)
	me := g.Seats[0]
	var ids []uuid.UUID
	for i := range 20 {
		ids = append(ids, graveyardCard(me, game.Card{Name: fmt.Sprintf("Card%d", i), TypeLine: "Sorcery"}))
	}
	g.WithWriteLock(func() {
		g.QueueChooseCardsForEffect(chooseCardsHooked(game.ChooseCardsPrompt{
			Chooser: me.ID, FromPlayer: me.ID, Question: "Exile any number",
			Cards: ids, Min: 0, Max: 0, Zone: game.ZoneGraveyard,
		}, nil, nil))
	})
	rank := func(c legal.TargetCandidate) float64 {
		if c.ID == ids[19] {
			return 10
		}
		return 0
	}
	with := labels(legal.EnumerateForWithOptions(g, me.ID, legal.Options{OrderTargets: rank, SmallestSetPerCard: true}))
	without := labels(legal.EnumerateForWithOptions(g, me.ID, legal.Options{OrderTargets: rank}))
	if !slices.Equal(with, without) {
		t.Errorf("a prompt with no set rule changed:\n with    %v\n without %v", with, without)
	}
}

// A rule a single card meets (Eerie Ultimatum's "with different names")
// rewards a big set, and the walk's list is left as it was.
func TestSmallestSetPerCardLeavesARuleSinglesMeet(t *testing.T) {
	g := newTable(t)
	me := g.Seats[0]
	var ids []uuid.UUID
	for i := range 20 {
		ids = append(ids, graveyardCard(me, game.Card{Name: fmt.Sprintf("Card%d", i), TypeLine: "Creature — Beast"}))
	}
	distinct := func(picked []game.Card) bool {
		seen := map[string]bool{}
		for _, c := range picked {
			if seen[c.Name] {
				return false
			}
			seen[c.Name] = true
		}
		return true
	}
	g.WithWriteLock(func() {
		g.QueueChooseCardsForEffect(chooseCardsHooked(game.ChooseCardsPrompt{
			Chooser: me.ID, FromPlayer: me.ID, Question: "Return any number with different names",
			Cards: ids, Min: 0, Max: 0, Zone: game.ZoneGraveyard,
		}, nil, distinct))
	})
	rank := func(c legal.TargetCandidate) float64 {
		if c.ID == ids[19] {
			return 10
		}
		return 0
	}
	with := labels(legal.EnumerateForWithOptions(g, me.ID, legal.Options{OrderTargets: rank, SmallestSetPerCard: true}))
	without := labels(legal.EnumerateForWithOptions(g, me.ID, legal.Options{OrderTargets: rank}))
	if !slices.Equal(with, without) {
		t.Errorf("a rule single cards meet changed:\n with    %v\n without %v", with, without)
	}
}
