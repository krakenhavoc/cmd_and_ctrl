package game

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/google/uuid"
)

// intensity_test.go — S7-14 (#6479): intensity as catalog data plus
// perpetual records (intensity.go).

const (
	intensityTestOracle = "00000000-0000-4000-8000-00000000a514"
	chorusTestOracle    = "00000000-0000-4000-8000-00000000c405"
)

// withIntensityCatalog gives intensityTestOracle "Starting intensity 3"
// and chorusTestOracle "Starting intensity 1".
func withIntensityCatalog(t *testing.T) {
	t.Helper()
	prev := CatalogLookup
	CatalogLookup = func(key string) *CardDef {
		switch key {
		case intensityTestOracle:
			return &CardDef{HasIntensity: true, StartingIntensity: 3}
		case chorusTestOracle:
			return &CardDef{HasIntensity: true, StartingIntensity: 1}
		}
		if prev != nil {
			return prev(key)
		}
		return nil
	}
	t.Cleanup(func() { CatalogLookup = prev })
}

func intensityCard(owner uuid.UUID) Card {
	c := NewCard("Static Discharge", owner)
	c.OracleID = intensityTestOracle
	c.TypeLine = "Sorcery"
	return c
}

func chorusCard(owner uuid.UUID, name string) Card {
	c := NewCard(name, owner)
	c.OracleID = chorusTestOracle
	c.TypeLine = "Instant — Chorus"
	return c
}

func intensityOfForTest(t *testing.T, g *Game, id uuid.UUID) (int, bool) {
	t.Helper()
	var n int
	var has bool
	g.WithWriteLock(func() { n, has = IntensityOf(g.findCardByIDLocked(id)) })
	return n, has
}

// A card's intensity starts at its printed starting intensity, each
// intensify adds to it, and it follows the card through every zone; a
// card with no starting intensity has none.
func TestIntensityStartsPrintedAndFollowsTheCard(t *testing.T) {
	withIntensityCatalog(t)
	g := newActiveGame(t)
	me := g.Seats[0]
	c := intensityCard(me.ID)
	me.Hand.PushTop(c)
	plain := NewCard("Plain", me.ID)
	me.Hand.PushTop(plain)

	if n, has := intensityOfForTest(t, g, c.InstanceID); n != 3 || !has {
		t.Fatalf("starting intensity = %d (has %v), want 3", n, has)
	}
	if _, has := intensityOfForTest(t, g, plain.InstanceID); has {
		t.Fatal("a card with no starting intensity has an intensity")
	}
	g.WithWriteLock(func() {
		if got := g.IntensifyForEffect("test", 2, c.InstanceID); got != 1 {
			t.Fatalf("intensified %d cards, want 1", got)
		}
		g.IntensifyForEffect("test", 1, c.InstanceID)
		g.IntensifyForEffect("test", 0, c.InstanceID) // nothing
	})
	if n, _ := intensityOfForTest(t, g, c.InstanceID); n != 6 {
		t.Fatalf("after +2 and +1: %d, want 6", n)
	}
	g.WithWriteLock(func() {
		if _, err := MoveCard(me.Hand, me.Graveyard, c.InstanceID); err != nil {
			t.Fatal(err)
		}
		if _, err := MoveCard(me.Graveyard, g.Exile, c.InstanceID); err != nil {
			t.Fatal(err)
		}
	})
	if n, _ := intensityOfForTest(t, g, c.InstanceID); n != 6 {
		t.Errorf("in exile: %d, want 6 (an intensify is perpetual)", n)
	}
	if got := lookupForTest(t, g, c.InstanceID).Intensity(); got != 6 {
		t.Errorf("Card.Intensity = %d, want 6", got)
	}
	// A card intensified without a printed start starts at 0.
	g.WithWriteLock(func() { g.IntensifyForEffect("test", 2, plain.InstanceID) })
	if n, has := intensityOfForTest(t, g, plain.InstanceID); n != 2 || !has {
		t.Errorf("intensified plain card: %d (has %v), want 2", n, has)
	}
}

// An intensify is not a layer change: a creature's characteristics on
// the battlefield do not move, and a duplicate carries the intensity.
func TestIntensifyIsNotALayerChangeAndADuplicateCarriesIt(t *testing.T) {
	withIntensityCatalog(t)
	g := newActiveGame(t)
	me := g.Seats[0]
	bear := pushScopedTestCreature(g, me.ID, 2, 2)
	g.WithWriteLock(func() {
		c := g.findCardByIDLocked(bear)
		c.OracleID = intensityTestOracle
		g.IntensifyForEffect("test", 4, bear)
	})
	if c := scopedEffectChar(t, g, bear); c.Power != 2 || c.Toughness != 2 {
		t.Fatalf("P/T = %d/%d, want 2/2", c.Power, c.Toughness)
	}
	if n, _ := intensityOfForTest(t, g, bear); n != 7 {
		t.Fatalf("intensity %d, want 7", n)
	}
	dup, ok := DuplicateTemplateOf(lookupForTest(t, g, bear))
	if !ok {
		t.Fatal("no duplicate template")
	}
	if n, _ := IntensityOf(&dup); n != 7 {
		t.Errorf("duplicate intensity %d, want 7", n)
	}
}

// "All Chorus cards you own intensify by 1": every owned Chorus card in
// every zone, not another player's, not a token.
func TestOwnedChorusCardsIntensifyInEveryZone(t *testing.T) {
	withIntensityCatalog(t)
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	inHand := chorusCard(me.ID, "Hymn")
	inYard := chorusCard(me.ID, "Shanty")
	inLib := chorusCard(me.ID, "Ballad")
	theirs := chorusCard(opp.ID, "Chant")
	me.Hand.PushTop(inHand)
	me.Graveyard.PushTop(inYard)
	me.Library.PushTop(inLib)
	opp.Hand.PushTop(theirs)
	var ids []uuid.UUID
	g.WithWriteLock(func() {
		ids = g.OwnedCardsWithSubtypeForEffect(me.ID, "Chorus")
		g.IntensifyForEffect("test", 1, ids...)
	})
	if len(ids) != 3 {
		t.Fatalf("owned Chorus cards = %d, want 3", len(ids))
	}
	for _, id := range []uuid.UUID{inHand.InstanceID, inYard.InstanceID, inLib.InstanceID} {
		if n, _ := intensityOfForTest(t, g, id); n != 2 {
			t.Errorf("owned Chorus card: %d, want 2", n)
		}
	}
	if n, _ := intensityOfForTest(t, g, theirs.InstanceID); n != 1 {
		t.Errorf("another player's Chorus card: %d, want 1", n)
	}
}

// The record survives a snapshot; a binary that did not allow the kind
// refuses it.
func TestIntensitySurvivesASnapshot(t *testing.T) {
	withIntensityCatalog(t)
	g := newActiveGame(t)
	me := g.Seats[0]
	c := intensityCard(me.ID)
	me.Hand.PushTop(c)
	g.WithWriteLock(func() { g.IntensifyForEffect("test", 2, c.InstanceID) })
	raw, err := json.Marshal(g.CaptureSnapshot())
	if err != nil {
		t.Fatal(err)
	}
	var snap GameSnapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		t.Fatal(err)
	}
	restored, err := snap.RestoreStrict()
	if err != nil {
		t.Fatalf("restore: %v", err)
	}
	if n, _ := intensityOfForTest(t, restored, c.InstanceID); n != 5 {
		t.Errorf("restored intensity %d, want 5", n)
	}
	delete(perpetualModKinds, ModIntensify)
	defer func() { perpetualModKinds[ModIntensify] = true }()
	var again GameSnapshot
	if err := json.Unmarshal(raw, &again); err != nil {
		t.Fatal(err)
	}
	if _, err := again.RestoreStrict(); !errors.Is(err, ErrUnknownEffectKey) {
		t.Errorf("an unknown intensify kind restored: err = %v", err)
	}
}
