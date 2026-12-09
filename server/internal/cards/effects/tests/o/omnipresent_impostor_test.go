package testso

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// omnipresent_impostor_test.go — S82 GAP11 batch k013 (seam S11-14):
// Omnipresent Impostor "has all card names" (CR 201.2a) on the
// battlefield, and may be found by any search of its owner's library.

const impostorOracle = "fef7369d-ebd6-4616-8a37-1f57b12bf2c8"

// withCardNames wires a card database that knows three card names, so a
// token's own name ("Soldier") is not one.
func withCardNames(t *testing.T) {
	t.Helper()
	prev := game.CardNameInReference
	t.Cleanup(func() { game.CardNameInReference = prev })
	game.CardNameInReference = func(name string) bool {
		return slices.Contains([]string{"Grizzly Bears", "Relentless Rats", "Omnipresent Impostor", "Forest"}, name)
	}
}

func impostorCard(owner uuid.UUID) game.Card {
	return game.Card{
		InstanceID: uuid.New(), Name: "Omnipresent Impostor", TypeLine: "Basic Creature — Shapeshifter",
		OracleID: impostorOracle, ManaCost: "{2}", Power: 2, Toughness: 1, Owner: owner, Controller: owner,
	}
}

func battlefieldCard(t *testing.T, g *game.Game, id uuid.UUID) game.Card {
	t.Helper()
	var c game.Card
	var ok bool
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		c, ok = g.LookupCardForEffect(id)
		ok = ok && slices.ContainsFunc(g.Battlefield.Cards, func(b game.Card) bool { return b.InstanceID == id })
	})
	if !ok {
		t.Fatalf("card %s not on the battlefield", id)
	}
	return c
}

func TestOmnipresentImpostorHasAllCardNamesOnTheBattlefield(t *testing.T) {
	withCardNames(t)
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, them := g.Seats[0], g.Seats[1]

	var imp, bears, soldier uuid.UUID
	imp = effectstest.PushBattlefieldCardWithTimestamp(g, impostorCard(me.ID))
	bears = effectstest.B21Push(g, them.ID, "Grizzly Bears", "Creature — Bear", "", 2, 2)
	soldier = effectstest.B21Push(g, me.ID, "Soldier", "Token Creature — Soldier", "", 1, 1)

	i, b, s := battlefieldCard(t, g, imp), battlefieldCard(t, g, bears), battlefieldCard(t, g, soldier)
	if !game.HasAllCardNames(i) {
		t.Fatal("Omnipresent Impostor on the battlefield does not have all card names")
	}
	for _, name := range []string{"Omnipresent Impostor", "Grizzly Bears", "Relentless Rats"} {
		if !game.PermanentHasName(i, name) || !game.CardNameMatches(i, name) || !game.HasName(i, name) {
			t.Errorf("Omnipresent Impostor does not have the card name %q", name)
		}
	}
	if game.PermanentHasName(i, "Soldier") {
		t.Error("Omnipresent Impostor has the name Soldier, which is no card's name")
	}
	if !game.NamesShared(i, b) || !game.NamesShared(b, i) {
		t.Error("Omnipresent Impostor and Grizzly Bears do not share a name (CR 201.2a)")
	}
	if game.NamesShared(i, s) {
		t.Error("Omnipresent Impostor shares a name with a Soldier token, whose name is no card's")
	}
	if game.NamesAllDiffer([]game.Card{i, b}) {
		t.Error("Omnipresent Impostor and Grizzly Bears read as having different names (CR 201.2b)")
	}
	if n := game.DifferentNameCount([]game.Card{i, b, s}); n != 2 {
		t.Errorf("different names among Impostor, Grizzly Bears and a Soldier token = %d, want 2", n)
	}
}

func TestOmnipresentImpostorHasOnlyItsNameOffTheBattlefield(t *testing.T) {
	withCardNames(t)
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	c := impostorCard(me.ID)
	var inHand game.Card
	g.WithWriteLock(func() {
		me.Hand.PushTop(c)
		inHand = me.Hand.Cards[len(me.Hand.Cards)-1]
	})
	if game.HasAllCardNames(inHand) || game.CardNameMatches(inHand, "Grizzly Bears") {
		t.Error("Omnipresent Impostor in a hand has all card names; its static works on the battlefield only (CR 113.6)")
	}
	if !game.CardNameMatches(inHand, "Omnipresent Impostor") {
		t.Error("Omnipresent Impostor in a hand lost its own name")
	}
}

func TestOmnipresentImpostorLosesItsNamesToANameSet(t *testing.T) {
	withCardNames(t)
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[0]
	imp := effectstest.PushBattlefieldCardWithTimestamp(g, impostorCard(me.ID))
	i := battlefieldCard(t, g, imp)
	g.WithWriteLock(func() {
		g.RegisterScopedEffectForEffect(imp, []game.AffectedObject{game.PinObject(imp, i.EnteredBattlefieldAt)},
			[]game.Mod{game.SetNameMod("Wastes")}, game.IndefiniteDuration(), "named Wastes")
	})
	i = battlefieldCard(t, g, imp)
	if game.HasAllCardNames(i) || game.PermanentHasName(i, "Grizzly Bears") {
		t.Error("a later name SET left Omnipresent Impostor with all card names (CR 612.8)")
	}
	if !game.PermanentHasName(i, "Wastes") {
		t.Error("the name set did not apply")
	}
}

func TestOmnipresentImpostorDiesUnderEveryCardName(t *testing.T) {
	withCardNames(t)
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[0]
	imp := effectstest.PushBattlefieldCardWithTimestamp(g, impostorCard(me.ID))
	battlefieldCard(t, g, imp)
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(imp); err != nil {
			t.Fatalf("destroy: %v", err)
		}
	})
	g.WithWriteLock(func() {
		if n := g.DiedNamedThisTurn("Grizzly Bears"); n != 1 {
			t.Errorf("creatures named Grizzly Bears that died this turn = %d, want 1 (the Impostor)", n)
		}
		if n := g.DiedNotNamedThisTurn("Grizzly Bears"); n != 0 {
			t.Errorf("creatures not named Grizzly Bears that died this turn = %d, want 0", n)
		}
		if n := g.DiedNamedThisTurn("Soldier"); n != 0 {
			t.Errorf("creatures named Soldier that died = %d, want 0", n)
		}
	})
}

// TestOmnipresentImpostorIsFoundByAnySearchOfYourLibrary: a search for a
// land card offers the Impostor beside the Forest; a search of an
// opponent's library does not offer theirs, and a card without the clause
// is not offered.
func TestOmnipresentImpostorIsFoundByAnySearchOfYourLibrary(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, them := g.Seats[0], g.Seats[1]
	var imp, theirs uuid.UUID
	g.WithWriteLock(func() {
		effectstest.PushLibraryCardForTest(me, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest", OracleID: "b34bb2dc-c1af-4d77-b0b3-a0fb342a5fc6"})
		effectstest.PushLibraryCardForTest(me, game.Card{Name: "Grizzly Bears", TypeLine: "Creature — Bear", OracleID: "14c8cca0-4ec1-4a2e-a2c3-3c2d1bea2e8f"})
		imp = effectstest.PushLibraryCardForTest(me, impostorCard(me.ID))
		theirs = effectstest.PushLibraryCardForTest(them, impostorCard(them.ID))
	})
	g.WithWriteLock(func() {
		if err := g.SearchLibraryThenForEffect(game.SearchLibrarySpec{
			Player: me.ID, Pred: func(c game.Card) bool { return c.IsLand() }, Dest: game.ZoneHand, Limit: 2, Shuffle: true,
		}); err != nil {
			t.Fatalf("search: %v", err)
		}
	})
	choice := effectstest.SearchChoiceFor(g, me.ID)
	if choice == nil {
		t.Fatal("no search prompt")
	}
	if !slices.Contains(choice.SearchCards, imp) {
		t.Error("a search of your library for land cards does not offer Omnipresent Impostor")
	}
	if effectstest.SearchOptionNamed(g, choice, "Forest") == uuid.Nil {
		t.Error("the Forest is not offered")
	}
	if effectstest.SearchOptionNamed(g, choice, "Grizzly Bears") != uuid.Nil {
		t.Error("Grizzly Bears, a nonland card without the clause, is offered")
	}
	effectstest.AnswerSearchNamed(t, g, me.ID, "Forest", "Omnipresent Impostor")
	g.WithWriteLock(func() {
		if !slices.ContainsFunc(me.Hand.Cards, func(c game.Card) bool { return c.InstanceID == imp }) {
			t.Error("the Impostor was not found into the hand beside the land")
		}
	})

	// An opponent's library: "your library" is the searcher's own.
	g.WithWriteLock(func() {
		if err := g.SearchLibraryThenForEffect(game.SearchLibrarySpec{
			Player: me.ID, LibraryOwner: them.ID, Pred: func(c game.Card) bool { return c.IsLand() }, Dest: game.ZoneExile, Limit: 1,
		}); err != nil {
			t.Fatalf("search: %v", err)
		}
	})
	if c := effectstest.SearchChoiceFor(g, me.ID); c != nil && slices.Contains(c.SearchCards, theirs) {
		t.Error("a search of an opponent's library offers their Omnipresent Impostor")
	}
}
