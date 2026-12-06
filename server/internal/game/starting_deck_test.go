package game

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/google/uuid"
)

// S7-06 (#6479, starting_deck.go): provenance, "cards you own named X",
// and "you may start the game with this in your opening hand".

const riftOracle = "00000000-0000-4000-8000-0000000057a6"

// startingDeckTable seats two players with 20 fillers each; player 0's
// deck also holds `extra` (a card with IsSideboard or IsCompanion is
// seated outside the game). The catalog gives riftOracle
// StartInOpeningHand.
func startingDeckTable(t *testing.T, extra ...Card) (*Game, *Player, *Player) {
	t.Helper()
	prev := CatalogLookup
	CatalogLookup = func(key string) *CardDef {
		if key == riftOracle {
			return &CardDef{StartInOpeningHand: true}
		}
		return nil
	}
	t.Cleanup(func() { CatalogLookup = prev })
	g := NewGame()
	for i := range 2 {
		deck := make([]Card, 20)
		for j := range deck {
			deck[j] = NewCard(fmt.Sprintf("filler %d", j), uuid.Nil)
		}
		if i == 0 {
			deck = append(deck, extra...)
		}
		if _, err := g.AddPlayer(fmt.Sprintf("P%d", i), deck); err != nil {
			t.Fatal(err)
		}
	}
	if err := g.Start(rand.New(rand.NewPCG(1, 2))); err != nil {
		t.Fatal(err)
	}
	return g, g.Seats[0], g.Seats[1]
}

func riftCard() Card {
	return Card{InstanceID: uuid.New(), Name: "Rift", TypeLine: "Legendary Land", OracleID: riftOracle}
}

func openingHandPrompt(g *Game, p *Player) *PendingChoice {
	for _, c := range g.PendingChoices {
		if c != nil && c.Chooser == p.ID && c.PickThen == openingHandStartChosen.key {
			return c
		}
	}
	return nil
}

func fromStarting(g *Game, id, player uuid.UUID) bool {
	g.mu.RLock()
	defer g.mu.RUnlock()
	c, ok := g.findCardForTest(id)
	if !ok {
		return false
	}
	return g.FromStartingDeckOf(c, player)
}

// findCardForTest finds a card in any zone, the outside-the-game
// containers included.
func (g *Game) findCardForTest(id uuid.UUID) (Card, bool) {
	var out Card
	found := false
	g.eachIndexedZoneLocked(func(_ cardSlot, _ int, z *Zone) bool {
		for _, c := range z.Cards {
			if c.InstanceID == id {
				out, found = c, true
				return true
			}
		}
		return false
	})
	if found {
		return out, true
	}
	for _, p := range g.Seats {
		for _, z := range []*Zone{p.Sideboard, p.Companion} {
			if z == nil {
				continue
			}
			for _, c := range z.Cards {
				if c.InstanceID == id {
					return c, true
				}
			}
		}
	}
	return Card{}, false
}

// A deck card is from its owner's starting deck and from nobody else's; a
// sideboard card is not, before or after an effect brings it in; nor is a
// conjured card, a token, or a card minted from the card database.
func TestStartingDeckProvenance(t *testing.T) {
	side := Card{InstanceID: uuid.New(), Name: "Wish Target", TypeLine: "Instant", IsSideboard: true}
	g, me, opp := startingDeckTable(t, side)
	if !me.StartingDeckSet || !opp.StartingDeckSet {
		t.Fatal("the deal did not set the starting decks")
	}
	deckCard := me.Library.Cards[0].InstanceID
	if !fromStarting(g, deckCard, me.ID) {
		t.Fatal("a library card is not from its owner's starting deck")
	}
	if fromStarting(g, deckCard, opp.ID) {
		t.Fatal("a card is from another player's starting deck")
	}
	if fromStarting(g, side.InstanceID, me.ID) {
		t.Fatal("a sideboard card is from the starting deck")
	}
	g.mu.Lock()
	if err := g.BringFromOutsideForEffect(me.ID, side.InstanceID); err != nil {
		g.mu.Unlock()
		t.Fatal(err)
	}
	conj := g.mintConjuredLocked(Card{Name: "Bear Cub", TypeLine: "Creature — Bear"}, me.ID)
	me.Hand.PushTop(conj)
	minted := g.mintFromCollectionLocked(me.ID, Card{Name: "Lightning Bolt", TypeLine: "Instant"})
	tok := Card{InstanceID: uuid.New(), Name: "Soldier", TypeLine: "Token Creature — Soldier", Owner: me.ID, Controller: me.ID}
	g.Battlefield.PushTop(tok)
	g.mu.Unlock()
	if !me.Hand.Contains(side.InstanceID) || fromStarting(g, side.InstanceID, me.ID) {
		t.Fatal("a card brought in from outside the game reads as from the starting deck")
	}
	if fromStarting(g, conj.InstanceID, me.ID) {
		t.Fatal("a conjured card reads as from the starting deck")
	}
	if fromStarting(g, minted, me.ID) {
		t.Fatal("a card minted from the database reads as from the starting deck")
	}
	if fromStarting(g, tok.InstanceID, me.ID) {
		t.Fatal("a token reads as from the starting deck")
	}

	// The marks survive a snapshot.
	_, restored := roundTrip(t, g)
	rme := restored.Seats[0]
	if !rme.StartingDeckSet {
		t.Fatal("StartingDeckSet was not carried")
	}
	if fromStarting(restored, side.InstanceID, rme.ID) || fromStarting(restored, conj.InstanceID, rme.ID) {
		t.Fatal("provenance was not carried by the snapshot")
	}
	if !fromStarting(restored, deckCard, rme.ID) {
		t.Fatal("a deck card lost its provenance in the snapshot")
	}
}

// A commander is from its starting deck (CR 702.139b), and so is a card
// after a restart that was not before (CR 727.2).
func TestStartingDeckCommanderAndRestart(t *testing.T) {
	cmdr := Card{InstanceID: uuid.New(), Name: "Commander", TypeLine: "Legendary Creature — Elf", IsCommander: true}
	g, me, _ := startingDeckTable(t, cmdr)
	if !fromStarting(g, cmdr.InstanceID, me.ID) {
		t.Fatal("the commander is not from the starting deck")
	}
	c := Card{InstanceID: uuid.New(), Name: "Bear Cub", Owner: me.ID, NotFromStartingDeck: true, Conjured: true}
	out := restartCards(c)
	if len(out) != 1 || out[0].NotFromStartingDeck {
		t.Fatalf("restart kept the mark: %+v", out)
	}
	if np := restartedPlayer(me); np.StartingDeckSet || len(np.OpeningHandStarts) != 0 {
		t.Fatal("a restarted player keeps the old game's starting deck")
	}
}

// A game begun before the stamp reads the older marks.
func TestStartingDeckLegacyGame(t *testing.T) {
	g, me, _ := startingDeckTable(t)
	g.mu.Lock()
	me.StartingDeckSet = false
	plain := Card{Name: "Plain", Owner: me.ID}
	conj := Card{Name: "Conjured", Owner: me.ID, Conjured: true}
	side := Card{Name: "Side", Owner: me.ID, IsSideboard: true}
	comp := Card{Name: "Comp", Owner: me.ID, IsCompanion: true}
	got := []bool{g.FromStartingDeckOf(plain, me.ID), g.FromStartingDeckOf(conj, me.ID),
		g.FromStartingDeckOf(side, me.ID), g.FromStartingDeckOf(comp, me.ID)}
	g.mu.Unlock()
	if !slices.Equal(got, []bool{true, false, false, false}) {
		t.Fatalf("legacy provenance %v, want [true false false false]", got)
	}
}

// "Cards you own named X": every zone in the game, the owner's only, the
// split card by either half, a permanent by its current name, and never a
// token or a card outside the game.
func TestOwnedCardsNamed(t *testing.T) {
	side := Card{InstanceID: uuid.New(), Name: "Remnant", TypeLine: "Creature — Spirit", IsSideboard: true}
	g, me, opp := startingDeckTable(t, side)
	mk := func(owner uuid.UUID, name string) Card {
		return Card{InstanceID: uuid.New(), Name: name, TypeLine: "Creature — Spirit", Owner: owner, Controller: owner}
	}
	inLib, inHand, inGy, inExile, onBf := mk(me.ID, "Remnant"), mk(me.ID, "Remnant"), mk(me.ID, "Remnant"), mk(me.ID, "Remnant"), mk(me.ID, "Remnant")
	theirs := mk(opp.ID, "Remnant")
	tok := mk(me.ID, "Remnant")
	tok.TypeLine = "Token Creature — Spirit"
	split := splitFixture(me.ID,
		Face{Name: "Remnant", TypeLine: "Instant", ManaCost: "{W}"},
		Face{Name: "Other", TypeLine: "Instant", ManaCost: "{U}"})
	g.mu.Lock()
	me.Library.PushTop(inLib)
	me.Hand.PushTop(inHand)
	me.Graveyard.PushTop(inGy)
	g.Exile.PushTop(inExile)
	g.Battlefield.PushTop(onBf)
	g.Battlefield.PushTop(tok)
	opp.Graveyard.PushTop(theirs)
	me.Graveyard.PushTop(split)
	got := g.OwnedCardsNamedForEffect(me.ID, "Remnant")
	g.mu.Unlock()
	want := []uuid.UUID{inLib.InstanceID, inHand.InstanceID, inGy.InstanceID, inExile.InstanceID, onBf.InstanceID, split.InstanceID}
	for _, id := range want {
		if !slices.Contains(got, id) {
			t.Errorf("missing %v", id)
		}
	}
	for _, id := range []uuid.UUID{theirs.InstanceID, tok.InstanceID, side.InstanceID} {
		if slices.Contains(got, id) {
			t.Errorf("included %v", id)
		}
	}
	if len(got) != len(want) {
		t.Fatalf("got %d cards, want %d", len(got), len(want))
	}
}

// Rift: the deal waits for the owner; starting with it puts it in the hand
// and draws one fewer, so the hand is still seven.
func TestStartInOpeningHandChosen(t *testing.T) {
	rift := riftCard()
	g, me, opp := startingDeckTable(t, rift)
	c := openingHandPrompt(g, me)
	if c == nil || g.PendingDealSeat == nil || me.Hand.Size() != 0 {
		t.Fatalf("the deal did not wait for the question (prompt %v)", c)
	}
	if openingHandPrompt(g, opp) != nil {
		t.Fatal("a player without the card was asked")
	}
	if err := g.ResolveOptionPick(c.ID, me.ID, 0); err != nil {
		t.Fatal(err)
	}
	if g.PendingDealSeat != nil {
		t.Fatal("the deal did not go on")
	}
	if !me.Hand.Contains(rift.InstanceID) || me.Hand.Size() != OpeningHandSize {
		t.Fatalf("hand %d cards, Rift in it %v; want Rift and six more", me.Hand.Size(), me.Hand.Contains(rift.InstanceID))
	}
	if me.Library.Size() != 21-OpeningHandSize {
		t.Fatalf("library %d, want %d: one fewer card drawn", me.Library.Size(), 21-OpeningHandSize)
	}
	if len(me.OpeningHandStarts) != 0 {
		t.Fatal("the choice outlived the deal")
	}
	if opp.Hand.Size() != OpeningHandSize {
		t.Fatal("the other player's hand changed")
	}
}

// Declining deals seven from the library as usual, Rift among them only by
// chance; and the question is asked once a game.
func TestStartInOpeningHandDeclined(t *testing.T) {
	rift := riftCard()
	g, me, _ := startingDeckTable(t, rift)
	if err := g.ResolveOptionPick(openingHandPrompt(g, me).ID, me.ID, 1); err != nil {
		t.Fatal(err)
	}
	if g.PendingDealSeat != nil || me.Hand.Size() != OpeningHandSize || me.Library.Size() != 21-OpeningHandSize {
		t.Fatal("declining did not deal seven")
	}
	g.mu.Lock()
	again := g.stampStartingDecksLocked()
	g.mu.Unlock()
	if again || openingHandPrompt(g, me) != nil {
		t.Fatal("the question was asked twice in one game")
	}
}

// The deal waiting on the question is a restore point, and the answer
// after a restore still starts the card in the hand.
func TestStartInOpeningHandSurvivesSnapshot(t *testing.T) {
	rift := riftCard()
	g, _, _ := startingDeckTable(t, rift)
	_, restored := roundTrip(t, g)
	me := restored.Seats[0]
	c := openingHandPrompt(restored, me)
	if c == nil || restored.PendingDealSeat == nil {
		t.Fatal("the question did not survive the snapshot")
	}
	if err := restored.ResolveOptionPick(c.ID, me.ID, 0); err != nil {
		t.Fatal(err)
	}
	if !me.Hand.Contains(rift.InstanceID) || me.Hand.Size() != OpeningHandSize {
		t.Fatal("the restored answer did not start Rift in the hand")
	}
}

// Echogoyfs' count (S82 GAP7 batch f191) survives a snapshot and a clone, and
// reads as zero for a player who has cast nothing.
func TestSpellsNotFromStartingDeckCastSurvivesSnapshotAndClone(t *testing.T) {
	g, me, _ := startingDeckTable(t)
	if n := g.SpellsNotFromStartingDeckCastForEffect(me.ID); n != 0 {
		t.Fatalf("a player who cast nothing has count %d", n)
	}
	me.NonDeckSpellsCast = 3
	_, restored := roundTrip(t, g)
	if n := restored.SpellsNotFromStartingDeckCastForEffect(restored.Seats[0].ID); n != 3 {
		t.Errorf("the restored count is %d, want 3", n)
	}
	if n := g.SpellsNotFromStartingDeckCastForEffect(uuid.New()); n != 0 {
		t.Errorf("an unknown player has count %d", n)
	}
}
