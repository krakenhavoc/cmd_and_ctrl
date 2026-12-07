package testsu

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// word_prompt_more_test.go — S82 seam S8-35 (#6479): Tainted Monkey and
// Aesthetic Consultation, driven through the engine.

const (
	s835TaintedMonkey = "c223712b-2aa0-4ed5-9f75-ac33ccd87a2a"
	s835Aesthetic     = "8789d5fa-101c-457a-90ec-5cf067f5289b"
)

func TestS835MoreAreFull(t *testing.T) {
	for oracle, name := range map[string]string{s835TaintedMonkey: "Tainted Monkey", s835Aesthetic: "Aesthetic Consultation"} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: %+v", name, spec)
		}
	}
}

func TestTaintedMonkeyDrainsWhenTheMilledCardHasTheWord(t *testing.T) {
	effectstest.InstallRulesTexts(t, map[string]string{
		"s835-draw": "Draw a card.",
		"s835-life": "You gain 3 life.",
	})
	for _, tc := range []struct {
		name, top, word string
		lost            int
	}{
		{"the word", "s835-draw", "DRAW", 3},
		{"not the word", "s835-life", "draw", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, me, opp := s835Table(t)
			monkey := effectstest.PushCatalogPermanent(g, me.ID, "Tainted Monkey", "Creature — Monkey", s835TaintedMonkey, false)
			top := effectstest.PutOnTopOfLibrary(g, opp, "Top", "Sorcery", tc.top)
			life := effectstest.LifeOf(g, opp.ID)
			if err := g.ActivateCatalogAbility(me.ID, monkey, 0, game.ActivateAbilityParams{
				Strict: true, Targets: effectstest.PlayerRefs(opp.ID),
			}); err != nil {
				t.Fatalf("activate: %v", err)
			}
			effectstest.PassPriorityAroundTable(t, g)
			effectstest.AnswerWord(t, g, me.ID, tc.word)
			inYard := false
			for _, c := range opp.Graveyard.Cards {
				inYard = inYard || c.InstanceID == top
			}
			if !inYard {
				t.Error("the top card was not milled")
			}
			if got := life - effectstest.LifeOf(g, opp.ID); got != tc.lost {
				t.Errorf("lost %d life, want %d", got, tc.lost)
			}
		})
	}
}

func TestAestheticConsultationExilesSixThenFindsACardWithArt(t *testing.T) {
	g, me, _ := s835Table(t)
	effectstest.EmptyLibrary(me)
	// Bottom to top: a Guay card under two others, then six on top that
	// are exiled first — one of them by Guay, which must not be the find.
	var under, found, skipped []uuid.UUID
	push := func(name, artist string) uuid.UUID {
		id := uuid.New()
		me.Library.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID,
			Printed: &game.PrintedFacts{Artist: artist}})
		return id
	}
	under = append(under, push("Deep", "Rebecca Guay"))
	found = append(found, push("Find", "Mark Tedin & Rebecca Guay"))
	skipped = append(skipped, push("Miss 1", "Mark Tedin"), push("Miss 2", ""))
	var six []uuid.UUID
	for i := 0; i < 5; i++ {
		six = append(six, push("Top", "Ron Spencer"))
	}
	six = append(six, push("Top Guay", "Rebecca Guay"))

	effectstest.CastCatalogSpell(t, g, "Aesthetic Consultation", "Instant", s835Aesthetic, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerWord(t, g, me.ID, "Rebecca Guay")

	zoneOf := func(id uuid.UUID) string {
		for _, c := range me.Hand.Cards {
			if c.InstanceID == id {
				return "hand"
			}
		}
		for _, c := range me.Library.Cards {
			if c.InstanceID == id {
				return "library"
			}
		}
		for _, c := range g.Exile.Cards {
			if c.InstanceID == id {
				return "exile"
			}
		}
		return "elsewhere"
	}
	for _, id := range append(six, skipped...) {
		if z := zoneOf(id); z != "exile" {
			t.Errorf("an exiled or revealed card is in %s", z)
		}
	}
	if z := zoneOf(found[0]); z != "hand" {
		t.Errorf("the find is in %s, want hand", z)
	}
	if z := zoneOf(under[0]); z != "library" {
		t.Errorf("the card under the find is in %s, want library", z)
	}
}
