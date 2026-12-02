package legal_test

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// creature_card_name_test.go — #6097: a card-name prompt that asks for a
// creature card name (Psychic Paper) offers only creature card names the
// card database knows, marks its open set as the narrower one, and every
// answer it offers is accepted.

type legalCreatureNames []string

func (f legalCreatureNames) CreatureCardName(name string) (string, bool) {
	for _, n := range f {
		if strings.EqualFold(n, strings.TrimSpace(name)) {
			return n, true
		}
	}
	return "", false
}

func (f legalCreatureNames) SearchCreatureCardNames(string, int) []string { return nil }

func TestCreatureCardNamePromptOffersCreatureCardNames(t *testing.T) {
	prev := game.CreatureCardNames
	game.CreatureCardNames = legalCreatureNames{"Serra Angel", "Grizzly Bears"}
	t.Cleanup(func() { game.CreatureCardNames = prev })

	g := newTable(t)
	me, opp := g.Seats[0], g.Seats[1]
	battlefieldCard(g, opp, typedCreature("Serra Angel", "Angel"))
	// A creature whose name no creature card has (a test-only name), and
	// a noncreature: neither is offered.
	battlefieldCard(g, opp, typedCreature("Homebrew Beast", "Beast"))
	battlefieldCard(g, opp, game.Card{Name: "Sol Ring", TypeLine: "Artifact"})
	g.WithWriteLock(func() {
		g.QueueCardNamePromptForEffect(game.CardNamePrompt{
			Chooser: me.ID, Source: uuid.New(), Reason: "Psychic Paper", CreatureCardName: true,
		})
	})

	moves := legal.EnumerateFor(g, me.ID)
	if len(moves) != 1 || !strings.HasSuffix(moves[0].Label, ": Serra Angel") {
		t.Fatalf("want Serra Angel alone, got %v", labels(moves))
	}
	if moves[0].Value == nil || moves[0].Value.Kind != legal.ValueCreatureCardName {
		t.Errorf("the move does not say its name is an open creature card name: %+v", moves[0].Value)
	}
	dispatchAll(t, g, me.ID, moves)
}

func TestCreatureCardNamePromptFallsBackToARealCreature(t *testing.T) {
	prev := game.CreatureCardNames
	game.CreatureCardNames = legalCreatureNames{"Serra Angel", "Grizzly Bears"}
	t.Cleanup(func() { game.CreatureCardNames = prev })

	g := newTable(t)
	me := g.Seats[0]
	g.WithWriteLock(func() {
		g.QueueCardNamePromptForEffect(game.CardNamePrompt{
			Chooser: me.ID, Source: uuid.New(), Reason: "Psychic Paper", CreatureCardName: true,
		})
	})
	moves := legal.EnumerateFor(g, me.ID)
	if len(moves) != 1 || !strings.HasSuffix(moves[0].Label, ": Grizzly Bears") {
		t.Fatalf("want the Grizzly Bears fallback, got %v", labels(moves))
	}
	dispatchAll(t, g, me.ID, moves)
}
