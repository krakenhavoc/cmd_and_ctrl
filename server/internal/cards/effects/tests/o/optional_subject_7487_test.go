package testso

import (
	"testing"

	"github.com/google/uuid"

	cardsco "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/cards/co"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// optional_subject_7487_test.go — #7487: a "you may … that card?" about
// the card the triggering event names shows that card, so two at once can
// be told apart (#4877's subject, trig26 audit seeds 7565100 and 7565201).

// TestCurrencyConverterPromptsNameEachDiscardedCard — a discard of two
// gives two prompts, each naming its own card on the engine and the wire,
// and "yes" on the second exiles the second.
func TestCurrencyConverterPromptsNameEachDiscardedCard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.SeedPermanentWithOracle(g, me.ID, "Currency Converter", "Artifact", cardsco.CurrencyConverterOracle)
	effectstest.EmptyHandToLibrary(g, me)
	names := map[uuid.UUID]string{
		effectstest.HandCardFull(me, "Big Wurm", "Creature — Wurm", "{5}{G}", "", nil): "Big Wurm",
		effectstest.HandCardFull(me, "Stashed Land", "Land", "", "", nil):              "Stashed Land",
	}
	g.WithWriteLock(func() { _ = g.DiscardRandomForEffect(me.ID, 2) })
	effectstest.AnswerAnyTriggerOrderPrompt(t, g, me.ID)

	first := effectstest.AwaitTriggerPrompt(t, g, me.ID)
	s1 := first.Subject()
	if names[s1] == "" {
		t.Fatalf("the first prompt's subject = %s, want one of the discarded cards", s1)
	}
	if w := wireSubjectOf(g, first); w == nil || w.Name != names[s1] {
		t.Errorf("the first prompt's wire subject = %+v, want %s", w, names[s1])
	}
	if err := g.ResolveTriggerPrompt(first.ID, me.ID, false); err != nil {
		t.Fatalf("decline the first: %v", err)
	}
	second := effectstest.AwaitTriggerPrompt(t, g, me.ID)
	s2 := second.Subject()
	if names[s2] == "" || s2 == s1 {
		t.Fatalf("the second prompt's subject = %s, want the other discarded card (first was %s)", s2, s1)
	}
	if err := g.ResolveTriggerPrompt(second.ID, me.ID, true); err != nil {
		t.Fatalf("accept the second: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Exile.Contains(s2) || g.Exile.Contains(s1) {
		t.Errorf("exiled first %v second %v, want only the second (%s)", g.Exile.Contains(s1), g.Exile.Contains(s2), names[s2])
	}
}

// TestNightmareShepherdPromptNamesTheCreatureThatDied — the shared "dies,
// you may exile it and copy it" helper shows the creature.
func TestNightmareShepherdPromptNamesTheCreatureThatDied(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.DcSeed(g, me.ID, "Nightmare Shepherd", "Creature — Nightmare", "b8ee0dfc-f588-43b6-ab96-f3a3c58a8a3d", 4, 4)
	bears := effectstest.DcSeed(g, me.ID, "Grizzly Bears", "Creature — Bear", "", 2, 2)
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(bears); err != nil {
			t.Fatalf("destroy: %v", err)
		}
	})
	prompt := effectstest.AwaitTriggerPrompt(t, g, me.ID)
	if s := prompt.Subject(); s != bears {
		t.Fatalf("subject = %s, want the Bears %s", s, bears)
	}
	if w := wireSubjectOf(g, prompt); w == nil || w.Name != "Grizzly Bears" {
		t.Errorf("wire subject = %+v, want the Bears", w)
	}
	_ = game.PendingChoiceTriggerPrompt
}
