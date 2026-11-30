package game

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"
)

// conspiracy_pregame_test.go — conspiracies that change the start of the
// game (ADR 0227's 2026-11-30 amendment, #5458).
//
//	315.5a Abilities of conspiracy cards may affect the start-of-game
//	       procedure.
//	103.5  Each player draws a number of cards equal to their starting hand
//	       size, which is normally seven. … To take a mulligan, a player
//	       shuffles the cards in their hand back into their library, draws a
//	       new hand of cards equal to their starting hand size, …

const (
	pregameHandFive  = "test-pregame-hand-five"
	pregameBackup    = "test-pregame-backup"
	pregameNumber    = "test-pregame-number"
	pregameNoPregame = "test-pregame-plain"
)

func pregameCatalog(t *testing.T) {
	t.Helper()
	withCatalogDefs(t, map[string]*CardDef{
		pregameHandFive:  {Pregame: &ConspiracyPregame{StartingHandSize: 5}},
		pregameBackup:    {Pregame: &ConspiracyPregame{ExtraHands: 1}},
		pregameNumber:    {Pregame: &ConspiracyPregame{ChooseNumber: []int{1, 2, 3}}},
		pregameNoPregame: {},
	})
}

func pregameConspiracy(name, key string) Card {
	c := sbCard(name, "Conspiracy")
	c.OracleID = key
	return c
}

// pregameGame starts a two-seat game in which seat 0 has `side` in its
// sideboard. No hand is kept.
func pregameGame(t *testing.T, side ...Card) *Game {
	t.Helper()
	g := NewGame()
	for i := range 2 {
		deck := buildTestDeck(fmt.Sprintf("Commander %d", i+1))
		if i == 0 {
			deck = append(deck, side...)
		}
		if _, err := g.AddPlayer(fmt.Sprintf("P%d", i+1), deck); err != nil {
			t.Fatalf("AddPlayer: %v", err)
		}
	}
	if err := g.Start(rand.New(rand.NewPCG(3, 4))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	return g
}

func openPick(g *Game, chooser uuid.UUID) *PendingChoice {
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == PendingChoiceOptionPick && c.Chooser == chooser {
			return c
		}
	}
	return nil
}

// CR 103.5: "your starting hand size is five" (Sovereign's Realm) is the
// opening hand, and a mulligan's new hand.
func TestConspiracyStartingHandSizeIsTheDealAndTheMulligan(t *testing.T) {
	pregameCatalog(t)
	g := pregameGame(t, pregameConspiracy("Realm", pregameHandFive))
	me, opp := g.Seats[0], g.Seats[1]
	if got := me.Hand.Size(); got != 5 {
		t.Fatalf("opening hand has %d cards, want 5", got)
	}
	if got := opp.Hand.Size(); got != OpeningHandSize {
		t.Errorf("the other seat's hand has %d cards, want %d", got, OpeningHandSize)
	}
	// Decisions go in turn order (CR 103.5): the seat before me keeps.
	for g.MulliganDeciderLocked() != me.Seat {
		if err := g.KeepHand(g.Seats[g.MulliganDeciderLocked()].ID); err != nil {
			t.Fatalf("KeepHand: %v", err)
		}
	}
	if err := g.Mulligan(me.ID, 0); err != nil {
		t.Fatalf("Mulligan: %v", err)
	}
	if got := me.Hand.Size(); got != 5 {
		t.Errorf("a mulligan drew %d cards, want the starting hand size 5", got)
	}
}

// A conspiracy without the rule (and a face-down one, CR 315.5b) changes no
// hand.
func TestAPlainConspiracyKeepsTheHandOfSeven(t *testing.T) {
	pregameCatalog(t)
	g := pregameGame(t, pregameConspiracy("Plain", pregameNoPregame))
	if got := g.Seats[0].Hand.Size(); got != OpeningHandSize {
		t.Errorf("opening hand has %d cards, want %d", got, OpeningHandSize)
	}
}

// Emissary's Ploy: "Before drawing your opening hand, choose 1, 2, or 3."
// The deal waits for the answer; the answer is the conspiracy's number.
func TestAPreDealNumberHoldsTheDealAndIsStored(t *testing.T) {
	pregameCatalog(t)
	g := pregameGame(t, pregameConspiracy("Ploy", pregameNumber))
	me := g.Seats[0]
	pick := openPick(g, me.ID)
	if pick == nil {
		t.Fatal("no number prompt before the deal")
	}
	if me.Hand.Size() != 0 || g.PendingDealSeat == nil {
		t.Fatalf("a hand was dealt (%d cards) before the number was chosen", me.Hand.Size())
	}
	if err := g.KeepHand(me.ID); !errors.Is(err, ErrDealPending) {
		t.Errorf("KeepHand while the deal waits: %v, want ErrDealPending", err)
	}
	if len(pick.PickOptions) != 3 || pick.PickOptions[1].Label != "2" {
		t.Fatalf("options %+v, want 1, 2, 3", pick.PickOptions)
	}
	if err := g.ResolveOptionPick(pick.ID, me.ID, 1); err != nil {
		t.Fatalf("ResolveOptionPick: %v", err)
	}
	if me.Hand.Size() != OpeningHandSize {
		t.Errorf("hand has %d cards after the number, want %d", me.Hand.Size(), OpeningHandSize)
	}
	cs := g.ConspiraciesOf(me.ID)
	if len(cs) != 1 || cs[0].ChosenNumber != 2 {
		t.Errorf("chosen number %+v, want 2", cs)
	}
}

// The open number prompt is a restore point: it is keyed, and the deal goes
// on from the restored table.
func TestAPreDealNumberSurvivesARestore(t *testing.T) {
	pregameCatalog(t)
	g := pregameGame(t, pregameConspiracy("Ploy", pregameNumber))
	restored := strictRestoreMidPrompt(t, g)
	me := restored.Seats[0]
	pick := openPick(restored, me.ID)
	if pick == nil {
		t.Fatal("the restored table lost the number prompt")
	}
	if err := restored.ResolveOptionPick(pick.ID, me.ID, 2); err != nil {
		t.Fatalf("ResolveOptionPick: %v", err)
	}
	if me.Hand.Size() != OpeningHandSize || restored.ConspiraciesOf(me.ID)[0].ChosenNumber != 3 {
		t.Errorf("restored deal: hand %d, number %d", me.Hand.Size(), restored.ConspiraciesOf(me.ID)[0].ChosenNumber)
	}
}

// Backup Plan: "Draw an additional hand of seven cards as the game begins.
// Before taking mulligans, shuffle all but one of your hands into your
// library."
func TestBackupPlanDealsTwoHandsAndKeepsTheOneChosen(t *testing.T) {
	pregameCatalog(t)
	g := pregameGame(t, pregameConspiracy("Backup", pregameBackup))
	me := g.Seats[0]
	pick := openPick(g, me.ID)
	if pick == nil {
		t.Fatal("no keep-one-hand prompt")
	}
	if me.Hand.Size() != 2*OpeningHandSize {
		t.Fatalf("hand has %d cards, want two hands of seven", me.Hand.Size())
	}
	if len(pick.PickOptions) != 2 || len(pick.PickOptions[0].Cards) != 7 || len(pick.PickOptions[1].Cards) != 7 {
		t.Fatalf("options %+v, want two hands of seven", pick.PickOptions)
	}
	librarySize := me.Library.Size()
	// "Before taking mulligans": neither a keep nor a mulligan yet.
	if err := g.KeepHand(g.Seats[g.MulliganDeciderLocked()].ID); !errors.Is(err, ErrDealPending) {
		t.Errorf("KeepHand before the hand is chosen: %v, want ErrDealPending", err)
	}
	second := append([]uuid.UUID(nil), pick.PickOptions[1].Cards...)
	first := append([]uuid.UUID(nil), pick.PickOptions[0].Cards...)
	if err := g.ResolveOptionPick(pick.ID, me.ID, 1); err != nil {
		t.Fatalf("ResolveOptionPick: %v", err)
	}
	if me.Hand.Size() != OpeningHandSize {
		t.Fatalf("hand has %d cards after keeping one, want 7", me.Hand.Size())
	}
	for _, id := range second {
		if !me.Hand.Contains(id) {
			t.Error("a card of the kept hand left the hand")
		}
	}
	for _, id := range first {
		if !me.Library.Contains(id) {
			t.Error("a card of the other hand is not in the library")
		}
	}
	if me.Library.Size() != librarySize+OpeningHandSize {
		t.Errorf("library %d, want %d", me.Library.Size(), librarySize+OpeningHandSize)
	}
	if err := g.KeepHand(g.Seats[g.MulliganDeciderLocked()].ID); err != nil {
		t.Errorf("KeepHand after the hand is chosen: %v", err)
	}
}

// A Backup Plan owner who leaves before choosing keeps the first hand.
func TestADroppedBackupPlanKeepsTheFirstHand(t *testing.T) {
	pregameCatalog(t)
	g := pregameGame(t, pregameConspiracy("Backup", pregameBackup))
	me := g.Seats[0]
	pick := openPick(g, me.ID)
	if pick == nil {
		t.Fatal("no keep-one-hand prompt")
	}
	first := append([]uuid.UUID(nil), pick.PickOptions[0].Cards...)
	g.WithWriteLock(func() {
		for i, c := range g.PendingChoices {
			if c == pick {
				g.dropChoiceLocked(i)
				break
			}
		}
	})
	for _, id := range first {
		if !me.Hand.Contains(id) {
			t.Fatal("the first hand did not stay")
		}
	}
	if me.Hand.Size() != OpeningHandSize {
		t.Errorf("hand %d, want 7", me.Hand.Size())
	}
}

// Worldknit's condition, recorded as the deal begins: only conspiracies in
// the sideboard is a card pool that started in the library and the command
// zone; any other sideboard card is not.
func TestTheCardPoolAtStartIsRecordedAndSurvivesASnapshot(t *testing.T) {
	pregameCatalog(t)
	g := pregameGame(t, pregameConspiracy("Plain", pregameNoPregame))
	if !g.CardPoolStartedInLibraryOrCommandZoneForEffect(g.Seats[0].ID) {
		t.Error("a deck whose only sideboard card is a conspiracy counted as a pool outside")
	}
	g2 := pregameGame(t, pregameConspiracy("Plain", pregameNoPregame), sbCard("Wished Bolt", "Instant"))
	if g2.CardPoolStartedInLibraryOrCommandZoneForEffect(g2.Seats[0].ID) {
		t.Fatal("a sideboard instant counted as starting in the library")
	}
	restored := strictRestoreMidPrompt(t, g2)
	if restored.CardPoolStartedInLibraryOrCommandZoneForEffect(restored.Seats[0].ID) {
		t.Error("the restore lost the card pool fact")
	}
	if c := g2.Clone(); c.CardPoolStartedInLibraryOrCommandZoneForEffect(c.Seats[0].ID) {
		t.Error("Clone lost the card pool fact")
	}
}

// Sovereign's Realm's right: basic land cards from the sideboard, any
// number this turn, each a land drop (CR 305.2); a nonbasic land is not
// covered.
func TestOutsideBasicLandPlaysCoverBasicsOnly(t *testing.T) {
	basic := sbCard("Forest", "Basic Land — Forest")
	other := sbCard("Wastes Two", "Basic Land")
	nonbasic := sbCard("Fancy Land", "Land")
	g := outsideGameInMain(t, basic, other, nonbasic)
	me := g.Seats[0]
	byName := map[string]uuid.UUID{}
	for _, c := range me.SideboardCards() {
		byName[c.Name] = c.InstanceID
	}
	var ok bool
	g.WithWriteLock(func() { ok = g.GrantOutsideBasicLandPlaysForEffect(me.ID, uuid.New(), "Realm") })
	if !ok {
		t.Fatal("the right was not stored")
	}
	if err := castFromOutsideStrict(g, me, byName["Fancy Land"]); err == nil {
		t.Error("a nonbasic land was played under a basic-lands right")
	}
	if err := castFromOutsideStrict(g, me, byName["Forest"]); err != nil {
		t.Fatalf("play the basic land: %v", err)
	}
	if !g.Battlefield.Contains(byName["Forest"]) {
		t.Fatal("the basic land is not on the battlefield")
	}
	// CR 305.2: one land drop a turn, so a second basic waits.
	if err := castFromOutsideStrict(g, me, byName["Wastes Two"]); err == nil {
		t.Error("a second land was played with the turn's land drop spent")
	}
	g.WithWriteLock(func() { g.LandsPlayedThisTurn[me.ID] = 0 })
	if err := castFromOutsideStrict(g, me, byName["Wastes Two"]); err != nil {
		t.Errorf("the right covered one basic only: %v", err)
	}
}
