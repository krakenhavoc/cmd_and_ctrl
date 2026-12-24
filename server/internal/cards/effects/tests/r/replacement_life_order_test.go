package testsr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
)

// replacement_life_order_test.go — #7930: the life-gain replacements
// declare their modification (ADR 0013, the #7549 and #7556 amendments),
// so two doublers on different cards apply without a CR 616.1 prompt, and
// an adder beside a doubler opens the prompt with the order that gains
// the most.

func TestTwoLifeDoublersOnDifferentCardsAreNotAPrompt(t *testing.T) {
	for _, names := range [][]string{
		{"Boon Reflection", "Rhox Faithmender"},
		{"The Wind Crystal", "Rhox Faithmender"},
		{"Leyline of Hope", "Angel of Vitality"},
	} {
		t.Run(names[0]+" and "+names[1], func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			for _, n := range names {
				seedReplacementCard(t, g, n, me.ID)
			}
			before := me.Life
			if err := g.ChangePlayerLifeForEffect(uuid.Nil, me.ID, 3); err != nil {
				t.Fatal(err)
			}
			want := 12
			if names[0] == "Leyline of Hope" {
				want = 5
			}
			if got := g.Seats[0].Life - before; got != want || replacementOrderPrompts(g) != 0 {
				t.Errorf("gained %d with %d ordering prompts; want %d and none", got, replacementOrderPrompts(g), want)
			}
		})
	}
}

func TestAnAdderBesideALifeDoublerSuggestsAddingFirst(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	leyline := seedReplacementCard(t, g, "Leyline of Hope", me.ID).String()
	seedReplacementCard(t, g, "Rhox Faithmender", me.ID)
	before := me.Life
	if err := g.ChangePlayerLifeForEffect(uuid.Nil, me.ID, 3); err != nil {
		t.Fatal(err)
	}
	if replacementOrderPrompts(g) != 1 {
		t.Fatalf("%d ordering prompts, want 1", replacementOrderPrompts(g))
	}
	got, why := suggestedOrder(t, g, me.ID)
	if len(got) != 2 || got[0] != leyline || why != "most life: 8 instead of 7" {
		t.Errorf("suggested %v (%s), want Leyline of Hope %s first (most life: 8 instead of 7)", got, why, leyline)
	}
	acceptSuggestion(t, g)
	if gained := g.Seats[0].Life - before; gained != 8 {
		t.Errorf("gained %d, want 8", gained)
	}
}

// Plague Drone turns an opponent's gain into a loss: not a fixed change of
// the amount, so beside Rhox Faithmender the gainer still orders them.
func TestAGainTurnedIntoALossStillPrompts(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	seedReplacementCard(t, g, "Plague Drone", g.Seats[1].ID)
	seedReplacementCard(t, g, "Rhox Faithmender", g.Seats[0].ID)
	if err := g.ChangePlayerLifeForEffect(uuid.Nil, g.Seats[0].ID, 3); err != nil {
		t.Fatal(err)
	}
	if replacementOrderPrompts(g) != 1 {
		t.Errorf("%d ordering prompts, want 1", replacementOrderPrompts(g))
	}
	if _, why := suggestedOrder(t, g, g.Seats[0].ID); why != "" {
		t.Errorf("suggested %q, want nothing", why)
	}
}

// Alhammarret's Archive's gain stays undeclared: the snapshot corpus's
// life_order board is the prompt between it and Rhox Faithmender, and its
// fixture is never edited (#522).
func TestAlhammarretsArchiveBesideRhoxStillPrompts(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	seedReplacementCard(t, g, "Alhammarret's Archive", me.ID)
	seedReplacementCard(t, g, "Rhox Faithmender", me.ID)
	if err := g.ChangePlayerLifeForEffect(uuid.Nil, me.ID, 3); err != nil {
		t.Fatal(err)
	}
	if replacementOrderPrompts(g) != 1 {
		t.Errorf("%d ordering prompts, want 1", replacementOrderPrompts(g))
	}
}
