package game

import (
	"testing"

	"github.com/google/uuid"
)

// library_top_permission_test.go — S82 (#5458), ADR 0066's 2026-11-30
// amendment: CastPermission.EndsOffLibraryTop ("for as long as that card
// remains on top of your library", CR 611.2b) and RevealsLibraryTop
// ("play with the top card of your library revealed", CR 401.5), the two
// halves of Temporal Aperture's grant.

// apertureGrant gives `p` Temporal Aperture's grant over the card on top
// of their library and returns that card.
func apertureGrant(t *testing.T, g *Game, p *Player) uuid.UUID {
	t.Helper()
	var top Card
	g.WithWriteLock(func() {
		top = p.Library.Cards[len(p.Library.Cards)-1]
		g.GrantCastPermissionForEffect(CastPermission{
			Player:            p.ID,
			Zone:              ZoneLibrary,
			Cards:             []PermissionCardRef{{ID: top.InstanceID, Epoch: top.ObjectEpoch}},
			TopOfLibraryOnly:  true,
			EndsOffLibraryTop: true,
			RevealsLibraryTop: true,
			Cost:              "{0}",
			Label:             "test aperture grant",
		})
	})
	return top.InstanceID
}

func topKnowers(g *Game, owner uuid.UUID) int {
	n := 0
	g.WithWriteLock(func() {
		k, _ := g.LibraryTopKnowersLocked(owner)
		n = len(k)
	})
	return n
}

func heldPermissions(g *Game, p *Player) int {
	n := 0
	g.WithWriteLock(func() { n = len(p.CastPermissions) })
	return n
}

// CR 401.5 / 611.2b: while the card is on top it is revealed to every
// player and opened free; cast, the card has left the top and both end.
func TestALibraryTopPermissionRevealsAndOpensTheCardOnTop(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	toMainPhase(t, g)
	withCatalogLibraryTop(t, func(string) LibraryTopVisibility { return LibraryTopHidden })
	seedLibraryTop(me, "Below", "Sorcery")
	top := apertureGrant(t, g, me)

	if n := topKnowers(g, me.ID); n != len(g.Seats) {
		t.Fatalf("top card known to %d seats, want all %d (revealed)", n, len(g.Seats))
	}
	if perm := grantOn(g, me.ID, top, ZoneLibrary); !perm.Granted() {
		t.Fatal("the card on top is not opened")
	}
	if err := g.CastSpell(me.ID, top, CastSpellParams{FromZone: "library", Strict: true}); err != nil {
		t.Fatalf("cast the top card free: %v", err)
	}
	if heldPermissions(g, me) != 0 {
		t.Error("the permission outlived its card leaving the top")
	}
	if topKnowers(g, me.ID) != 0 {
		t.Error("the new top card is revealed")
	}
}

// CR 611.2b: a "for as long as" duration that ends does not begin again.
// A card put on top of the named one ends the permission at once, and
// taking that card away again does not bring it back.
func TestALibraryTopPermissionEndsWhenCoveredAndDoesNotRestart(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	toMainPhase(t, g)
	withCatalogLibraryTop(t, func(string) LibraryTopVisibility { return LibraryTopHidden })
	top := seedLibraryTop(me, "Named", "Sorcery")
	apertureGrant(t, g, me)
	cover := NewCard("Cover", me.ID)
	cover.TypeLine = "Instant"
	me.Hand.PushTop(cover)

	if err := g.MoveCardByID(ZoneRef{Kind: ZoneHand, Owner: me.ID}, ZoneRef{Kind: ZoneLibrary, Owner: me.ID}, cover.InstanceID); err != nil {
		t.Fatalf("cover the card: %v", err)
	}
	if heldPermissions(g, me) != 0 {
		t.Fatal("the permission survived its card being covered")
	}
	if err := g.MoveCardByID(ZoneRef{Kind: ZoneLibrary, Owner: me.ID}, ZoneRef{Kind: ZoneHand, Owner: me.ID}, cover.InstanceID); err != nil {
		t.Fatalf("uncover the card: %v", err)
	}
	if perm := grantOn(g, me.ID, top, ZoneLibrary); perm.Granted() {
		t.Fatal("the permission began again once the card was back on top")
	}
	if err := g.CastSpell(me.ID, top, CastSpellParams{FromZone: "library", Strict: true}); err == nil {
		t.Fatal("the uncovered card was cast")
	}
	if topKnowers(g, me.ID) != 0 {
		t.Error("the reveal began again")
	}
}

// CR 701.24a: a shuffle randomizes the library, so the card has not
// remained on top even if it lands there again.
func TestALibraryTopPermissionEndsOnAShuffle(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	me.Library.Cards = nil
	top := seedLibraryTop(me, "Only Card", "Sorcery")
	apertureGrant(t, g, me)
	g.WithWriteLock(func() {
		if err := g.ShuffleLibraryForEffect(me.ID); err != nil {
			t.Fatalf("shuffle: %v", err)
		}
	})
	if me.Library.Cards[len(me.Library.Cards)-1].InstanceID != top {
		t.Fatal("test setup: a one-card library's shuffle left something else on top")
	}
	if heldPermissions(g, me) != 0 {
		t.Fatal("the permission survived a shuffle of its library")
	}
}

// The refusal: a card below the top is never opened, and another seat
// never holds the permission.
func TestALibraryTopPermissionOpensNothingElse(t *testing.T) {
	g := newActiveGame(t)
	me, them := g.Seats[0], g.Seats[1]
	toMainPhase(t, g)
	withCatalogLibraryTop(t, func(string) LibraryTopVisibility { return LibraryTopHidden })
	below := seedLibraryTop(me, "Below", "Sorcery")
	seedLibraryTop(me, "On Top", "Sorcery")
	top := apertureGrant(t, g, me)
	if perm := grantOn(g, me.ID, below, ZoneLibrary); perm.Granted() {
		t.Error("a card below the top is opened")
	}
	if perm := grantOn(g, them.ID, top, ZoneLibrary); perm.Granted() {
		t.Error("another seat is opened the card")
	}
}

// The two flags are additive snapshot fields: a restored game holds the
// same live permission and the same reveal.
func TestALibraryTopPermissionSurvivesASnapshotRoundTrip(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	toMainPhase(t, g)
	withCatalogLibraryTop(t, func(string) LibraryTopVisibility { return LibraryTopHidden })
	seedLibraryTop(me, "Below", "Sorcery")
	top := apertureGrant(t, g, me)

	_, restored := roundTrip(t, g)
	rme := restored.Seats[0]
	if len(rme.CastPermissions) != 1 || !rme.CastPermissions[0].EndsOffLibraryTop || !rme.CastPermissions[0].RevealsLibraryTop {
		t.Fatalf("restored permissions = %+v", rme.CastPermissions)
	}
	if n := topKnowers(restored, rme.ID); n != len(restored.Seats) {
		t.Fatalf("restored top card known to %d seats, want all", n)
	}
	if err := restored.CastSpell(rme.ID, top, CastSpellParams{FromZone: "library", Strict: true}); err != nil {
		t.Fatalf("cast the top card out of the restored game: %v", err)
	}
}
