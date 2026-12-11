package game

import (
	"testing"
)

// borrowed_face_test.go — a card that takes another card as its back face
// (S82 GAP12, Werewhat; owner answer Q36). The card-level behaviour is in
// the effects tests (werewhat_test.go); these pin the seam's data.

func borrowHost(t *testing.T, g *Game, owner *Player) (*Card, Card) {
	t.Helper()
	host := NewCard("Host", owner.ID)
	host.Controller = owner.ID
	host.TypeLine = "Creature — Werewolf"
	host.OracleID = "oracle-host"
	host.ScryfallID = "print-host"
	host.Layout = "normal"
	host.ManaCost = "{3}{G}"
	host.Colors = []string{"G"}
	host.Power, host.Toughness = 4, 3
	host.Keywords = []string{KeywordDaybound}
	host.NoAbilitiesText, host.KeywordsOnlyText = PrintedNo, PrintedNo
	g.Battlefield.PushTop(host)
	stampBattlefieldEntryLocked(g, host.InstanceID)

	src := NewCard("Borrowed", owner.ID)
	src.TypeLine = "Creature — Drake"
	src.OracleID = "oracle-borrowed"
	src.ScryfallID = "print-borrowed"
	src.ManaCost = "{2}{U}"
	src.Colors = []string{"U"}
	src.Power, src.Toughness = 2, 2
	src.Keywords = []string{"flying"}
	src.PrintsTapAbility = true
	src.NoAbilitiesText, src.KeywordsOnlyText = PrintedNo, PrintedYes
	g.Exile.PushTop(src)

	g.applyEntersWithBackFaceLocked(host.InstanceID, &EntryBackFace{Card: src.InstanceID, Keywords: []string{KeywordNightbound}})
	c := findBattlefieldCard(g, host.InstanceID)
	if c == nil || !c.hasBorrowedFace() {
		t.Fatal("the host did not take the exiled card as its back face")
	}
	return c, src
}

func TestABorrowedBackFaceReadsItsOwnCardsRowArtAndFacts(t *testing.T) {
	g := newRestorableGame(t)
	c, _ := borrowHost(t, g, g.Seats[0])

	if c.Layout != LayoutTransform || c.ActiveFace != 0 || CatalogKey(*c) != "oracle-host" || !CanTransform(*c) {
		t.Fatalf("layout %q face %d key %q, want a transforming card front up keyed as the host", c.Layout, c.ActiveFace, CatalogKey(*c))
	}
	c.SetFace(1)
	if CatalogKey(*c) != "oracle-borrowed" || c.Name != "Borrowed" || c.Power != 2 {
		t.Errorf("back face %q key %q, want the borrowed card's", c.Name, CatalogKey(*c))
	}
	if !c.PrintsTapAbility || c.KeywordsOnlyText != PrintedYes {
		t.Error("the back face did not take the borrowed card's text facts")
	}
	if len(c.Keywords) != 2 || c.Keywords[0] != "flying" || c.Keywords[1] != KeywordNightbound {
		t.Errorf("back face keywords %v, want flying and nightbound", c.Keywords)
	}
	if BorrowedFaceArt(c, 1) != "print-borrowed" || BorrowedFaceArt(c, 0) != "" {
		t.Error("the back face's art is not the borrowed printing")
	}
	if c.ManaValue() != 4 {
		t.Errorf("mana value %d, want the front face's 4 (CR 712.8e)", c.ManaValue())
	}

	// CR 707.8, 712.8e: a copy of the back face is that face, single-faced,
	// reading the borrowed card's row and art, with mana value 0.
	v := SingleFacedCopiableValuesOf(*c)
	if v.OracleID != "oracle-borrowed" || v.ScryfallID != "print-borrowed" || v.ManaCost != "" || len(v.Faces) != 0 {
		t.Errorf("copy values %q %q %q faces %d, want the borrowed face alone with no mana cost", v.OracleID, v.ScryfallID, v.ManaCost, len(v.Faces))
	}

	c.SetFace(0)
	if c.PrintsTapAbility || c.KeywordsOnlyText != PrintedNo || CatalogKey(*c) != "oracle-host" {
		t.Error("turning back did not restore the host's own text facts and key")
	}
}

// Q36: the borrowed face goes when the host leaves the battlefield; the
// borrowed card stays in exile.
func TestABorrowedBackFaceIsDroppedWhenTheHostLeaves(t *testing.T) {
	g := newRestorableGame(t)
	me := g.Seats[0]
	c, src := borrowHost(t, g, me)
	c.SetFace(1)
	id := c.InstanceID
	if _, err := MoveCard(g.Battlefield, me.Graveyard, id); err != nil {
		t.Fatalf("move: %v", err)
	}
	var dead *Card
	for i := range me.Graveyard.Cards {
		if me.Graveyard.Cards[i].InstanceID == id {
			dead = &me.Graveyard.Cards[i]
		}
	}
	if dead == nil {
		t.Fatal("the host is not in the graveyard")
	}
	if len(dead.Faces) != 0 || dead.Layout != "normal" || dead.Name != "Host" || dead.Power != 4 || CatalogKey(*dead) != "oracle-host" {
		t.Errorf("graveyard host %q faces %d layout %q, want the single-faced host", dead.Name, len(dead.Faces), dead.Layout)
	}
	if dead.NoAbilitiesText != PrintedNo || dead.PrintsTapAbility || len(dead.Keywords) != 1 || dead.Keywords[0] != KeywordDaybound {
		t.Error("the host did not get its own printed facts and keywords back")
	}
	if !g.Exile.Contains(src.InstanceID) {
		t.Error("the borrowed card left exile")
	}
}

// A restore point keeps the borrowed face: its row, its art and its facts.
func TestSnapshotRoundTripsABorrowedBackFace(t *testing.T) {
	g := newRestorableGame(t)
	c, _ := borrowHost(t, g, g.Seats[0])
	c.SetFace(1)
	id := c.InstanceID

	_, restored := roundTrip(t, g)
	r := findBattlefieldCard(restored, id)
	if r == nil {
		t.Fatal("the host did not survive the snapshot")
	}
	if !r.hasBorrowedFace() || r.ActiveFace != 1 || CatalogKey(*r) != "oracle-borrowed" || BorrowedFaceArt(r, 1) != "print-borrowed" {
		t.Errorf("restored face %d key %q, want the borrowed back face up", r.ActiveFace, CatalogKey(*r))
	}
	if r.Faces[0].Borrow.HostLayout != "normal" || !r.Faces[1].Borrow.PrintsTapAbility {
		t.Error("the restored faces lost their borrow data")
	}
}
