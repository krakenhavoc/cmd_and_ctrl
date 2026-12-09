package game

import (
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// printing_override_test.go — S82 seam S11-04 (#6479): an artist credit or
// expansion symbol changed until end of turn. The change is laid over the
// printing for every reader (the artist, the set), survives a snapshot,
// ends at the turn's end and when the permanent leaves the battlefield, and
// the set prompt takes only a set the database knows, stored as its label.

func printedCard(g *Game, controller uuid.UUID, artist, set, setName string) uuid.UUID {
	id := pushGateCard(g, "Grizzly Bears", "Creature — Bear", "", controller)
	if c := g.findBattlefieldCardLocked(id); c != nil {
		c.Printed = &PrintedFacts{Artist: artist, SetCode: set, SetName: setName, OriginalSet: set, Rarity: "common"}
	}
	return id
}

func TestAPrintingOverrideIsReadByEveryArtistAndSetReader(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	bear := printedCard(g, me.ID, "Jeff A. Menges", "lea", "Limited Edition Alpha")
	token := pushGateCard(g, "Soldier", "Token Creature — Soldier", "", me.ID)

	g.WithWriteLock(func() {
		if g.SetPrintingOverrideForEffect(uuid.New(), PrintingOverride{Artist: "Rebecca Guay"}) {
			t.Error("an object not on the battlefield was changed")
		}
		if g.SetPrintingOverrideForEffect(bear, PrintingOverride{}) {
			t.Error("an empty change was applied")
		}
		if !g.SetPrintingOverrideForEffect(bear, PrintingOverride{Artist: "Rebecca Guay"}) {
			t.Fatal("the artist change was refused")
		}
		if !g.SetPrintingOverrideForEffect(token, PrintingOverride{Artist: "Mark Tedin"}) {
			t.Fatal("a token's artist change was refused")
		}
	})
	g.ReadSnapshot(func() {
		c := g.findBattlefieldCardLocked(bear)
		if !ArtBy(c, "rebecca guay") || ArtBy(c, "Jeff A. Menges") {
			t.Errorf("artists = %v, want only the chosen one", ArtistsOf(c))
		}
		if c.PrintedArtist() != "Rebecca Guay" {
			t.Errorf("PrintedArtist = %q", c.PrintedArtist())
		}
		if c.Printed.Artist != "Jeff A. Menges" {
			t.Error("the shared printing was written through")
		}
		// The set is untouched by an artist change.
		if !c.PrintedInSet("lea") {
			t.Error("the artist change moved the set")
		}
		tok := g.findBattlefieldCardLocked(token)
		if !ArtBy(tok, "Mark Tedin") {
			t.Error("a token with no printing did not take the credit")
		}
		if tok.PrintedSilverBordered() || tok.PrintedRarity() != "" {
			t.Error("a token gained printed facts other than the credit")
		}
		if got := g.PublicArtistsLocked(); strings.Join(got, ",") != "Mark Tedin,Rebecca Guay" {
			t.Errorf("public artists = %v", got)
		}
	})

	// A later change replaces each field it names and keeps the other.
	g.WithWriteLock(func() {
		g.SetPrintingOverrideForEffect(bear, PrintingOverride{SetCode: "war", SetName: "War of the Spark"})
	})
	g.ReadSnapshot(func() {
		c := g.findBattlefieldCardLocked(bear)
		if !c.PrintedInSet("WAR") || c.PrintedInSet("lea") {
			t.Errorf("set = %q, want war", c.Facts().SetCode)
		}
		if c.Facts().SetName != "War of the Spark" {
			t.Errorf("set name = %q", c.Facts().SetName)
		}
		if !ArtBy(c, "Rebecca Guay") {
			t.Error("the symbol change dropped the artist change")
		}
		// History and rarity are not the symbol (CR 206.2, 206.3).
		if !c.PrintedOriginallyInSet("lea") || c.PrintedRarity() != "common" {
			t.Error("the symbol change rewrote the card's history or rarity")
		}
		if got := g.PublicSetsLocked(); strings.Join(got, ",") != "War of the Spark (WAR)" {
			t.Errorf("public sets = %v", got)
		}
	})

	// "protection from <artist>" reads the source as it is now.
	g.ReadSnapshot(func() {
		q := ProtectionQuality{Kind: ProtectionQualityArtist, Value: "Rebecca Guay"}
		if !q.Matches(SourceCharacteristics(g.findBattlefieldCardLocked(bear))) {
			t.Error("protection from the chosen artist did not see the new credit")
		}
	})

	// Additive in the snapshot.
	_, restored := roundTrip(t, g)
	restored.ReadSnapshot(func() {
		c := restored.findBattlefieldCardLocked(bear)
		if c == nil || !ArtBy(c, "Rebecca Guay") || !c.PrintedInSet("war") {
			t.Error("the change did not survive a snapshot")
		}
	})

	// CR 514.2: it ends with the turn.
	g.WithWriteLock(func() { g.sweepTurnEndLocked() })
	g.ReadSnapshot(func() {
		c := g.findBattlefieldCardLocked(bear)
		if c.PrintingOverride != nil || !ArtBy(c, "Jeff A. Menges") || !c.PrintedInSet("lea") {
			t.Errorf("after the turn: override %+v, artists %v", c.PrintingOverride, ArtistsOf(c))
		}
		if ArtBy(g.findBattlefieldCardLocked(token), "Mark Tedin") {
			t.Error("the token kept the credit past the turn")
		}
	})
}

func TestAPrintingOverrideEndsWhenThePermanentLeaves(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	bear := printedCard(g, me.ID, "Jeff A. Menges", "lea", "Limited Edition Alpha")
	g.WithWriteLock(func() {
		g.SetPrintingOverrideForEffect(bear, PrintingOverride{Artist: "Rebecca Guay", SetCode: "war", SetName: "War of the Spark"})
	})
	if err := g.MoveCardByID(ZoneRef{Kind: ZoneBattlefield}, ZoneRef{Kind: ZoneGraveyard, Owner: me.ID}, bear); err != nil {
		t.Fatal(err)
	}
	g.ReadSnapshot(func() {
		for i := range me.Graveyard.Cards {
			c := &me.Graveyard.Cards[i]
			if c.InstanceID != bear {
				continue
			}
			if c.PrintingOverride != nil || ArtBy(c, "Rebecca Guay") || c.PrintedInSet("war") {
				t.Errorf("the card in the graveyard kept the change: %+v", c.PrintingOverride)
			}
			return
		}
		t.Fatal("the card is not in the graveyard")
	})
}

type fakeSets map[string]string // code → name

func (f fakeSets) CanonicalSet(q string) (string, string, bool) {
	q = strings.ToLower(strings.TrimSpace(q))
	for code, name := range f {
		if q == code || q == strings.ToLower(name) || q == strings.ToLower(SetChoiceLabel(code, name)) {
			return code, name, true
		}
	}
	return "", "", false
}

func (f fakeSets) SearchSets(q string, limit int) []string {
	var out []string
	for code, name := range f {
		if strings.Contains(strings.ToLower(name), strings.ToLower(q)) && len(out) < limit {
			out = append(out, SetChoiceLabel(code, name))
		}
	}
	return out
}

var setTailSeen []string

var setTestTail = RegisterTail("test/set-prompt-seen", func(_ *Game, o TailOutcome) error {
	setTailSeen = append(setTailSeen, o.Tail.Word)
	return nil
})

func TestASetPromptTakesOnlyAKnownSetAsItsLabel(t *testing.T) {
	prev := Sets
	Sets = fakeSets{"war": "War of the Spark", "unh": "Unhinged"}
	t.Cleanup(func() { Sets = prev })
	setTailSeen = nil

	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	src := pushGateCard(g, "Greater Morphling", "Creature — Shapeshifter", "", me.ID)
	var choice uuid.UUID
	g.WithWriteLock(func() {
		choice = g.QueueWordPromptForEffect(WordPrompt{
			Chooser: me.ID, Source: src, Reason: "Greater Morphling — choose an expansion symbol",
			Vocabulary: WordVocabularySet, Then: KeyedTail{Ref: setTestTail},
		})
	})
	if choice == uuid.Nil {
		t.Fatal("nothing queued")
	}
	if _, err := g.SearchWordOptions(choice, opp.ID, "war", 0); !errors.Is(err, ErrNotAWordPick) {
		t.Errorf("an opponent searched: %v", err)
	}
	if got, err := g.SearchWordOptions(choice, me.ID, "spark", 0); err != nil || len(got) != 1 || got[0] != "War of the Spark (WAR)" {
		t.Errorf("search = %v, %v", got, err)
	}
	for _, bad := range []string{"Nowhere", "", "Alpha (LEA)"} {
		if err := g.ResolveWordChoice(choice, me.ID, bad); !errors.Is(err, ErrInvalidParam) {
			t.Errorf("%q: err = %v, want ErrInvalidParam", bad, err)
		}
	}
	if err := g.ResolveWordChoice(choice, me.ID, " WAR "); err != nil {
		t.Fatalf("a known set's code was refused: %v", err)
	}
	if len(setTailSeen) != 1 || setTailSeen[0] != "War of the Spark (WAR)" {
		t.Fatalf("tail saw %v, want the set's label", setTailSeen)
	}
	code, name, ok := ParseSetChoice(setTailSeen[0])
	if !ok || code != "war" || name != "War of the Spark" {
		t.Errorf("ParseSetChoice = %q, %q, %v", code, name, ok)
	}
}

func TestABareEngineSetPromptTakesAnyLabel(t *testing.T) {
	prev := Sets
	Sets = nil
	t.Cleanup(func() { Sets = prev })
	c := &PendingChoice{Kind: PendingChoiceWord, WordVocabulary: WordVocabularySet}
	if got, ok := WordChoiceAccepts(c, "Unhinged (unh)"); !ok || got != "Unhinged (UNH)" {
		t.Errorf("label = %q, %v", got, ok)
	}
	for _, bad := range []string{"Unhinged", "(UNH)", "Unhinged (U H)"} {
		if _, ok := WordChoiceAccepts(c, bad); ok {
			t.Errorf("%q was taken", bad)
		}
	}
}

func TestBasicLandwalkSeesABasicLandWithNoLandType(t *testing.T) {
	spec, ok := landwalkRequirement("basic landwalk")
	if !ok {
		t.Fatal("basic landwalk is not enforced")
	}
	wastes := NewCard("Wastes", uuid.New())
	wastes.TypeLine = "Basic Land"
	if !spec.matches(&wastes) {
		t.Error("basic landwalk does not see Wastes")
	}
	other := NewCard("Ancient Tomb", uuid.New())
	other.TypeLine = "Land"
	if spec.matches(&other) {
		t.Error("basic landwalk sees a nonbasic land")
	}
	found := false
	for _, tok := range LandwalkTokens() {
		found = found || tok == "basic landwalk"
	}
	if !found {
		t.Error("LandwalkTokens leaves out basic landwalk")
	}
}
