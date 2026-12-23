package testso

import (
	"testing"

	"github.com/google/uuid"

	cardsco "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/cards/co"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// optional_subject_7487_test.go — #7487: a "you may" about the card the
// triggering event moved (Currency Converter's discarded card, the
// creature Nightmare Shepherd, Mimic Vat or Yedora saw die) shows that
// card, so two prompts at once can be told apart.

const (
	o7487NightmareShepherd = "b8ee0dfc-f588-43b6-ab96-f3a3c58a8a3d"
	o7487Brenard           = "1a2ab12a-5778-40df-a2ec-2733a7121cb4"
	o7487Myrkul            = "11329dd8-b10b-4659-b747-fbdbecf16308"
	o7487MimicVat          = "6ebdc9f3-6b23-4716-8011-48f00d7e30c8"
	o7487Yedora            = "1fa20b05-cc06-4fb7-ae76-677a29e2185a"
)

// twoPromptsNameTheirCards answers the trigger order, then checks that
// the two prompts name one card each, on the engine and on the wire,
// declining the first and accepting the second. It returns the two
// subjects in that order.
func twoPromptsNameTheirCards(t *testing.T, g *game.Game, me uuid.UUID, names map[uuid.UUID]string) (declined, accepted uuid.UUID) {
	t.Helper()
	effectstest.AnswerAnyTriggerOrderPrompt(t, g, me)
	first := effectstest.AwaitTriggerPrompt(t, g, me)
	s1 := first.Subject()
	if names[s1] == "" {
		t.Fatalf("the first prompt's subject = %s, want one of %v", s1, names)
	}
	if w := wireSubjectOf(g, first); w == nil || w.Name != names[s1] {
		t.Errorf("the first prompt's wire subject = %+v, want %s", w, names[s1])
	}
	if err := g.ResolveTriggerPrompt(first.ID, me, false); err != nil {
		t.Fatalf("decline the first: %v", err)
	}
	second := effectstest.AwaitTriggerPrompt(t, g, me)
	s2 := second.Subject()
	if names[s2] == "" || s2 == s1 {
		t.Fatalf("the second prompt's subject = %s, want the other card (first was %s)", s2, s1)
	}
	if w := wireSubjectOf(g, second); w == nil || w.Name != names[s2] {
		t.Errorf("the second prompt's wire subject = %+v, want %s", w, names[s2])
	}
	if err := g.ResolveTriggerPrompt(second.ID, me, true); err != nil {
		t.Fatalf("accept the second: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	return s1, s2
}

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
	kept, exiled := twoPromptsNameTheirCards(t, g, me.ID, names)
	if !g.Exile.Contains(exiled) || !me.Graveyard.Contains(kept) {
		t.Errorf("exiled %s and kept %s: want the accepted prompt's card exiled and the other kept",
			names[exiled], names[kept])
	}
}

// Nightmare Shepherd, Brenard and Myrkul share one "dies, you may exile
// it and copy it" helper.
func TestDiesExileAndCopyPromptsNameEachDeadCreature(t *testing.T) {
	for _, src := range []struct{ name, typeLine, oracle string }{
		{"Nightmare Shepherd", "Enchantment Creature — Demon", o7487NightmareShepherd},
		{"Brenard, Ginger Sculptor", "Legendary Creature — Human Artificer", o7487Brenard},
		{"Myrkul, Lord of Bones", "Legendary Creature — God", o7487Myrkul},
	} {
		t.Run(src.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			effectstest.AdvanceToMain(t, g)
			effectstest.B12Push(g, me.ID, src.name, src.typeLine, src.oracle, 4, 4)
			bear := effectstest.B12Creature(g, me.ID, "Grizzly Bears", "Creature — Bear", 2, 2)
			ogre := effectstest.B12Creature(g, me.ID, "Hill Giant", "Creature — Giant", 3, 3)
			names := map[uuid.UUID]string{bear: "Grizzly Bears", ogre: "Hill Giant"}
			g.WithWriteLock(func() { g.DestroyPermanentsForEffect([]uuid.UUID{bear, ogre}) })
			kept, exiled := twoPromptsNameTheirCards(t, g, me.ID, names)
			if effectstest.SocB7Zone(g, exiled) != game.ZoneExile || effectstest.SocB7Zone(g, kept) != game.ZoneGraveyard {
				t.Errorf("%s is in %q and %s in %q: want the accepted one exiled", names[exiled],
					effectstest.SocB7Zone(g, exiled), names[kept], effectstest.SocB7Zone(g, kept))
			}
		})
	}
}

// Mimic Vat and Yedora name the card that died too.
func TestMimicVatAndYedoraPromptsNameTheDeadCreature(t *testing.T) {
	for _, src := range []struct{ name, typeLine, oracle string }{
		{"Mimic Vat", "Artifact", o7487MimicVat},
		{"Yedora, Grave Gardener", "Legendary Creature — Treefolk Druid", o7487Yedora},
	} {
		t.Run(src.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			effectstest.AdvanceToMain(t, g)
			effectstest.PushCatalogPermanent(g, me.ID, src.name, src.typeLine, src.oracle, false)
			bear := effectstest.B12Creature(g, me.ID, "Grizzly Bears", "Creature — Bear", 2, 2)
			ogre := effectstest.B12Creature(g, me.ID, "Hill Giant", "Creature — Giant", 3, 3)
			names := map[uuid.UUID]string{bear: "Grizzly Bears", ogre: "Hill Giant"}
			g.WithWriteLock(func() { g.DestroyPermanentsForEffect([]uuid.UUID{bear, ogre}) })
			twoPromptsNameTheirCards(t, g, me.ID, names)
		})
	}
}
