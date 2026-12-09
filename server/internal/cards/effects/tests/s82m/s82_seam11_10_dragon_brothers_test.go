package testss82m

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	cardsth "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/cards/th"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam11_10_dragon_brothers_test.go — The Battle of Dragon Brothers //
// Fate Reforged (S82 GAP11 seam S11-10, #6479): a modal choice the card
// remembers across its battle's defeat and transformed cast.

const s1110DragonBrothersOracle = "8d75c41f-8318-4944-ac20-b12904c7883f"

func TestS1110DragonBrothersBothFacesAreRegisteredFull(t *testing.T) {
	effectstest.StdRegisteredFull(t, s1110DragonBrothersOracle, "The Battle of Dragon Brothers")
	effectstest.StdRegisteredFull(t, s1110DragonBrothersOracle+"#1", "Fate Reforged")
	rows := game.CatalogTriggers(s1110DragonBrothersOracle)
	if len(rows) == 0 || !rows[0].Purpose.DeclaresSweep() {
		t.Error("the enters trigger does not declare its sweep")
	}
}

// s1110DragonBrothersEnter casts the Siege from the active seat's hand, names
// the next seat its protector and answers the enters trigger with `mode`
// (0 Bolas, 1 Ugin).
func s1110DragonBrothersEnter(t *testing.T, g *game.Game, mode int) (siege uuid.UUID, owner, protector *game.Player) {
	t.Helper()
	seat := g.Turn.ActiveSeat
	owner = g.Seats[seat]
	protector = g.Seats[(seat+1)%len(g.Seats)]
	row := effectstest.SiegeRow(s1110DragonBrothersOracle, "The Battle of Dragon Brothers", "Fate Reforged",
		"{7}", "6", "Enchantment — Saga", "", "")
	siege = effectstest.ImportToHand(row, owner)
	effectstest.ToMainPhaseSameTurn(t, g)
	effectstest.FloatForTest(g, owner, "CCCCCCC")
	if err := g.CastSpell(owner.ID, siege, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast the Siege: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerProtectorPrompt(t, g, owner.ID, protector.ID)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.ModePickChoiceFor(g, owner.ID)
	if c == nil {
		t.Fatal("the enters trigger did not ask Bolas or Ugin")
	}
	if err := g.ResolveModePick(c.ID, owner.ID, []int{mode}); err != nil {
		t.Fatalf("ResolveModePick(%d): %v", mode, err)
	}
	return siege, owner, protector
}

func s1110Remembered(g *game.Game, id uuid.UUID) string {
	out := ""
	g.ReadSnapshot(func() {
		c, ok := g.LookupCardForEffect(id)
		if ok {
			out = c.RememberedChoice
		}
	})
	return out
}

// Bolas: every creature is destroyed, and the choice is remembered as the
// trigger is put on the stack, before it resolves (CR 700.2b).
func TestS1110DragonBrothersBolasDestroysAllCreaturesAndIsRemembered(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	mine := effectstest.PushCreatureToBattlefieldForTest(g, g.Seats[g.Turn.ActiveSeat].ID, "My Bear")
	theirs := effectstest.PushCreatureToBattlefieldForTest(g, g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)].ID, "Their Bear")
	siege, _, _ := s1110DragonBrothersEnter(t, g, 0)
	if got := s1110Remembered(g, siege); got != "Bolas" {
		t.Errorf("remembered %q before the trigger resolved, want Bolas", got)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effects.OnBattlefield(g, mine) || effects.OnBattlefield(g, theirs) {
		t.Error("a creature survived Bolas")
	}
	if !effects.OnBattlefield(g, siege) {
		t.Error("the battle itself was destroyed")
	}
}

// Ugin: the top three cards of the library are manifested.
func TestS1110DragonBrothersUginManifestsTheTopThree(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	bear := effectstest.PushCreatureToBattlefieldForTest(g, g.Seats[g.Turn.ActiveSeat].ID, "My Bear")
	siege, owner, _ := s1110DragonBrothersEnter(t, g, 1)
	before := s1110FaceDownOf(g, owner.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if got := s1110FaceDownOf(g, owner.ID) - before; got != 3 {
		t.Errorf("%d cards manifested, want 3", got)
	}
	if !effects.OnBattlefield(g, bear) {
		t.Error("Ugin destroyed a creature")
	}
	if got := s1110Remembered(g, siege); got != "Ugin" {
		t.Errorf("remembered %q, want Ugin", got)
	}
}

// s1110FateReforged defeats the battle, casts Fate Reforged from exile and
// lets chapter I resolve.
func s1110FateReforged(t *testing.T, g *game.Game, siege uuid.UUID, owner *game.Player) {
	t.Helper()
	g.WithWriteLock(func() {
		if err := g.DealDamageToCreatureForEffect(uuid.Nil, siege, 6); err != nil {
			t.Fatalf("damage the battle: %v", err)
		}
	})
	var offer *game.PendingChoice
	for i := 0; i < 8 && offer == nil; i++ {
		if offer = effectstest.ResolutionCastOfferFor(g, owner.ID); offer == nil {
			if _, err := g.AdvanceStep(); err != nil {
				t.Fatalf("AdvanceStep: %v", err)
			}
			effectstest.PassPriorityAroundTable(t, g)
		}
	}
	if offer == nil {
		t.Fatal("the defeated Siege offered no cast of Fate Reforged")
	}
	if !effectstest.InExile(g, siege) {
		t.Fatal("the defeated Siege was not exiled")
	}
	if err := effectstest.CastThroughResolutionCast(t, g, owner.ID, siege, game.CastSpellParams{FromZone: "exile", Strict: true}); err != nil {
		t.Fatalf("cast Fate Reforged: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	landed := effectstest.BattlefieldCardFor(g, siege)
	if landed == nil || landed.Name != "Fate Reforged" {
		t.Fatalf("Fate Reforged did not land: %+v", landed)
	}
	effectstest.PassPriorityAroundTable(t, g)
}

// Chapter I (Bolas): each opponent discards their hand and you draw seven,
// and the Ugin chapter does not trigger.
func TestS1110FateReforgedRemembersBolas(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	siege, owner, protector := s1110DragonBrothersEnter(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.SeedLibraryTop(protector, "Their Card", "Sorcery", "{1}")
	effectstest.DrawN(g, protector, 1)
	if protector.Hand.Size() == 0 {
		t.Fatal("setup: the opponent has no hand")
	}
	for i := 0; i < 8; i++ {
		effectstest.SeedLibraryTop(owner, "Library Card", "Sorcery", "{1}")
	}
	handBefore := owner.Hand.Size()
	s1110FateReforged(t, g, siege, owner)
	for _, p := range g.Seats {
		if p.ID != owner.ID && p.Hand.Size() != 0 {
			t.Errorf("an opponent kept %d cards", p.Hand.Size())
		}
	}
	if got := owner.Hand.Size() - handBefore; got != 7 {
		t.Errorf("drew %d, want 7", got)
	}
	if n := s1110FaceDownOf(g, owner.ID); n != 0 {
		t.Errorf("%d cards manifested under Bolas", n)
	}
}

// Chapter I (Ugin): the hand is manifested, then seven cards are drawn, and
// the opponents keep their hands.
func TestS1110FateReforgedRemembersUgin(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	siege, owner, protector := s1110DragonBrothersEnter(t, g, 1)
	effectstest.PassPriorityAroundTable(t, g)
	faceDownBefore := s1110FaceDownOf(g, owner.ID)
	effectstest.SeedLibraryTop(protector, "Their Card", "Sorcery", "{1}")
	effectstest.DrawN(g, protector, 1)
	for i := 0; i < 8; i++ {
		effectstest.SeedLibraryTop(owner, "Library Card", "Sorcery", "{1}")
	}
	owner.Hand.PushTop(game.Card{InstanceID: uuid.New(), Name: "Held One", TypeLine: "Sorcery", Owner: owner.ID, Controller: owner.ID})
	owner.Hand.PushTop(game.Card{InstanceID: uuid.New(), Name: "Held Two", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Owner: owner.ID, Controller: owner.ID})
	inHand := owner.Hand.Size()
	theirHand := protector.Hand.Size()
	s1110FateReforged(t, g, siege, owner)
	if got := s1110FaceDownOf(g, owner.ID) - faceDownBefore; got != inHand {
		t.Errorf("%d cards manifested, want the whole hand of %d", got, inHand)
	}
	if owner.Hand.Size() != 7 {
		t.Errorf("hand %d, want the seven drawn", owner.Hand.Size())
	}
	if protector.Hand.Size() != theirHand {
		t.Error("an opponent discarded under Ugin")
	}
}

// A choice made after the first one replaces it, and a card that remembers
// nothing has no chapter I.
func TestS1110FateReforgedWithNoChoiceHasNoChapterOne(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	siege, owner, _ := s1110DragonBrothersEnter(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == siege {
				g.Battlefield.Cards[i].RememberedChoice = ""
			}
		}
	})
	for i := 0; i < 8; i++ {
		effectstest.SeedLibraryTop(owner, "Library Card", "Sorcery", "{1}")
	}
	handBefore := owner.Hand.Size()
	s1110FateReforged(t, g, siege, owner)
	if owner.Hand.Size() != handBefore {
		t.Errorf("a chapter I resolved with no choice remembered (hand %d → %d)", handBefore, owner.Hand.Size())
	}
}

// Chapter II offers the five Elder Dragons of Legends and makes a token copy
// of the one named; chapter III exiles the Saga and returns it as the battle,
// which asks for a new protector and a new choice.
func TestS1110FateReforgedChaptersTwoAndThree(t *testing.T) {
	var pool []game.Card
	for i, name := range cardsth.DragonBrothersElderDragons {
		pool = append(pool, game.Card{OracleID: "elder-" + string(rune('a'+i)), Name: name,
			TypeLine: "Legendary Creature — Elder Dragon", ManaCost: "{4}{B}{R}", Power: 7, Toughness: 7})
	}
	s1110InstallPool(t, pool...)
	g := effectstest.NewCatalogGame(t)
	siege, owner, protector := s1110DragonBrothersEnter(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	for i := 0; i < 20; i++ {
		effectstest.SeedLibraryTop(owner, "Library Card", "Sorcery", "{1}")
	}
	s1110FateReforged(t, g, siege, owner)

	effectstest.AvacynNextChapter(t, g, owner)
	var prompt *game.PendingChoice
	for i := 0; i < 8 && prompt == nil; i++ {
		for _, c := range g.PendingChoices {
			if c != nil && c.Kind == game.PendingChoiceCardName && c.Chooser == owner.ID {
				prompt = c
			}
		}
		if prompt == nil {
			effectstest.PassPriorityAroundTable(t, g)
		}
	}
	if prompt == nil {
		t.Fatal("chapter II asked for no Elder Dragon")
	}
	if !slices.Equal(prompt.NameVocabulary, cardsth.DragonBrothersElderDragons) {
		t.Errorf("offered %v", prompt.NameVocabulary)
	}
	if err := g.ResolveCardNameChoice(prompt.ID, owner.ID, "Lightning Bolt"); err == nil {
		t.Error("the prompt took a card that is not a Legends Elder Dragon")
	}
	if err := g.ResolveCardNameChoice(prompt.ID, owner.ID, "Chromium"); err != nil {
		t.Fatalf("name Chromium: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	var tok *game.Card
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.IsToken() && c.Controller == owner.ID && c.Name == "Chromium" {
			tok = c
		}
	}
	if tok == nil || tok.Effective().Power != 7 {
		t.Fatalf("no 7/7 Chromium token: %+v", tok)
	}

	effectstest.AvacynNextChapter(t, g, owner)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.BattlefieldCardFor(g, siege) != nil {
		t.Fatal("Fate Reforged is still on the battlefield")
	}
	var back *game.Card
	for i := range g.Battlefield.Cards {
		if g.Battlefield.Cards[i].Name == "The Battle of Dragon Brothers" && g.Battlefield.Cards[i].Owner == owner.ID {
			back = &g.Battlefield.Cards[i]
		}
	}
	if back == nil || !back.HasCardType("Battle") {
		t.Fatalf("chapter III did not return the battle front face up: %+v", back)
	}
	returned := back.InstanceID
	effectstest.AnswerProtectorPrompt(t, g, owner.ID, protector.ID)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.ModePickChoiceFor(g, owner.ID)
	if c == nil {
		t.Fatal("the returned battle's enters trigger did not ask again")
	}
	if err := g.ResolveModePick(c.ID, owner.ID, []int{1}); err != nil {
		t.Fatalf("ResolveModePick: %v", err)
	}
	if got := s1110Remembered(g, returned); got != "Ugin" {
		t.Errorf("remembered %q after the new choice, want Ugin", got)
	}
}

func s1110FaceDownOf(g *game.Game, who uuid.UUID) int {
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.FaceDown && c.Controller == who {
			n++
		}
	}
	return n
}
