package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam_subset_picks_test.go — the S82 "subset picks" group (#5458):
// Krovikan Sorcerer's "draw two cards, then discard one of them" (a pick
// over the drawn cards only, CR 608.2c) and Orcish Librarian's "exile four
// of them at random, then put the rest on top of your library in any order".

const (
	subsetSorcererOracle  = "00e6808c-1f9e-4b6a-807c-83f433b81a41"
	subsetLibrarianOracle = "3a05904d-5439-446d-a2a1-1475c9c7371d"
)

func TestS82SeamSubsetCardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		subsetSorcererOracle:  "Krovikan Sorcerer",
		subsetLibrarianOracle: "Orcish Librarian",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %v, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func subsetHandCard(p *game.Player, name, manaCost string) uuid.UUID {
	id := uuid.New()
	p.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: "Sorcery", ManaCost: manaCost, Owner: p.ID, Controller: p.ID})
	return id
}

func subsetSorcerer(t *testing.T) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.AwbPadLibrary(me)
	id := effectstest.B12Push(g, me.ID, "Krovikan Sorcerer", "Creature — Human Wizard Sorcerer", subsetSorcererOracle, 1, 1)
	return g, me, id
}

func TestS82SeamSubsetKrovikanSorcererNonblackDiscardDrawsOne(t *testing.T) {
	g, me, sorc := subsetSorcerer(t)
	red := subsetHandCard(me, "Shock", "{R}")
	before := me.Hand.Size()
	if err := g.ActivateCatalogAbility(me.ID, sorc, 0, game.ActivateAbilityParams{DiscardIDs: []uuid.UUID{red}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Graveyard.Contains(red) {
		t.Error("the nonblack card was not discarded")
	}
	if got := me.Hand.Size(); got != before {
		t.Errorf("hand %d, want %d (one discarded, one drawn)", got, before)
	}
}

func TestS82SeamSubsetKrovikanSorcererCostsRefuseTheWrongColour(t *testing.T) {
	g, me, sorc := subsetSorcerer(t)
	black := subsetHandCard(me, "Duress", "{B}")
	red := subsetHandCard(me, "Shock", "{R}")
	if err := g.ActivateCatalogAbility(me.ID, sorc, 0, game.ActivateAbilityParams{Strict: true, DiscardIDs: []uuid.UUID{black}}); err == nil {
		t.Error("a black card paid \"Discard a nonblack card\"")
	}
	if err := g.ActivateCatalogAbility(me.ID, sorc, 1, game.ActivateAbilityParams{Strict: true, DiscardIDs: []uuid.UUID{red}}); err == nil {
		t.Error("a red card paid \"Discard a black card\"")
	}
	if !me.Hand.Contains(black) || !me.Hand.Contains(red) {
		t.Error("a refused activation discarded a card")
	}
}

func TestS82SeamSubsetKrovikanSorcererBlackDiscardDrawsTwoThenDiscardsOneOfThem(t *testing.T) {
	g, me, sorc := subsetSorcerer(t)
	black := subsetHandCard(me, "Duress", "{B}")
	old := subsetHandCard(me, "Old card", "{U}")
	before := me.Hand.Size()
	if err := g.ActivateCatalogAbility(me.ID, sorc, 1, game.ActivateAbilityParams{DiscardIDs: []uuid.UUID{black}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Graveyard.Contains(black) {
		t.Error("the black card was not discarded as the cost")
	}
	pick := effectstest.ChooseCardsChoiceFor(g, me.ID)
	if pick == nil || len(pick.ChooseCards) != 2 || pick.ChooseMin != 1 || pick.ChooseMax != 1 {
		t.Fatalf("pick = %+v, want one of the two drawn cards", pick)
	}
	for _, id := range pick.ChooseCards {
		if id == old {
			t.Fatal("a card already in hand was offered: \"one of them\" is one of the drawn cards")
		}
	}
	if err := g.ResolveChooseCards(pick.ID, me.ID, []uuid.UUID{old}); err == nil {
		t.Fatal("a card that was already in hand could be discarded")
	}
	chosen := pick.ChooseCards[0]
	effectstest.AnswerChooseCards(t, g, me.ID, chosen)
	if !me.Graveyard.Contains(chosen) {
		t.Error("the chosen drawn card is not in the graveyard")
	}
	if got := me.Hand.Size(); got != before {
		t.Errorf("hand %d, want %d (cost discard, two drawn, one discarded)", got, before)
	}
}

func subsetLibrarian(t *testing.T, libSize int) (*game.Game, *game.Player, uuid.UUID, []uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	me.Library.Cards = nil
	var top []uuid.UUID
	for i := 0; i < libSize; i++ {
		top = append(top, effectstest.B02TopOfLibrary(me, "Card", "Sorcery"))
	}
	// B02TopOfLibrary pushes onto the top: the last pushed is on top.
	for i, j := 0, len(top)-1; i < j; i, j = i+1, j-1 {
		top[i], top[j] = top[j], top[i]
	}
	lib := effectstest.B12Push(g, me.ID, "Orcish Librarian", "Creature — Orc", subsetLibrarianOracle, 1, 1)
	effectstest.FillPoolColored(me, "R", 1)
	return g, me, lib, top
}

func TestS82SeamSubsetOrcishLibrarianExilesFourAtRandomAndOrdersTheRest(t *testing.T) {
	g, me, lib, top := subsetLibrarian(t, 10)
	if err := g.ActivateCatalogAbility(me.ID, lib, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	exiled := 0
	for _, id := range top[:8] {
		if g.Exile.Contains(id) {
			exiled++
		}
	}
	if exiled != 4 {
		t.Fatalf("%d of the top eight exiled, want 4", exiled)
	}
	for _, id := range top[8:] {
		if g.Exile.Contains(id) {
			t.Error("a card below the top eight was exiled")
		}
	}
	c := effectstest.LookAtTopChoiceFor(g, me.ID)
	if c == nil || len(c.ScryCards) != 4 {
		t.Fatalf("look-at prompt %+v, want the four left over", c)
	}
	for _, id := range c.ScryCards {
		if g.Exile.Contains(id) {
			t.Error("an exiled card is in the order prompt")
		}
	}
	rev := []uuid.UUID{c.ScryCards[3], c.ScryCards[2], c.ScryCards[1], c.ScryCards[0]}
	if err := g.ResolveLookAtTop(c.ID, me.ID, rev); err != nil {
		t.Fatalf("ResolveLookAtTop: %v", err)
	}
	if got := me.Library.Size(); got != 6 {
		t.Errorf("library %d, want 6 (ten less four exiled)", got)
	}
	for i, id := range rev {
		if me.Library.Cards[me.Library.Size()-1-i].InstanceID != id {
			t.Fatalf("library top is not in the chosen order at %d", i)
		}
	}
}

func TestS82SeamSubsetOrcishLibrarianNeedsRed(t *testing.T) {
	g, me, lib, _ := subsetLibrarian(t, 10)
	me.ManaPool = game.ManaPool{}
	if err := g.ActivateCatalogAbility(me.ID, lib, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Error("activated without {R}")
	}
}

func TestS82SeamSubsetOrcishLibrarianWithAShortLibrary(t *testing.T) {
	g, me, lib, top := subsetLibrarian(t, 3)
	if err := g.ActivateCatalogAbility(me.ID, lib, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range top {
		if !g.Exile.Contains(id) {
			t.Error("with three cards, every one is exiled")
		}
	}
	if effectstest.LookAtTopChoiceFor(g, me.ID) != nil {
		t.Error("an order prompt over nothing")
	}
}
